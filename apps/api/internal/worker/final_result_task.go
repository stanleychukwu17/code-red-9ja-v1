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
	"free9ja/api/internal/utils"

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

// calculateFinalResultForParty computes consensus across a party's verified agent submissions for a PU,
// compares the winning result against INEC IReV data, saves the final result, and triggers rollups.
func (redisTaskProcessor *RedisTaskProcessor) calculateFinalResultForParty(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32) error {
	// Fetch all ai_verified submissions from this party's agents for this PU
	results, err := redisTaskProcessor.queries.GetAllPollingUnitResultsByPU(ctx, queries.GetAllPollingUnitResultsByPUParams{
		ElectionID:    electionID,
		PartyID:       partyID,
		PollingUnitID: pollingUnitID,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch PU results: %w", err)
	}

	// Nothing to calculate if this party has no verified or disputed submissions for the PU
	if len(results) == 0 {
		slog.Warn("no valid results found for PU", "election_id", electionID, "party_id", partyID, "polling_unit_id", pollingUnitID)
		return nil
	}

	// Prefer ai_verified submissions if any exist; only fall back to disputed when none are ai_verified
	var verifiedResults []queries.PollingUnitResult
	for _, r := range results {
		if r.Status == "ai_verified" {
			verifiedResults = append(verifiedResults, r)
		}
	}
	if len(verifiedResults) > 0 {
		results = verifiedResults
	}

	// Collect result IDs so we only fetch party scores belonging to this party's verified submissions
	resultIDs := make([]int64, len(results))
	for i, r := range results {
		resultIDs[i] = r.ID
	}

	// Fetch party-by-party vote scores for only those verified result IDs
	allScores, err := redisTaskProcessor.queries.GetPollingUnitResultScoresByResultIDs(ctx, resultIDs)
	if err != nil {
		return fmt.Errorf("failed to fetch PU result scores: %w", err)
	}

	// Group each party's score on the result by the result ID for quick lookup
	scoresByResultID := make(map[int64][]queries.PollingUnitResultScore)
	for _, eachPartyScore := range allScores {
		scoresByResultID[eachPartyScore.ResultID] = append(scoresByResultID[eachPartyScore.ResultID], eachPartyScore)
	}

	// Pick the result that most agents from this party agreed on
	winningGroup := findWinningConsensusGroup(results, scoresByResultID)
	if winningGroup == nil {
		return nil
	}

	result := winningGroup.BaseResult        // Winning result
	validVotes := float64(result.ValidVotes) // total valid votes in the result
	partiesList := make([]map[string]interface{}, 0, len(scoresByResultID[result.ID]))

	// Compute each party's percentage of valid votes rounded to 2 decimal places
	for _, s := range scoresByResultID[result.ID] {
		voteShare := 0.0
		if validVotes > 0 {
			voteShare = math.Round((float64(s.VoteCount)/validVotes)*10000) / 100
		}

		partiesList = append(partiesList, map[string]interface{}{
			"party_short_name": s.PartyShortName,
			"vote_count":       s.VoteCount,
			"vote_share":       voteShare,
			"agent_name":       s.AgentName.String,
			"has_signature":    s.HasSignature,
		})
	}

	// JSON marshall the result so it can be saved in JSONB format in the table
	partiesResult, err := json.Marshal(partiesList)
	if err != nil {
		partiesResult = []byte("[]")
	}

	// True when all verified agents for this PU agree (including a single submission); false if any disagreed
	allAgentsMatched := pgtype.Bool{
		Bool:  winningGroup.Count == len(results),
		Valid: true,
	}

	// Cross-check consensus result figures and party vote tallies against INEC IReV data
	matchesInec, mismatchCodes, mismatchReasons := compareFinalResultWithINEC(ctx, redisTaskProcessor.queries, result, scoresByResultID[result.ID])

	// Save (or update) this party's final result and INEC comparison flags for the polling unit
	_, err = redisTaskProcessor.queries.UpsertPollingUnitFinalResult(ctx, queries.UpsertPollingUnitFinalResultParams{
		ElectionID:               result.ElectionID,
		ElectionGroupID:          result.ElectionGroupID,
		PartyID:                  utils.PgInt2FromInt16(partyID),
		PollingUnitID:            result.PollingUnitID,
		StateID:                  result.StateID,
		SenatorialDistrictID:     result.SenatorialDistrictID,
		FederalConstituencyID:    result.FederalConstituencyID,
		StateConstituencyID:      result.StateConstituencyID,
		LgaID:                    result.LgaID,
		WardID:                   result.WardID,
		PollingUnitResultID:      utils.PgInt8FromInt64(result.ID),
		RegisteredVoters:         result.RegisteredVoters,
		AccreditedVoters:         result.AccreditedVoters,
		BallotPapersIssued:       result.BallotPapersIssued,
		UnusedBallotPapers:       result.UnusedBallotPapers,
		SpoiledBallotPapers:      result.SpoiledBallotPapers,
		VotesCast:                result.VotesCast,
		ValidVotes:               result.ValidVotes,
		RejectedVotes:            result.RejectedVotes,
		UsedBallotPapers:         result.UsedBallotPapers,
		CandidateResults:         partiesResult,
		MatchingSubmissionsCount: int32(winningGroup.Count),
		TotalSubmissionsCount:    int32(len(results)),
		MatchesInec:              matchesInec,
		InecMismatchCodes:        mismatchCodes,
		InecMismatchReasons:      mismatchReasons,
		AllAgentsMatched:         allAgentsMatched,
		ResultStatus:             utils.PgTextFromString(result.Status),
		DisputeCodes:             result.DisputeCodes,
		DisputedReason:           result.DisputedReason,
		PuOutcome:                utils.PgTextFromString(result.PuOutcome),
		DisruptionCode:           result.DisruptionCode,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert final result: %w", err)
	}

	// Mark this ward dirty so the 2-minute live rollup worker refreshes this party's rollups
	if result.WardID.Valid && result.LgaID.Valid && result.StateID.Valid {
		if err := redisTaskProcessor.queries.MarkRollupWardDirty(ctx, queries.MarkRollupWardDirtyParams{
			ElectionID:            result.ElectionID,
			Source:                "agent",
			PartyID:               partyID,
			WardID:                result.WardID.Int32,
			LgaID:                 result.LgaID.Int32,
			StateConstituencyID:   result.StateConstituencyID,
			FederalConstituencyID: result.FederalConstituencyID,
			SenatorialDistrictID:  result.SenatorialDistrictID,
			StateID:               result.StateID.Int16,
		}); err != nil {
			slog.Warn("failed to mark agent rollup ward dirty", "election_id", electionID, "party_id", partyID, "ward_id", result.WardID.Int32, "err", err)
		}
	}

	slog.Info("calculated final result for PU", "election_id", electionID, "party_id", partyID, "polling_unit_id", pollingUnitID, "matching", winningGroup.Count, "total", len(results), "matches_inec", matchesInec)
	return nil
}

// consensusGroup tracks identical submissions along with how many agents submitted them.
type consensusGroup struct {
	Hash       string
	Count      int
	BaseResult queries.PollingUnitResult
}

// findWinningConsensusGroup fingerprints each verified submission by outcome or sorted party scores
// and returns the group with the most matching submissions (tie-breaking on higher votes_cast, then earlier ID).
func findWinningConsensusGroup(
	results []queries.PollingUnitResult,
	scoresByResultID map[int64][]queries.PollingUnitResultScore,
) *consensusGroup {
	groups := make(map[string]*consensusGroup)
	var winningGroup *consensusGroup

	// looping through each separate result uploaded by an agent
	// NOTE : not looping though result scores
	for _, result := range results {
		var hash string

		if result.PuOutcome != constants.PUOutcomeConcluded {
			// Disrupted polling units have no EC8A party scores, so group by outcome.
			hash = "OUTCOME:" + result.PuOutcome
		} else {
			// Retrieve party vote breakdown for this result.ID
			// it is the array/slice of all parties scores in the result; var scores []queries.PollingUnitResultScore
			scores := scoresByResultID[result.ID]
			if len(scores) == 0 {
				continue
			}

			// Sort that submission's party scores alphabetically by PartyShortName (e.g. APC, LP, PDP)
			// before building the hash string ("CONCLUDED:APC:120;LP:45;PDP:80;").
			sort.Slice(scores, func(i, j int) bool {
				return scores[i].PartyShortName < scores[j].PartyShortName
			})

			// Go strings are immutable, so doing "+=" in a loop allocates and copies the whole string every iteration.
			// strings.Builder appends into a growable byte buffer in place and converts to a string once at the end.
			var builder strings.Builder
			builder.WriteString("CONCLUDED:")
			for _, s := range scores {
				builder.WriteString(fmt.Sprintf("%s:%d;", s.PartyShortName, s.VoteCount))
			}
			hash = builder.String() // builds the string
		}

		// Increment the match count if another agent already submitted this exact hash; otherwise start a new group
		g, exists := groups[hash]
		if exists {
			g.Count++
		} else {
			// Create a new group for this first-seen result (pointer lets g.Count++ update it directly)
			g = &consensusGroup{
				Hash:       hash,
				Count:      1,
				BaseResult: result,
			}

			groups[hash] = g
		}

		if winningGroup == nil || g.Count > winningGroup.Count {
			winningGroup = g
		} else if g.Count == winningGroup.Count {
			// Tie-breaker (e.g. 1 vs 1 or 2 vs 2): pick deterministically by higher VotesCast, then earlier ID
			if g.BaseResult.VotesCast > winningGroup.BaseResult.VotesCast ||
				(g.BaseResult.VotesCast == winningGroup.BaseResult.VotesCast && g.BaseResult.ID < winningGroup.BaseResult.ID) {
				winningGroup = g
			}
		}
	}

	return winningGroup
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
) (pgtype.Bool, []string, []string) {
	// Fetch corresponding scraped INEC IReV result for this election and polling unit
	inecRes, err := q.GetINECPollingUnitResultByElectionAndPU(ctx, queries.GetINECPollingUnitResultByElectionAndPUParams{
		ElectionID:    agentResult.ElectionID,
		PollingUnitID: agentResult.PollingUnitID,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("failed to fetch INEC result for comparison", "election_id", agentResult.ElectionID, "polling_unit_id", agentResult.PollingUnitID, "err", err)
		}
		// No INEC result available yet → return nil/null (no decision possible)
		return pgtype.Bool{}, nil, nil
	}

	// Collect all discrepancies between the agent consensus and INEC's sheet
	codeSet := make(map[string]struct{})
	var reasons []string

	// Flag disputed INEC sheets immediately even if numbers happen to match
	if inecRes.Status == constants.ResultStatusDisputed {
		codeSet[constants.INECMismatchCodeResultDisputed] = struct{}{}

		if inecRes.DisputedReason.Valid && strings.TrimSpace(inecRes.DisputedReason.String) != "" {
			reasons = append(reasons, fmt.Sprintf("INEC result is disputed: %s", strings.TrimSpace(inecRes.DisputedReason.String)))
		} else {
			reasons = append(reasons, "INEC result is disputed")
		}
	}

	// If agents reported that the election did not conclude (disrupted), any INEC EC8A upload is an automatic mismatch
	if agentResult.PuOutcome != constants.PUOutcomeConcluded {
		codeSet[constants.INECMismatchCodeDisruptedPUHasINEC] = struct{}{}
		reasons = append(reasons, fmt.Sprintf("agents reported polling unit %s, but INEC uploaded an EC8A result", agentResult.PuOutcome))
		return pgtype.Bool{Bool: false, Valid: true}, sortedMapKeys(codeSet), reasons
	}

	// Compare all ballot-accounting and vote-total fields
	fieldChecks := []struct {
		name     string
		code     string
		agentVal int32
		inecVal  int32
	}{
		{"registered_voters", constants.INECMismatchCodeBallotAccounting, agentResult.RegisteredVoters, inecRes.RegisteredVoters},
		{"accredited_voters", constants.INECMismatchCodeVoteTotals, agentResult.AccreditedVoters, inecRes.AccreditedVoters},
		{"ballot_papers_issued", constants.INECMismatchCodeBallotAccounting, agentResult.BallotPapersIssued, inecRes.BallotPapersIssued},
		{"unused_ballot_papers", constants.INECMismatchCodeBallotAccounting, agentResult.UnusedBallotPapers, inecRes.UnusedBallotPapers},
		{"spoiled_ballot_papers", constants.INECMismatchCodeBallotAccounting, agentResult.SpoiledBallotPapers, inecRes.SpoiledBallotPapers},
		{"used_ballot_papers", constants.INECMismatchCodeBallotAccounting, agentResult.UsedBallotPapers, inecRes.UsedBallotPapers},
		{"votes_cast", constants.INECMismatchCodeVoteTotals, agentResult.VotesCast, inecRes.VotesCast},
		{"valid_votes", constants.INECMismatchCodeVoteTotals, agentResult.ValidVotes, inecRes.ValidVotes},
		{"rejected_votes", constants.INECMismatchCodeVoteTotals, agentResult.RejectedVotes, inecRes.RejectedVotes},
	}
	for _, fc := range fieldChecks {
		if fc.agentVal != fc.inecVal {
			codeSet[fc.code] = struct{}{}
			reasons = append(reasons, fmt.Sprintf("%s (agent=%d, inec=%d)", fc.name, fc.agentVal, fc.inecVal))
		}
	}

	// Compare party-by-party vote counts
	inecScores, err := q.GetINECPollingUnitResultScoresByResultID(ctx, inecRes.ID)
	if err != nil {
		slog.Warn("failed to fetch INEC party scores for comparison", "election_id", agentResult.ElectionID, "polling_unit_id", agentResult.PollingUnitID, "err", err)
		return pgtype.Bool{}, nil, nil
	}

	// Index agent scores by normalized party name and collect unique parties for union comparison
	agentVotes := make(map[string]int32, len(agentScores))
	partySet := make(map[string]struct{}, len(agentScores)+len(inecScores))
	for _, agentScore := range agentScores {
		party := strings.ToUpper(strings.TrimSpace(agentScore.PartyShortName))
		agentVotes[party] = agentScore.VoteCount
		partySet[party] = struct{}{}
	}

	// Index INEC scores by normalized party name and add any INEC-only parties to partySet
	inecVotes := make(map[string]int32, len(inecScores))
	for _, inecScore := range inecScores {
		party := strings.ToUpper(strings.TrimSpace(inecScore.PartyShortName))
		inecVotes[party] = inecScore.VoteCount
		partySet[party] = struct{}{}
	}

	// Compare vote counts for every party seen on either sheet (missing parties default to 0)
	for _, party := range sortedMapKeys(partySet) {
		av := agentVotes[party]
		iv := inecVotes[party]
		if av != iv {
			codeSet[constants.INECMismatchCodePartyVotes] = struct{}{}
			reasons = append(reasons, fmt.Sprintf("party %s (agent=%d, inec=%d)", party, av, iv))
		}
	}

	// Return false with sorted mismatch codes and human-readable reasons if any discrepancy was found
	if len(reasons) > 0 {
		return pgtype.Bool{Bool: false, Valid: true}, sortedMapKeys(codeSet), reasons
	}

	// Perfect match: all ballot metrics and party breakdown scores align with undisputed INEC data
	return pgtype.Bool{Bool: true, Valid: true}, nil, nil
}

// sortedMapKeys extracts all keys from a string set into an alphabetically sorted slice
// so mismatch codes and party comparisons are always in a deterministic order.
func sortedMapKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	return keys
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
		asynq.ProcessIn(15 * time.Second), // debounce: wait 15s before executing
		asynq.Unique(15 * time.Second),    // deduplicate within the debounce window
		asynq.MaxRetry(3),                 // retry up to 3 times on failure
		asynq.Timeout(30 * time.Second),   // fail fast if the worker stalls
		asynq.TaskID(uniqueKey),           // deterministic ID aids deduplication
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

	slog.Info("enqueued final result task", "type", task.Type(), "task_id", info.ID, "election_id", payload.ElectionID, "party_id", payload.PartyID, "polling_unit_id", payload.PollingUnitID, "queue", info.Queue, "max_retry", info.MaxRetry, "process_at", info.NextProcessAt)
	return nil
}
