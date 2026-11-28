package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"

	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type CalculateFinalResultPayload struct {
	ElectionID    int32 `json:"election_id"`
	PartyID       int16 `json:"party_id,omitempty"`
	PollingUnitID int32 `json:"polling_unit_id"`
}

// ProcessTaskCalculateFinalResult processes a task to calculate the final result for a polling unit.
// When PartyID is set, it calculates consensus for that party; when 0 (e.g. triggered by INEC grabber),
// it refreshes all parties that have ai_verified submissions for this polling unit.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskCalculateFinalResult(ctx context.Context, task *asynq.Task) error {
	var payload CalculateFinalResultPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// Agent upload or disrupted PU report: calculate consensus only for that specific party
	if payload.PartyID > 0 {
		return redisTaskProcessor.calculateFinalResultForParty(ctx, payload.ElectionID, payload.PartyID, payload.PollingUnitID)
	}

	// INEC grabber trigger (PartyID == 0): refresh INEC comparison for all parties with verified results on this PU
	partyIDs, err := redisTaskProcessor.queries.GetDistinctVerifiedPartiesForPU(ctx, queries.GetDistinctVerifiedPartiesForPUParams{
		ElectionID:    payload.ElectionID,
		PollingUnitID: payload.PollingUnitID,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch parties for PU: %w", err)
	}

	// Exit early if no party agents have uploaded verified results for this PU yet
	if len(partyIDs) == 0 {
		slog.Warn("no verified party submissions found for PU", "election_id", payload.ElectionID, "polling_unit_id", payload.PollingUnitID)
		return nil
	}

	// Re-run consensus and INEC comparison separately for each party
	for _, partyID := range partyIDs {
		if err := redisTaskProcessor.calculateFinalResultForParty(ctx, payload.ElectionID, partyID, payload.PollingUnitID); err != nil {
			return err
		}
	}

	return nil
}

func (redisTaskProcessor *RedisTaskProcessor) calculateFinalResultForParty(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32) error {
	results, err := redisTaskProcessor.queries.GetAllPollingUnitResultsByPU(ctx, queries.GetAllPollingUnitResultsByPUParams{
		ElectionID:    electionID,
		PartyID:       partyID,
		PollingUnitID: pollingUnitID,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch PU results: %w", err)
	}

	if len(results) == 0 {
		slog.Warn("no valid results found for PU", "election_id", electionID, "party_id", partyID, "polling_unit_id", pollingUnitID)
		return nil
	}

	allScores, err := redisTaskProcessor.queries.GetPollingUnitResultScoresByPU(ctx, queries.GetPollingUnitResultScoresByPUParams{
		ElectionID:    electionID,
		PollingUnitID: pollingUnitID,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch PU result scores: %w", err)
	}

	scoresByResult := make(map[int64][]queries.PollingUnitResultScore)
	for _, s := range allScores {
		scoresByResult[s.ResultID] = append(scoresByResult[s.ResultID], s)
	}

	type groupData struct {
		Hash       string
		Count      int
		BaseResult queries.PollingUnitResult
	}
	groups := make(map[string]*groupData)

	var winningGroup *groupData
	maxCount := 0

	for _, r := range results {
		var hash string
		if r.PuOutcome != "" && r.PuOutcome != constants.PUOutcomeConcluded {
			// Disrupted/cancelled polling units have no EC8A party scores, so group by outcome.
			hash = "OUTCOME:" + r.PuOutcome
		} else {
			scores := scoresByResult[r.ID]
			if len(scores) == 0 {
				continue
			}
			sort.Slice(scores, func(i, j int) bool {
				return scores[i].PartyShortName < scores[j].PartyShortName
			})
			var builder strings.Builder
			builder.WriteString("CONCLUDED:")
			for _, s := range scores {
				builder.WriteString(fmt.Sprintf("%s:%d;", s.PartyShortName, s.VoteCount))
			}
			hash = builder.String()
		}

		if g, exists := groups[hash]; exists {
			g.Count++
			if g.Count > maxCount {
				winningGroup = g
				maxCount = g.Count
			} else if g.Count == maxCount && winningGroup != nil {
				// Deterministic tie-breaking: prefer earlier submission ID or higher total votes
				if g.BaseResult.VotesCast > winningGroup.BaseResult.VotesCast ||
					(g.BaseResult.VotesCast == winningGroup.BaseResult.VotesCast && g.BaseResult.ID < winningGroup.BaseResult.ID) {
					winningGroup = g
				}
			}
		} else {
			g := &groupData{
				Hash:       hash,
				Count:      1,
				BaseResult: r,
			}
			groups[hash] = g
			if maxCount == 0 {
				winningGroup = g
				maxCount = 1
			} else if maxCount == 1 && winningGroup != nil {
				// Tie at count = 1: break deterministically
				if g.BaseResult.VotesCast > winningGroup.BaseResult.VotesCast ||
					(g.BaseResult.VotesCast == winningGroup.BaseResult.VotesCast && g.BaseResult.ID < winningGroup.BaseResult.ID) {
					winningGroup = g
				}
			}
		}
	}

	if winningGroup == nil {
		return nil
	}

	r := winningGroup.BaseResult
	validVotes := float64(r.ValidVotes)
	candList := make([]map[string]interface{}, 0, len(scoresByResult[r.ID]))
	for _, s := range scoresByResult[r.ID] {
		voteShare := 0.0
		if validVotes > 0 {
			voteShare = math.Round((float64(s.VoteCount)/validVotes)*10000) / 100
		}
		candList = append(candList, map[string]interface{}{
			"party_short_name": s.PartyShortName,
			"vote_count":       s.VoteCount,
			"vote_share":       voteShare,
			"agent_name":       s.AgentName.String,
			"has_signature":    s.HasSignature,
		})
	}
	candResults, err := json.Marshal(candList)
	if err != nil {
		candResults = []byte("[]")
	}

	var allAgentsMatched pgtype.Bool
	if len(results) > 1 {
		allAgentsMatched = pgtype.Bool{
			Bool:  winningGroup.Count == len(results),
			Valid: true,
		}
	}

	matchesInec, mismatchReasons := compareFinalResultWithINEC(ctx, redisTaskProcessor.queries, r, scoresByResult[r.ID])

	_, err = redisTaskProcessor.queries.UpsertPollingUnitFinalResult(ctx, queries.UpsertPollingUnitFinalResultParams{
		ElectionID:               r.ElectionID,
		ElectionGroupID:          r.ElectionGroupID,
		PartyID:                  pgtype.Int2{Int16: partyID, Valid: true},
		PollingUnitID:            r.PollingUnitID,
		StateID:                  r.StateID,
		SenatorialDistrictID:     r.SenatorialDistrictID,
		FederalConstituencyID:    r.FederalConstituencyID,
		StateConstituencyID:      r.StateConstituencyID,
		LgaID:                    r.LgaID,
		WardID:                   r.WardID,
		PollingUnitResultID:      pgtype.Int8{Int64: r.ID, Valid: true},
		RegisteredVoters:         r.RegisteredVoters,
		AccreditedVoters:         r.AccreditedVoters,
		BallotPapersIssued:       r.BallotPapersIssued,
		UnusedBallotPapers:       r.UnusedBallotPapers,
		SpoiledBallotPapers:      r.SpoiledBallotPapers,
		VotesCast:                r.VotesCast,
		ValidVotes:               r.ValidVotes,
		RejectedVotes:            r.RejectedVotes,
		UsedBallotPapers:         r.UsedBallotPapers,
		CandidateResults:         candResults,
		MatchingSubmissionsCount: int32(winningGroup.Count),
		TotalSubmissionsCount:    int32(len(results)),
		MatchesInec:              matchesInec,
		InecMismatchReasons:      mismatchReasons,
		AllAgentsMatched:         allAgentsMatched,
		PuOutcome:                pgtype.Text{String: r.PuOutcome, Valid: r.PuOutcome != ""},
		DisruptionCode:           r.DisruptionCode,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert final result: %w", err)
	}

	slog.Info("calculated final result for PU", "election_id", electionID, "party_id", partyID, "polling_unit_id", pollingUnitID, "matching", winningGroup.Count, "total", len(results), "matches_inec", matchesInec)

	// Trigger the cascading candidate rollup chain starting from this Ward and State Constituency
	_ = redisTaskProcessor.taskDistributor.DistributeTaskRollupSingleWard(ctx, &RollupSingleWardPayload{
		ElectionID:            r.ElectionID,
		WardID:                r.WardID.Int32,
		LGAID:                 r.LgaID.Int32,
		StateID:               r.StateID.Int16,
		StateConstituencyID:   r.StateConstituencyID.Int32,
		FederalConstituencyID: r.FederalConstituencyID.Int32,
		SenatorialDistrictID:  r.SenatorialDistrictID.Int32,
	})

	if r.StateConstituencyID.Valid && r.StateConstituencyID.Int32 > 0 {
		_ = redisTaskProcessor.taskDistributor.DistributeTaskRollupSingleStateConstituency(ctx, &RollupSingleStateConstituencyPayload{
			ElectionID:          r.ElectionID,
			StateConstituencyID: r.StateConstituencyID.Int32,
		})
	}

	return nil
}

// compareFinalResultWithINEC compares the winning agent result and its party scores against
// the INEC IReV result for the same election and polling unit.
// Returns NULL/nil when no INEC result exists yet, true/nil when everything matches,
// or false with a list of mismatch reasons when INEC is disputed or figures differ.
func compareFinalResultWithINEC(
	ctx context.Context,
	q *queries.Queries,
	agentResult queries.PollingUnitResult,
	agentScores []queries.PollingUnitResultScore,
) (pgtype.Bool, []string) {
	inecRes, err := q.GetINECPollingUnitResultByElectionAndPU(ctx, queries.GetINECPollingUnitResultByElectionAndPUParams{
		ElectionID:    agentResult.ElectionID,
		PollingUnitID: agentResult.PollingUnitID,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("failed to fetch INEC result for comparison",
				"election_id", agentResult.ElectionID,
				"polling_unit_id", agentResult.PollingUnitID,
				"err", err)
		}
		return pgtype.Bool{}, nil
	}

	var reasons []string

	// Flag disputed INEC sheets immediately even if numbers happen to match
	if inecRes.Status == constants.ResultStatusDisputed {
		if inecRes.DisputedReason.Valid && strings.TrimSpace(inecRes.DisputedReason.String) != "" {
			reasons = append(reasons, fmt.Sprintf("INEC result is disputed: %s", strings.TrimSpace(inecRes.DisputedReason.String)))
		} else {
			reasons = append(reasons, "INEC result is disputed")
		}
	}

	// If agents reported that the election did not conclude (disrupted/cancelled), any INEC EC8A upload is an automatic mismatch
	if agentResult.PuOutcome != "" && agentResult.PuOutcome != constants.PUOutcomeConcluded {
		reasons = append(reasons, fmt.Sprintf("agents reported polling unit %s, but INEC uploaded an EC8A result", agentResult.PuOutcome))
		return pgtype.Bool{Bool: false, Valid: true}, reasons
	}

	// Compare all ballot-accounting and vote-total fields
	fieldChecks := []struct {
		name     string
		agentVal int32
		inecVal  int32
	}{
		{"registered_voters", agentResult.RegisteredVoters, inecRes.RegisteredVoters},
		{"accredited_voters", agentResult.AccreditedVoters, inecRes.AccreditedVoters},
		{"ballot_papers_issued", agentResult.BallotPapersIssued, inecRes.BallotPapersIssued},
		{"unused_ballot_papers", agentResult.UnusedBallotPapers, inecRes.UnusedBallotPapers},
		{"spoiled_ballot_papers", agentResult.SpoiledBallotPapers, inecRes.SpoiledBallotPapers},
		{"used_ballot_papers", agentResult.UsedBallotPapers, inecRes.UsedBallotPapers},
		{"votes_cast", agentResult.VotesCast, inecRes.VotesCast},
		{"valid_votes", agentResult.ValidVotes, inecRes.ValidVotes},
		{"rejected_votes", agentResult.RejectedVotes, inecRes.RejectedVotes},
	}
	for _, fc := range fieldChecks {
		if fc.agentVal != fc.inecVal {
			reasons = append(reasons, fmt.Sprintf("%s (agent=%d, inec=%d)", fc.name, fc.agentVal, fc.inecVal))
		}
	}

	// Compare party-by-party vote counts
	inecScores, err := q.GetINECPollingUnitResultScoresByPU(ctx, queries.GetINECPollingUnitResultScoresByPUParams{
		ElectionID:    agentResult.ElectionID,
		PollingUnitID: agentResult.PollingUnitID,
	})
	if err != nil {
		slog.Warn("failed to fetch INEC party scores for comparison",
			"election_id", agentResult.ElectionID,
			"polling_unit_id", agentResult.PollingUnitID,
			"err", err)
		return pgtype.Bool{}, nil
	}

	agentVotes := make(map[string]int32, len(agentScores))
	partySet := make(map[string]struct{}, len(agentScores)+len(inecScores))
	for _, s := range agentScores {
		party := strings.ToUpper(strings.TrimSpace(s.PartyShortName))
		agentVotes[party] = s.VoteCount
		partySet[party] = struct{}{}
	}

	inecVotes := make(map[string]int32, len(inecScores))
	for _, s := range inecScores {
		if s.InecResultID != inecRes.ID {
			continue
		}
		party := strings.ToUpper(strings.TrimSpace(s.PartyShortName))
		inecVotes[party] = s.VoteCount
		partySet[party] = struct{}{}
	}

	parties := make([]string, 0, len(partySet))
	for p := range partySet {
		parties = append(parties, p)
	}
	sort.Strings(parties)

	for _, party := range parties {
		av := agentVotes[party]
		iv := inecVotes[party]
		if av != iv {
			reasons = append(reasons, fmt.Sprintf("party %s (agent=%d, inec=%d)", party, av, iv))
		}
	}

	if len(reasons) > 0 {
		return pgtype.Bool{Bool: false, Valid: true}, reasons
	}

	return pgtype.Bool{Bool: true, Valid: true}, nil
}

// DistributeTaskCalculateFinalResult enqueues a task to calculate the final result for a polling unit
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskCalculateFinalResult(ctx context.Context, payload *CalculateFinalResultPayload, opts ...asynq.Option) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal task payload: %w", err)
	}

	// Build a unique key per (election, party, polling_unit) tuple so duplicate uploads
	// within the debounce window are collapsed into a single task.
	uniqueKey := fmt.Sprintf("final_result:%d:%d:%d", payload.ElectionID, payload.PartyID, payload.PollingUnitID)

	// Prepend our standard options so callers can still append their own overrides.
	defaults := []asynq.Option{
		asynq.ProcessIn(2 * time.Minute), // debounce: wait 2 min before executing
		asynq.Unique(2 * time.Minute),    // deduplicate within the debounce window
		asynq.MaxRetry(3),                // retry up to 3 times on failure
		asynq.Timeout(30 * time.Second),  // fail fast if the worker stalls
		asynq.TaskID(uniqueKey),          // deterministic ID aids deduplication
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskCalculateFinalResult, jsonPayload, opts...)

	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		// Both ErrTaskIDConflict (same TaskID already queued) and ErrDuplicateTask
		// (from the Unique() option) are expected during the debounce window — not real errors.
		if errors.Is(err, asynq.ErrTaskIDConflict) || errors.Is(err, asynq.ErrDuplicateTask) {
			slog.Debug("final result task already queued, skipping duplicate",
				"election_id", payload.ElectionID, "polling_unit_id", payload.PollingUnitID)
			return nil
		}
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	slog.Info("enqueued task", "type", task.Type(), "queue", info.Queue, "max_retry", info.MaxRetry)
	return nil
}
