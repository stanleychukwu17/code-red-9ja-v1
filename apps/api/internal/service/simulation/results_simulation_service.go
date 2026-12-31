package simulation

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/service/election_rollups"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5"
)

type simParty struct {
	PartyID   int16
	ShortName string
}

type puScenario string

const (
	scenarioCleanMatch   puScenario = "clean_match"
	scenarioInecMismatch puScenario = "inec_mismatch"
	scenarioAgentFlagged puScenario = "agent_flagged"
	scenarioInecFlagged  puScenario = "inec_flagged"
	scenarioOverVoting   puScenario = "over_voting"
	scenarioCancelled    puScenario = "cancelled"
	scenarioInecMissing  puScenario = "inec_missing"
	scenarioAgentMissing puScenario = "agent_missing"
)

// normalizeMix returns the scenario percentage mix, falling back to default weights when empty.
func normalizeMix(mix ResultsSimulationMixPercentages) ResultsSimulationMixPercentages {
	total := mix.CleanMatchPct + mix.InecMismatchPct + mix.AgentFlaggedPct +
		mix.InecFlaggedPct + mix.OverVotingPct + mix.CancelledPct +
		mix.InecMissingPct + mix.AgentMissingPct

	if total <= 0 {
		return ResultsSimulationMixPercentages{
			CleanMatchPct:   52,
			InecMismatchPct: 15,
			AgentFlaggedPct: 5,
			InecFlaggedPct:  5,
			OverVotingPct:   8,
			CancelledPct:    5,
			InecMissingPct:  5,
			AgentMissingPct: 5,
		}
	}

	return mix
}

// GetResultsSimulationStats returns counts of assigned agents, existing results, and available simulation media for an election.
func (s *Service) GetResultsSimulationStats(ctx context.Context, req ResultsSimulationStatsRequest) (*ResultsSimulationStatsResponse, error) {
	// Get the election so we know its area
	election, err := s.queries.GetElectionInstanceByID(ctx, req.ElectionID)
	if err != nil {
		return nil, fmt.Errorf("election not found: %w", err)
	}

	// Count agents and results inside that area
	stats, err := s.queries.GetResultsSimulationStats(ctx, queries.GetResultsSimulationStatsParams{
		ElectionGroupID:       req.ElectionGroupID,
		PartyID:               req.PartyID,
		StateIds:              req.StateIDs,
		ElectionStateID:       election.StateID,
		SenatorialDistrictID:  election.SenatorialDistrictID,
		FederalConstituencyID: election.FederalConstituencyID,
		StateConstituencyID:   election.StateConstituencyID,
		LgaID:                 election.LgaID,
		WardID:                election.WardID,
		ElectionID:            req.ElectionID,
	})
	if err != nil {
		return nil, err
	}

	// Load the demo result photos and videos
	mediaPool, err := LoadResultsMediaPool(ctx, s.queries)
	if err != nil {
		return nil, err
	}

	// Send back all the counts
	return &ResultsSimulationStatsResponse{
		AssignedAgents:       stats.AssignedAgents,
		ExistingAgentResults: stats.ExistingAgentResults,
		ExistingFinalResults: stats.ExistingFinalResults,
		ExistingInecResults:  stats.ExistingInecResults,
		ResultsImagesCount:   len(mediaPool.ImageURLs),
		ResultsVideosCount:   len(mediaPool.VideoURLs),
	}, nil
}

// ResetResultsSimulation deletes simulated final, agent, and INEC results for the requested election and optional states.
func (s *Service) ResetResultsSimulation(ctx context.Context, req ResetResultsSimulationRequest) (*ResetResultsSimulationResponse, error) {
	started := time.Now()
	slog.Info("results sim reset: started", "election_id", req.ElectionID, "party_id", req.PartyID, "state_count", len(req.StateIDs))

	// Delete simulated final PU results first to satisfy foreign-key ordering
	delFinal, err := s.queries.ResetSimulatedFinalResults(ctx, queries.ResetSimulatedFinalResultsParams{
		ElectionID: req.ElectionID,
		PartyID:    utils.PgInt2FromInt16(req.PartyID),
		StateIds:   req.StateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed deleting final results: %w", err)
	}
	slog.Info("results sim reset: deleted final results", "election_id", req.ElectionID, "rows", delFinal)

	// Delete simulated agent submissions for this election and party
	delAgent, err := s.queries.ResetSimulatedPollingUnitResults(ctx, queries.ResetSimulatedPollingUnitResultsParams{
		ElectionID: req.ElectionID,
		PartyID:    req.PartyID,
		StateIds:   req.StateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed deleting agent results: %w", err)
	}
	slog.Info("results sim reset: deleted agent results", "election_id", req.ElectionID, "rows", delAgent)

	// Delete simulated INEC IReV results for this election
	delInec, err := s.queries.ResetSimulatedInecResults(ctx, queries.ResetSimulatedInecResultsParams{
		ElectionID: req.ElectionID,
		StateIds:   req.StateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed deleting INEC results: %w", err)
	}
	slog.Info("results sim reset: deleted INEC results", "election_id", req.ElectionID, "rows", delInec)

	// Delete collation result sheets (EC8B/EC8C/EC8D) for this election and party
	delCollation, err := s.queries.ResetSimulatedCollationResults(ctx, queries.ResetSimulatedCollationResultsParams{
		ElectionID: req.ElectionID,
		PartyID:    req.PartyID,
		StateIds:   req.StateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed deleting collation results: %w", err)
	}

	// Clear queued rollup dirty markers for this election/party (and shared INEC markers)
	delDirtyQueue, err := s.queries.ResetElectionRollupDirtyQueue(ctx, queries.ResetElectionRollupDirtyQueueParams{
		ElectionID: req.ElectionID,
		PartyID:    req.PartyID,
		StateIds:   req.StateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed deleting rollup dirty queue rows: %w", err)
	}

	// Only wipe grabber logs and reset sync_status on a full-election reset (never delete the 1-to-1 inec_result_grabber row)
	var delGrabberLogs int64
	if len(req.StateIDs) == 0 {
		delGrabberLogs, err = s.queries.ResetINECResultGrabberLogs(ctx, req.ElectionID)
		if err != nil {
			return nil, fmt.Errorf("failed deleting INEC grabber logs: %w", err)
		}
		if err := s.queries.ResetINECResultGrabberStatus(ctx, req.ElectionID); err != nil {
			return nil, fmt.Errorf("failed resetting INEC grabber status: %w", err)
		}
	}

	if delFinal > 0 || delAgent > 0 || delInec > 0 || delCollation > 0 || delDirtyQueue > 0 || delGrabberLogs > 0 {
		rollupSvc := election_rollups.NewService(s.pool)
		if err := rollupSvc.ClearElectionRollups(ctx, req.ElectionID, req.PartyID); err != nil {
			slog.Warn("results sim: failed clearing election rollups", "election_id", req.ElectionID, "err", err)
		}
		// Small tables first so they finish quickly before the multi-million-row score/final tables.
		s.vacuumTables(ctx, []string{
			"election_rollup_dirty_queue",
			"inec_result_grabber_logs",
			"collation_results",
			"election_flag_code_rollups",
			"polling_unit_results",
			"inec_polling_unit_results",
			"election_polling_unit_final_results",
			"polling_unit_result_scores",
			"inec_polling_unit_result_scores",
		})
	}

	slog.Info("results sim reset: completed",
		"election_id", req.ElectionID,
		"party_id", req.PartyID,
		"deleted_final", delFinal,
		"deleted_agent", delAgent,
		"deleted_inec", delInec,
		"deleted_collation", delCollation,
		"deleted_dirty_queue", delDirtyQueue,
		"deleted_grabber_logs", delGrabberLogs,
		"duration_ms", time.Since(started).Milliseconds(),
	)

	return &ResetResultsSimulationResponse{
		DeletedAgentResults:     delAgent,
		DeletedFinalResults:     delFinal,
		DeletedInecResults:      delInec,
		DeletedCollationResults: delCollation,
		DeletedDirtyQueue:       delDirtyQueue,
		DeletedGrabberLogs:      delGrabberLogs,
	}, nil
}

var truncateResultsTables = []string{
	"election_polling_unit_final_results",
	"polling_unit_result_scores",
	"polling_unit_results",
	"inec_polling_unit_result_scores",
	"inec_polling_unit_results",
	"collation_results",
	"election_result_rollups",
	"election_party_vote_rollups",
	"election_rollup_dirty_queue",
	"election_flag_code_rollups",
	"election_flag_rollup_parties",
	"inec_result_grabber_logs",
}

// TruncateAllResults wipes all simulated/uploaded results, collation sheets, rollups, and grabber logs
// across all elections in milliseconds while preserving users, polling units, agents, and grabber config rows.
// Intended for development only (enforced in handler).
func (s *Service) TruncateAllResults(ctx context.Context) (*TruncateAllResultsResponse, error) {
	started := time.Now()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin truncate results tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// No CASCADE so Postgres refuses to touch any table outside this explicit list.
	if _, err := tx.Exec(ctx, "TRUNCATE TABLE "+strings.Join(truncateResultsTables, ", ")+" RESTART IDENTITY"); err != nil {
		return nil, fmt.Errorf("truncate results tables: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE inec_result_grabber
		SET sync_status = 'pending',
		    sync_error_message = NULL,
		    updated_at = NOW()
	`); err != nil {
		return nil, fmt.Errorf("reset inec_result_grabber status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit truncate results tx: %w", err)
	}

	durationMs := time.Since(started).Milliseconds()
	slog.Info("results sim: truncated all results tables", "tables", len(truncateResultsTables), "duration_ms", durationMs)

	return &TruncateAllResultsResponse{
		TablesTruncated: len(truncateResultsTables),
		DurationMs:      durationMs,
	}, nil
}

// RunResultsSimulation generates synthetic agent, final, and INEC polling unit results across configured scenarios.
func (s *Service) RunResultsSimulation(ctx context.Context, req RunResultsSimulationRequest) (*RunResultsSimulationResponse, error) {
	started := time.Now()
	setupRNG := rand.New(rand.NewSource(time.Now().UnixNano()))
	mix := normalizeMix(req.Mix)

	// Get the election details
	slog.Info("results sim: phase 1 loading election, parties & media pool", "election_id", req.ElectionID, "party_id", req.PartyID)
	election, err := s.queries.GetElectionInstanceByID(ctx, req.ElectionID)
	if err != nil {
		return nil, fmt.Errorf("election not found: %w", err)
	}

	// Find all parties running in this election
	contestingParties, err := s.resolveContestingParties(ctx, req.ElectionID, req.PartyID)
	if err != nil {
		return nil, err
	}

	// Load the demo result photos and videos
	mediaPool, err := LoadResultsMediaPool(ctx, s.queries)
	if err != nil {
		return nil, err
	}

	// Load all assigned polling unit agents within the election and requested state scope
	slog.Info("results sim: phase 2 loading assigned agents", "election_id", req.ElectionID, "party_id", req.PartyID, "state_ids", len(req.StateIDs))
	allAgents, err := s.queries.ListSimulationResultAgentsByElectionScope(ctx, queries.ListSimulationResultAgentsByElectionScopeParams{
		ElectionGroupID:       req.ElectionGroupID,
		PartyID:               req.PartyID,
		StateIds:              req.StateIDs,
		ElectionStateID:       election.StateID,
		SenatorialDistrictID:  election.SenatorialDistrictID,
		FederalConstituencyID: election.FederalConstituencyID,
		StateConstituencyID:   election.StateConstituencyID,
		LgaID:                 election.LgaID,
		WardID:                election.WardID,
		ElectionID:            req.ElectionID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed loading agents in scope: %w", err)
	}

	// Apply optional per-state PU cap so large multi-state simulations stay snappy in dev.
	agents, statePUCounts := filterAgentsByPerStateCap(allAgents, req.MaxPUsPerState)
	slog.Info("results sim: phase 2 complete", "all_agents", len(allAgents), "target_pus", len(agents), "max_pus_per_state", req.MaxPUsPerState)
	if len(agents) == 0 {
		return &RunResultsSimulationResponse{
			WinningPartyShortName: contestingParties[0].ShortName,
			DurationMs:            time.Since(started).Milliseconds(),
		}, nil
	}

	// Pick which states / LGAs get boosted >=25% share for constitutional spread compliance.
	strongStates, strongLGAs := chooseConstitutionalStrongholds(election.Scope, agents, setupRNG)

	// Shuffle scenario assignments so outcomes are naturally spread across states and LGAs.
	scenarios := buildScenarioDeck(len(agents), mix, setupRNG)

	// Initialize the summary response with total PUs to process and the target winning party
	resp := &RunResultsSimulationResponse{
		TotalUnitsProcessed:   int64(len(agents)),
		WinningPartyShortName: contestingParties[0].ShortName,
	}

	// Track target party and total valid votes per state and LGA to verify the 25% spread threshold
	type voteTotal struct{ party, total int64 }
	stateVotes := make(map[int16]voteTotal)
	lgaVotes := make(map[int32]voteTotal)

	// Holds generated scores, metadata, and DB IDs for one polling unit across both batch passes
	type preparedPU struct {
		ag               queries.ListSimulationResultAgentsByElectionScopeRow
		sc               puScenario
		regVoters        int32
		accVoters        int32
		rejected         int32
		validVotes       int32
		votesCast        int32
		inecAccVoters    int32
		inecValidVotes   int32
		inecVotesCast    int32
		agentScores      []simPartyScore
		inecScores       []simPartyScore
		imgURL           string
		vidURL           string
		insertAgent      bool
		agentStatus      string
		puOutcome        string
		disruptionCode   *string
		disputeCodes     []string
		disputedReason   *string
		candJSON         []byte
		matchesINEC      *bool
		mismatchCodes    []string
		mismatchReasons  []string
		insertInec       bool
		inecStatus       string
		hasPOSig         bool
		isValidSheet     bool
		inecDisputeCodes []string
		inecDisputeRsn   *string
		resultID         int64
		inecID           int64
	}

	// Start and end index for one group of polling units
	type chunkRange struct {
		start int
		end   int
	}

	// Process 500 polling units at a time using 6 workers
	const batchChunkSize = 500
	const workerCount = 6
	baseSeed := time.Now().UnixNano()
	var processedPUs atomic.Int64
	var completedChunks atomic.Int64
	slog.Info("results sim: phase 3 starting chunk workers", "total_pus", len(agents), "chunk_size", batchChunkSize, "workers", workerCount)

	// Let us stop all workers if one fails
	chunkCtx, cancelChunks := context.WithCancel(ctx)
	defer cancelChunks()

	// Channel and helpers to send work and collect any error
	chunkCh := make(chan chunkRange)
	var mu sync.Mutex
	var firstErr error
	var wg sync.WaitGroup

	// Fan out 500-PU chunks across 6 concurrent DB worker goroutines
	for range workerCount {
		wg.Add(1)

		// Start a worker that pulls chunk ranges, builds synthetic PU rows, and commits batched inserts
		go func() {
			defer wg.Done()

			// Process each 500-PU chunk range from the channel until closed or canceled
			for cr := range chunkCh {
				if chunkCtx.Err() != nil {
					return
				}

				workerRNG := rand.New(rand.NewSource(baseSeed + int64(cr.start))) // Worker-local RNG (math/rand is not thread-safe)
				chunk := make([]preparedPU, 0, cr.end-cr.start)                   // Prepared PU rows for this 500-PU batch
				localStateVotes := make(map[int16]voteTotal)                      // Worker-local state vote totals
				localLGAVotes := make(map[int32]voteTotal)                        // Worker-local LGA vote totals
				var localCounts RunResultsSimulationResponse                      // Worker-local scenario counters

				// Generate synthetic turnout, party scores, and dispute flags for each PU in this chunk
				for idx := cr.start; idx < cr.end; idx++ {
					ag := agents[idx]
					sc := scenarios[idx]
					regVoters := EstimatePURegisteredVoters(ag.StateName, statePUCounts[ag.StateID], workerRNG)
					turnoutPct := 0.30 + workerRNG.Float64()*0.18 // 30% - 48%
					accVoters := max(int32(10), int32(float64(regVoters)*turnoutPct))
					rejected := int32(float64(accVoters) * (0.01 + workerRNG.Float64()*0.03))
					validVotes := max(int32(5), accVoters-rejected)
					votesCast := validVotes + rejected

					isStrong := isStrongArea(election.Scope, ag.StateID, ag.LgaID, strongStates, strongLGAs)
					forceLoss := sc == scenarioAgentFlagged || sc == scenarioInecFlagged || sc == scenarioOverVoting
					// Keep a realistic majority of flagged/over-voting PUs as losses so analysis tabs are populated.
					if forceLoss && workerRNG.Float64() < 0.25 {
						forceLoss = false
					}

					agentScores := allocatePartyVotes(validVotes, contestingParties, isStrong, forceLoss, workerRNG)
					inecScores := cloneScores(agentScores)
					inecVotesCast := votesCast
					inecValidVotes := validVotes
					inecAccVoters := accVoters

					if sc == scenarioInecMismatch {
						inecScores = flipScoresAgainstTarget(agentScores, contestingParties, workerRNG)
					} else if sc == scenarioOverVoting {
						// Force INEC votes_cast > accredited_voters (or boost opponent votes past accredited).
						extra := int32(15 + workerRNG.Intn(45))
						inecValidVotes += extra
						inecVotesCast = inecAccVoters + extra
						inecScores = flipScoresAgainstTarget(allocatePartyVotes(inecValidVotes, contestingParties, false, true, workerRNG), contestingParties, workerRNG)
					}

					// Track state/LGA totals based on agent final result (unless cancelled).
					if sc != scenarioCancelled && sc != scenarioAgentMissing {
						st := localStateVotes[ag.StateID]
						st.party += int64(agentScores[0].votes)
						st.total += int64(validVotes)
						localStateVotes[ag.StateID] = st

						lg := localLGAVotes[ag.LgaID]
						lg.party += int64(agentScores[0].votes)
						lg.total += int64(validVotes)
						localLGAVotes[ag.LgaID] = lg
					}

					switch sc {
					case scenarioCleanMatch:
						localCounts.CleanMatchCount++
					case scenarioInecMismatch:
						localCounts.InecMismatchCount++
					case scenarioAgentFlagged:
						localCounts.AgentFlaggedCount++
					case scenarioInecFlagged:
						localCounts.InecFlaggedCount++
					case scenarioOverVoting:
						localCounts.OverVotingCount++
					case scenarioCancelled:
						localCounts.CancelledCount++
					case scenarioInecMissing:
						localCounts.InecMissingCount++
					case scenarioAgentMissing:
						localCounts.AgentMissingCount++
					}

					item := preparedPU{
						ag:               ag,
						sc:               sc,
						regVoters:        regVoters,
						accVoters:        accVoters,
						rejected:         rejected,
						validVotes:       validVotes,
						votesCast:        votesCast,
						inecAccVoters:    inecAccVoters,
						inecValidVotes:   inecValidVotes,
						inecVotesCast:    inecVotesCast,
						agentScores:      agentScores,
						inecScores:       inecScores,
						imgURL:           mediaPool.PickRandomImage(workerRNG),
						vidURL:           mediaPool.PickRandomVideo(workerRNG),
						insertAgent:      sc != scenarioAgentMissing,
						agentStatus:      "ai_verified",
						puOutcome:        "concluded",
						disputeCodes:     []string{},
						mismatchCodes:    []string{},
						mismatchReasons:  []string{},
						insertInec:       sc != scenarioInecMissing && sc != scenarioCancelled && (sc != scenarioAgentMissing || idx%2 == 0),
						inecStatus:       "ai_verified",
						inecDisputeCodes: []string{},
						hasPOSig:         true,
						isValidSheet:     true,
					}

					if item.insertAgent {
						if sc == scenarioAgentFlagged {
							item.agentStatus = constants.ResultStatusDisputed
							switch idx % 4 {
							case 0:
								item.disputeCodes = []string{constants.DisputeCodePartySumMismatch}
							case 1:
								item.disputeCodes = []string{constants.DisputeCodeVoteArithmeticMismatch}
							case 2:
								item.disputeCodes = []string{constants.DisputeCodeLowConfidence}
							default:
								item.disputeCodes = []string{constants.DisputeCodeUsedBallotsMismatch, constants.DisputeCodeLowConfidence}
							}
							reason := "Simulated discrepancy flagged on agent EC8A sheet"
							item.disputedReason = &reason
						} else if sc == scenarioCancelled {
							item.puOutcome = constants.PUOutcomeDisrupted
							code := constants.DisruptionCodeViolenceThugs
							item.disruptionCode = &code
						}

						item.candJSON, _ = json.Marshal(buildCandidateJSON(agentScores, validVotes))
						if sc == scenarioCleanMatch {
							t := true
							item.matchesINEC = &t
						} else if sc == scenarioInecMismatch {
							f := false
							item.matchesINEC = &f
							item.mismatchCodes = []string{constants.INECMismatchCodePartyVotes}
							item.mismatchReasons = []string{"INEC IReV tally differs from party agent EC8A"}
						} else if sc == scenarioInecFlagged || sc == scenarioOverVoting {
							f := false
							item.matchesINEC = &f
							item.mismatchCodes = []string{constants.INECMismatchCodeResultDisputed}
							item.mismatchReasons = []string{"INEC result sheet flagged for irregularity"}
						}
					}

					if item.insertInec {
						if sc == scenarioInecFlagged {
							item.inecStatus = constants.ResultStatusDisputed
							switch idx % 5 {
							case 0:
								item.inecDisputeCodes = []string{constants.DisputeCodePartySumMismatch, constants.DisputeCodeLowConfidence}
							case 1:
								item.inecDisputeCodes = []string{constants.DisputeCodeVoteArithmeticMismatch}
							case 2:
								item.inecDisputeCodes = []string{constants.DisputeCodeInvalidEC8AForm}
							case 3:
								item.inecDisputeCodes = []string{constants.DisputeCodeAccreditedExceedsRegistered}
							default:
								item.inecDisputeCodes = []string{constants.DisputeCodeAIGeneratedImage}
							}
							r := "Simulated INEC sheet dispute"
							item.inecDisputeRsn = &r
						} else if sc == scenarioOverVoting {
							item.inecStatus = constants.ResultStatusDisputed
							item.hasPOSig = idx%2 == 0
							item.isValidSheet = false
							item.inecDisputeCodes = []string{constants.DisputeCodeOverVoting}
							r := "Votes cast exceed BVAS accredited voters"
							item.inecDisputeRsn = &r
						}
					}

					chunk = append(chunk, item)
				}

				tx, err := s.pool.Begin(chunkCtx)
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("failed starting chunk transaction: %w", err)
						cancelChunks()
					}
					mu.Unlock()
					return
				}

				// Batch 1: insert parent polling_unit_results and inec_polling_unit_results rows to collect IDs.
				parentBatch := &pgx.Batch{}
				for i := range chunk {
					item := &chunk[i]
					if item.insertAgent {
						parentBatch.Queue(`
					INSERT INTO polling_unit_results (
						assignment_id, election_group_id, party_id, election_id, polling_unit_id, submitted_by,
						state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id, state_constituency_id,
						registered_voters, accredited_voters, ballot_papers_issued, unused_ballot_papers,
						spoiled_ballot_papers, rejected_votes, valid_votes, used_ballot_papers, votes_cast,
						has_presiding_officer_signature, result_sheet_image_url, result_sheet_video_url,
						status, pu_outcome, disruption_code, is_valid_result_sheet, dispute_codes, disputed_reason
					) VALUES (
						$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,
						$13,$14,$15,$16,0,$17,$18,$19,$20,
						true,$21,NULLIF($22,''),$23,$24,$25,true,$26,$27
					)
					ON CONFLICT (election_id, party_id, polling_unit_id, submitted_by) DO UPDATE SET
						valid_votes = EXCLUDED.valid_votes,
						votes_cast = EXCLUDED.votes_cast,
						status = EXCLUDED.status,
						pu_outcome = EXCLUDED.pu_outcome,
						updated_at = NOW()
					RETURNING id`,
							item.ag.AssignmentID, req.ElectionGroupID, req.PartyID, req.ElectionID, item.ag.PollingUnitID, item.ag.UserID,
							item.ag.StateID, item.ag.LgaID, item.ag.WardID, item.ag.SenatorialDistrictID, item.ag.FederalConstituencyID, item.ag.StateConstituencyID,
							item.regVoters, item.accVoters, item.regVoters, max(int32(0), item.regVoters-item.votesCast),
							item.rejected, item.validVotes, item.votesCast, item.votesCast,
							item.imgURL, item.vidURL, item.agentStatus, item.puOutcome, item.disruptionCode, item.disputeCodes, item.disputedReason,
						)
					}
					if item.insertInec {
						parentBatch.Queue(`
					INSERT INTO inec_polling_unit_results (
						election_group_id, election_id, polling_unit_id,
						state_id, senatorial_district_id, federal_constituency_id, state_constituency_id, lga_id, ward_id,
						registered_voters, accredited_voters, ballot_papers_issued, unused_ballot_papers,
						spoiled_ballot_papers, rejected_votes, valid_votes, used_ballot_papers, votes_cast,
						result_sheet_image_url, has_presiding_officer_signature, status, is_valid_result_sheet,
						dispute_codes, disputed_reason
					) VALUES (
						$1,$2,$3,$4,$5,$6,$7,$8,$9,
						$10,$11,$12,$13,0,$14,$15,$16,$17,
						$18,$19,$20,$21,$22,$23
					)
					ON CONFLICT (election_id, polling_unit_id) DO UPDATE SET
						valid_votes = EXCLUDED.valid_votes,
						votes_cast = EXCLUDED.votes_cast,
						status = EXCLUDED.status,
						updated_at = NOW()
					RETURNING id`,
							req.ElectionGroupID, req.ElectionID, item.ag.PollingUnitID,
							item.ag.StateID, item.ag.SenatorialDistrictID, item.ag.FederalConstituencyID, item.ag.StateConstituencyID, item.ag.LgaID, item.ag.WardID,
							item.regVoters, item.inecAccVoters, item.regVoters, max(int32(0), item.regVoters-item.inecVotesCast),
							item.rejected, item.inecValidVotes, item.inecVotesCast, item.inecVotesCast,
							item.imgURL, item.hasPOSig, item.inecStatus, item.isValidSheet,
							item.inecDisputeCodes, item.inecDisputeRsn,
						)
					}
				}

				parentResults := tx.SendBatch(chunkCtx, parentBatch)
				for i := range chunk {
					item := &chunk[i]
					if item.insertAgent {
						if err := parentResults.QueryRow().Scan(&item.resultID); err != nil {
							_ = parentResults.Close()
							_ = tx.Rollback(chunkCtx)
							mu.Lock()
							if firstErr == nil {
								firstErr = fmt.Errorf("insert polling_unit_results (pu=%d): %w", item.ag.PollingUnitID, err)
								cancelChunks()
							}
							mu.Unlock()
							return
						}
					}
					if item.insertInec {
						if err := parentResults.QueryRow().Scan(&item.inecID); err != nil {
							_ = parentResults.Close()
							_ = tx.Rollback(chunkCtx)
							mu.Lock()
							if firstErr == nil {
								firstErr = fmt.Errorf("insert inec_polling_unit_results (pu=%d): %w", item.ag.PollingUnitID, err)
								cancelChunks()
							}
							mu.Unlock()
							return
						}
					}
				}
				if err := parentResults.Close(); err != nil {
					_ = tx.Rollback(chunkCtx)
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("close parent batch: %w", err)
						cancelChunks()
					}
					mu.Unlock()
					return
				}

				// Batch 2: insert child score rows and final PU results using the collected parent IDs.
				childBatch := &pgx.Batch{}
				childCount := 0
				for i := range chunk {
					item := &chunk[i]
					if item.insertAgent {
						for _, ps := range item.agentScores {
							childBatch.Queue(`
						INSERT INTO polling_unit_result_scores (
							result_id, election_group_id, election_id, party_short_name, party_id,
							polling_unit_id, vote_count, outcome, agent_name, has_signature
						) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,true)
						ON CONFLICT (result_id, party_short_name) DO UPDATE SET
							vote_count = EXCLUDED.vote_count,
							outcome = EXCLUDED.outcome`,
								item.resultID, req.ElectionGroupID, req.ElectionID, ps.shortName, ps.partyID,
								item.ag.PollingUnitID, ps.votes, ps.outcome, item.ag.AgentName,
							)
							childCount++
						}

						childBatch.Queue(`
					INSERT INTO election_polling_unit_final_results (
						election_group_id, election_id, party_id, polling_unit_id,
						state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id, state_constituency_id,
						polling_unit_result_id, registered_voters, accredited_voters, ballot_papers_issued,
						unused_ballot_papers, spoiled_ballot_papers, votes_cast, valid_votes, rejected_votes,
						used_ballot_papers, candidate_results, matches_inec, inec_mismatch_codes, inec_mismatch_reasons,
						all_agents_matched, result_status, dispute_codes, disputed_reason, pu_outcome, disruption_code
					) VALUES (
						$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,
						$11,$12,$13,$14,$15,0,$16,$17,$18,$19,
						$20,$21,$22,$23,true,$24,$25,$26,$27,$28
					)
					ON CONFLICT (election_id, party_id, polling_unit_id) DO UPDATE SET
						valid_votes = EXCLUDED.valid_votes,
						candidate_results = EXCLUDED.candidate_results,
						matches_inec = EXCLUDED.matches_inec,
						result_status = EXCLUDED.result_status,
						pu_outcome = EXCLUDED.pu_outcome,
						updated_at = NOW()`,
							req.ElectionGroupID, req.ElectionID, req.PartyID, item.ag.PollingUnitID,
							item.ag.StateID, item.ag.LgaID, item.ag.WardID, item.ag.SenatorialDistrictID, item.ag.FederalConstituencyID, item.ag.StateConstituencyID,
							item.resultID, item.regVoters, item.accVoters, item.regVoters, max(int32(0), item.regVoters-item.votesCast),
							item.votesCast, item.validVotes, item.rejected, item.votesCast,
							item.candJSON, item.matchesINEC, item.mismatchCodes, item.mismatchReasons,
							item.agentStatus, item.disputeCodes, item.disputedReason, item.puOutcome, item.disruptionCode,
						)
						childCount++
					}

					if item.insertInec {
						for _, ps := range item.inecScores {
							childBatch.Queue(`
						INSERT INTO inec_polling_unit_result_scores (
							inec_result_id, election_group_id, election_id, party_short_name, party_id,
							polling_unit_id, vote_count, outcome, agent_name, has_signature
						) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'INEC',true)
						ON CONFLICT (inec_result_id, party_short_name) DO UPDATE SET
							vote_count = EXCLUDED.vote_count,
							outcome = EXCLUDED.outcome`,
								item.inecID, req.ElectionGroupID, req.ElectionID, ps.shortName, ps.partyID,
								item.ag.PollingUnitID, ps.votes, ps.outcome,
							)
							childCount++
						}
					}
				}

				childResults := tx.SendBatch(chunkCtx, childBatch)
				for range childCount {
					if _, err := childResults.Exec(); err != nil {
						_ = childResults.Close()
						_ = tx.Rollback(chunkCtx)
						mu.Lock()
						if firstErr == nil {
							firstErr = fmt.Errorf("insert child results batch: %w", err)
							cancelChunks()
						}
						mu.Unlock()
						return
					}
				}
				if err := childResults.Close(); err != nil {
					_ = tx.Rollback(chunkCtx)
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("close child batch: %w", err)
						cancelChunks()
					}
					mu.Unlock()
					return
				}

				if err := tx.Commit(chunkCtx); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("failed committing results simulation chunk: %w", err)
						cancelChunks()
					}
					mu.Unlock()
					return
				}

				mu.Lock()
				resp.CleanMatchCount += localCounts.CleanMatchCount
				resp.InecMismatchCount += localCounts.InecMismatchCount
				resp.AgentFlaggedCount += localCounts.AgentFlaggedCount
				resp.InecFlaggedCount += localCounts.InecFlaggedCount
				resp.OverVotingCount += localCounts.OverVotingCount
				resp.CancelledCount += localCounts.CancelledCount
				resp.InecMissingCount += localCounts.InecMissingCount
				resp.AgentMissingCount += localCounts.AgentMissingCount
				for sID, st := range localStateVotes {
					cur := stateVotes[sID]
					cur.party += st.party
					cur.total += st.total
					stateVotes[sID] = cur
				}
				for lID, lg := range localLGAVotes {
					cur := lgaVotes[lID]
					cur.party += lg.party
					cur.total += lg.total
					lgaVotes[lID] = cur
				}
				mu.Unlock()

				doneChunks := completedChunks.Add(1)
				donePUs := processedPUs.Add(int64(len(chunk)))
				if doneChunks%10 == 0 || int(donePUs) >= len(agents) {
					slog.Info("results sim: progress", "processed_pus", donePUs, "total_pus", len(agents), "chunks_done", doneChunks)
				}
			}
		}() // end go routine
	} // end of for loop

	// Dispatch all 500-PU chunk ranges to the worker pool
	for start := 0; start < len(agents); start += batchChunkSize {
		if chunkCtx.Err() != nil {
			break
		}

		// Send the next [start, end) slice of agents to an idle worker
		chunkCh <- chunkRange{
			start: start,
			end:   min(start+batchChunkSize, len(agents)),
		}
	}

	close(chunkCh) // No more chunks to send
	wg.Wait()      // Wait for all 6 workers to finish

	if firstErr != nil {
		return nil, firstErr
	}

	// Count how many states hit at least 25% of valid votes for the target party
	for _, st := range stateVotes {
		if st.total > 0 && float64(st.party)/float64(st.total) >= 0.25 {
			resp.StatesWith25Pct++
		}
	}

	// Count how many LGAs hit at least 25% of valid votes for the target party
	for _, lg := range lgaVotes {
		if lg.total > 0 && float64(lg.party)/float64(lg.total) >= 0.25 {
			resp.LGAsWith25Pct++
		}
	}

	// Rebuild pre-aggregated rollup tables for both agent and shared INEC results
	slog.Info("results sim: phase 4 rebuilding election rollups", "election_id", req.ElectionID, "party_id", req.PartyID)
	rollupSvc := election_rollups.NewService(s.pool)
	if err := rollupSvc.RebuildElectionRollups(ctx, req.ElectionID, req.ElectionGroupID, req.PartyID, election_rollups.SourceAgent); err != nil {
		return nil, fmt.Errorf("failed rebuilding agent rollups: %w", err)
	}
	if err := rollupSvc.RebuildElectionRollups(ctx, req.ElectionID, req.ElectionGroupID, 0, election_rollups.SourceINEC); err != nil {
		return nil, fmt.Errorf("failed rebuilding INEC rollups: %w", err)
	}

	resp.DurationMs = time.Since(started).Milliseconds() // Record total simulation runtime
	return resp, nil                                     // Return aggregated simulation summary
}

// RebuildElectionRollups manually rebuilds agent and shared INEC rollup tables for the selected election and party.
func (s *Service) RebuildElectionRollups(ctx context.Context, req RebuildRollupsRequest) (*RebuildRollupsResponse, error) {
	started := time.Now()
	rollupSvc := election_rollups.NewService(s.pool)

	// Rebuild the vote totals for the agent's party
	if err := rollupSvc.RebuildElectionRollups(ctx, req.ElectionID, req.ElectionGroupID, req.PartyID, election_rollups.SourceAgent); err != nil {
		return nil, fmt.Errorf("failed rebuilding agent rollups: %w", err)
	}

	// Rebuild the shared INEC vote totals (party ID 0 means shared across all parties)
	if err := rollupSvc.RebuildElectionRollups(ctx, req.ElectionID, req.ElectionGroupID, 0, election_rollups.SourceINEC); err != nil {
		return nil, fmt.Errorf("failed rebuilding INEC rollups: %w", err)
	}

	return &RebuildRollupsResponse{
		ElectionID: req.ElectionID,
		PartyID:    req.PartyID,
		DurationMs: time.Since(started).Milliseconds(),
	}, nil
}

// resolveContestingParties loads contesting parties for the election with the target party placed first.
func (s *Service) resolveContestingParties(ctx context.Context, electionID int32, targetPartyID int16) ([]simParty, error) {
	cands, err := s.queries.ListElectionCandidatesDetailedByElectionID(ctx, electionID)
	if err != nil {
		return nil, fmt.Errorf("failed listing election candidates: %w", err)
	}

	seen := make(map[int16]bool)
	var parties []simParty

	// Put target party first so index 0 is always the simulated winner.
	targetBasic, err := s.queries.GetPartyBasicInfo(ctx, targetPartyID)
	if err != nil {
		return nil, fmt.Errorf("target party not found: %w", err)
	}
	parties = append(parties, simParty{PartyID: targetBasic.ID, ShortName: strings.ToUpper(targetBasic.ShortName)})
	seen[targetBasic.ID] = true

	for _, c := range cands {
		if !seen[c.PartyID] {
			seen[c.PartyID] = true
			parties = append(parties, simParty{PartyID: c.PartyID, ShortName: strings.ToUpper(c.PartyShortName)})
		}
	}

	// Ensure major Nigerian parties are included in the pool so 2nd/3rd/4th place look realistic.
	if allParties, err := s.queries.ListParties(ctx); err == nil {
		for _, p := range allParties {
			if !seen[p.ID] {
				seen[p.ID] = true
				parties = append(parties, simParty{PartyID: p.ID, ShortName: strings.ToUpper(p.ShortName)})
			}
		}
	}

	// Order opponents (parties[1:]) so major parties come 2nd, 3rd, 4th, etc., then cap at 7 parties.
	if len(parties) > 2 {
		majorRank := map[string]int{
			"APC":  1,
			"ADC":  2,
			"NDC":  3,
			"PDP":  4,
			"SDP":  5,
			"NNPP": 6,
			"LP":   7,
			"APGA": 8,
		}
		opponents := parties[1:]
		for i := 1; i < len(opponents); i++ {
			for j := i; j > 0; j-- {
				rA, okA := majorRank[opponents[j-1].ShortName]
				if !okA {
					rA = 999
				}
				rB, okB := majorRank[opponents[j].ShortName]
				if !okB {
					rB = 999
				}
				if rB < rA {
					opponents[j-1], opponents[j] = opponents[j], opponents[j-1]
				}
			}
		}
	}

	if len(parties) > 7 {
		parties = parties[:7]
	}
	return parties, nil
}

// filterAgentsByPerStateCap caps the number of agents processed per state and returns total agents per state.
func filterAgentsByPerStateCap(agents []queries.ListSimulationResultAgentsByElectionScopeRow, maxPerState int) ([]queries.ListSimulationResultAgentsByElectionScopeRow, map[int16]int) {
	// Count total available PUs per state before capping
	totalByState := make(map[int16]int)
	for _, a := range agents {
		totalByState[a.StateID]++
	}

	// Return all agents if no per-state limit is set
	if maxPerState <= 0 {
		return agents, totalByState
	}

	// Keep at most maxPerState agents for each state
	totalAgentsInStateCount := make(map[int16]int)
	cappedAgents := make([]queries.ListSimulationResultAgentsByElectionScopeRow, 0, len(agents))

	for _, a := range agents {
		if totalAgentsInStateCount[a.StateID] < maxPerState {
			totalAgentsInStateCount[a.StateID]++
			cappedAgents = append(cappedAgents, a)
		}
	}

	return cappedAgents, totalByState
}

// chooseConstitutionalStrongholds picks states or LGAs where the target party receives strong vote shares (>=25%).
func chooseConstitutionalStrongholds(scope string, agents []queries.ListSimulationResultAgentsByElectionScopeRow, rng *rand.Rand) (map[int16]bool, map[int32]bool) {
	strongStates := make(map[int16]bool)
	strongLGAs := make(map[int32]bool)

	stateIDs := make([]int16, 0)
	stateSeen := make(map[int16]bool)
	lgaIDs := make([]int32, 0)
	lgaSeen := make(map[int32]bool)

	for _, a := range agents {
		if !stateSeen[a.StateID] {
			stateSeen[a.StateID] = true
			stateIDs = append(stateIDs, a.StateID)
		}

		if !lgaSeen[a.LgaID] {
			lgaSeen[a.LgaID] = true
			lgaIDs = append(lgaIDs, a.LgaID)
		}
	}

	if scope == "nationwide" {
		rng.Shuffle(len(stateIDs), func(i, j int) { stateIDs[i], stateIDs[j] = stateIDs[j], stateIDs[i] })
		needed := min(len(stateIDs), max(24, int(math.Ceil(float64(len(stateIDs))*0.70))))
		for i := 0; i < needed; i++ {
			strongStates[stateIDs[i]] = true
		}
		return strongStates, strongLGAs
	}

	// For state / governorship / local scopes, boost at least 2/3 of LGAs >= 25%.
	for _, s := range stateIDs {
		strongStates[s] = true
	}
	rng.Shuffle(len(lgaIDs), func(i, j int) { lgaIDs[i], lgaIDs[j] = lgaIDs[j], lgaIDs[i] })
	neededLGAs := max(1, int(math.Ceil(float64(len(lgaIDs))*0.70)))

	for i := 0; i < neededLGAs && i < len(lgaIDs); i++ {
		strongLGAs[lgaIDs[i]] = true
	}

	return strongStates, strongLGAs
}

// isStrongArea checks whether a PU belongs to a selected stronghold state (nationwide) or LGA (local).
func isStrongArea(scope string, stateID int16, lgaID int32, strongStates map[int16]bool, strongLGAs map[int32]bool) bool {
	if scope == "nationwide" {
		return strongStates[stateID]
	}
	return strongLGAs[lgaID]
}

// buildScenarioDeck builds and shuffles n PU scenarios weighted by the configured mix percentages.
func buildScenarioDeck(n int, mix ResultsSimulationMixPercentages, rng *rand.Rand) []puScenario {
	totalWeight := mix.CleanMatchPct + mix.InecMismatchPct + mix.AgentFlaggedPct +
		mix.InecFlaggedPct + mix.OverVotingPct + mix.CancelledPct +
		mix.InecMissingPct + mix.AgentMissingPct
	if totalWeight <= 0 {
		totalWeight = 100
	}

	buckets := []struct {
		sc  puScenario
		pct int
	}{
		{scenarioInecMismatch, mix.InecMismatchPct},
		{scenarioAgentFlagged, mix.AgentFlaggedPct},
		{scenarioInecFlagged, mix.InecFlaggedPct},
		{scenarioOverVoting, mix.OverVotingPct},
		{scenarioCancelled, mix.CancelledPct},
		{scenarioInecMissing, mix.InecMissingPct},
		{scenarioAgentMissing, mix.AgentMissingPct},
	}

	deck := make([]puScenario, 0, n)
	for _, b := range buckets {
		count := (n * b.pct) / totalWeight
		for i := 0; i < count && len(deck) < n; i++ {
			deck = append(deck, b.sc)
		}
	}
	for len(deck) < n {
		deck = append(deck, scenarioCleanMatch)
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

type simPartyScore struct {
	partyID   int16
	shortName string
	votes     int32
	outcome   string
}

// allocatePartyVotes distributes validVotes across contesting parties based on stronghold status or forced loss.
func allocatePartyVotes(validVotes int32, parties []simParty, isStrong bool, forceLoss bool, rng *rand.Rand) []simPartyScore {
	scores := make([]simPartyScore, len(parties))
	if len(parties) == 0 {
		return scores
	}
	if len(parties) == 1 {
		scores[0] = simPartyScore{partyID: parties[0].PartyID, shortName: parties[0].ShortName, votes: validVotes, outcome: "won"}
		return scores
	}

	var targetShare float64
	switch {
	case forceLoss:
		targetShare = 0.18 + rng.Float64()*0.14 // 18-32%, opponent gets more
	case isStrong:
		targetShare = 0.57 + rng.Float64()*0.18 // 57-75%, guaranteed PU win & >=25%
	default:
		targetShare = 0.16 + rng.Float64()*0.08 // 16-24% (below 25% + near-miss)
	}

	targetVotes := int32(math.Round(float64(validVotes) * targetShare))
	if targetVotes > validVotes {
		targetVotes = validVotes
	}
	remaining := validVotes - targetVotes

	// Allocate remaining votes across opponents (giving opponent #1 the lion's share when forceLoss).
	scores[0] = simPartyScore{partyID: parties[0].PartyID, shortName: parties[0].ShortName, votes: targetVotes}
	for i := 1; i < len(parties); i++ {
		var v int32
		if i == len(parties)-1 {
			v = remaining
		} else if i == 1 && forceLoss {
			v = int32(float64(remaining) * (0.65 + rng.Float64()*0.15))
		} else {
			v = int32(float64(remaining) * (0.45 + rng.Float64()*0.25))
		}
		if v > remaining {
			v = remaining
		}
		remaining -= v
		scores[i] = simPartyScore{partyID: parties[i].PartyID, shortName: parties[i].ShortName, votes: v}
	}

	// Ensure stronghold wins stay ahead of every opponent.
	if isStrong && !forceLoss && len(scores) > 1 && validVotes >= 4 {
		for i := 1; i < len(scores); i++ {
			if scores[i].votes >= scores[0].votes {
				shift := (scores[i].votes-scores[0].votes)/2 + 1
				if shift > scores[i].votes {
					shift = scores[i].votes
				}
				scores[i].votes -= shift
				scores[0].votes += shift
			}
		}
	}

	// Ensure forceLoss actually loses to opponent #1.
	if forceLoss && len(scores) > 1 && scores[0].votes >= scores[1].votes && validVotes >= 4 {
		shift := (scores[0].votes-scores[1].votes)/2 + 1
		if shift > scores[0].votes {
			shift = scores[0].votes
		}
		scores[0].votes -= shift
		scores[1].votes += shift
	}

	markOutcomes(scores)
	return scores
}

// flipScoresAgainstTarget reduces the target party's votes and shifts them to the top opponent for INEC mismatch cases.
func flipScoresAgainstTarget(agentScores []simPartyScore, parties []simParty, rng *rand.Rand) []simPartyScore {
	out := cloneScores(agentScores)
	if len(out) < 2 {
		return out
	}
	// Reduce target party votes by 25-55% and transfer them to opponent #1 so INEC flips/reduces party score.
	cut := int32(float64(out[0].votes) * (0.25 + rng.Float64()*0.30))
	if cut < 1 && out[0].votes > 1 {
		cut = 1
	}
	out[0].votes -= cut
	out[1].votes += cut
	_ = parties
	markOutcomes(out)
	return out
}

// cloneScores returns a shallow copy of a party score slice.
func cloneScores(in []simPartyScore) []simPartyScore {
	out := make([]simPartyScore, len(in))
	copy(out, in)
	return out
}

// markOutcomes sets each party's outcome ("won", "tie", or "lost") based on the highest vote count.
func markOutcomes(scores []simPartyScore) {
	var maxVotes int32 = -1
	maxCount := 0
	for _, s := range scores {
		if s.votes > maxVotes {
			maxVotes = s.votes
			maxCount = 1
		} else if s.votes == maxVotes {
			maxCount++
		}
	}
	for i := range scores {
		if scores[i].votes == maxVotes {
			if maxCount > 1 {
				scores[i].outcome = "tie"
			} else {
				scores[i].outcome = "won"
			}
		} else {
			scores[i].outcome = "lost"
		}
	}
}

type candidateJSONItem struct {
	PartyShortName string  `json:"party_short_name"`
	VoteCount      int32   `json:"vote_count"`
	VoteShare      float64 `json:"vote_share"`
}

// buildCandidateJSON converts party scores into JSON-serializable items with vote share percentages.
func buildCandidateJSON(scores []simPartyScore, validVotes int32) []candidateJSONItem {
	out := make([]candidateJSONItem, 0, len(scores))
	denom := float64(max(validVotes, int32(1)))
	for _, s := range scores {
		share := math.Round((float64(s.votes)/denom)*10000) / 100
		out = append(out, candidateJSONItem{
			PartyShortName: s.shortName,
			VoteCount:      s.votes,
			VoteShare:      share,
		})
	}
	return out
}
