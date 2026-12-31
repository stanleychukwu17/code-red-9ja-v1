package election_rollups

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	SourceAgent = "agent"
	SourceINEC  = "inec"

	// When a single flush tick sees at least this many dirty wards, run a full rebuild instead of incremental
	maxIncrementalDirtyWards = 500
)

type Service struct {
	pool    *pgxpool.Pool
	queries *queries.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool:    pool,
		queries: queries.New(pool),
	}
}

// MarkWardDirty enqueues a ward for the throttled live election-day rollup worker.
// Updates marked_at on conflict so uploads arriving during an active rebuild are picked up on the next flush.
func (s *Service) MarkWardDirty(
	ctx context.Context,
	electionID int32,
	source string,
	partyID int16,
	wardID, lgaID int32,
	stateConstID, fedConstID, senDistID *int32,
	stateID int16,
) error {
	if source == SourceINEC {
		partyID = 0
	}

	return s.queries.MarkRollupWardDirty(ctx, queries.MarkRollupWardDirtyParams{
		ElectionID:            electionID,
		Source:                source,
		PartyID:               partyID,
		WardID:                wardID,
		LgaID:                 lgaID,
		StateConstituencyID:   utils.PgInt4FromPtr(stateConstID),
		FederalConstituencyID: utils.PgInt4FromPtr(fedConstID),
		SenatorialDistrictID:  utils.PgInt4FromPtr(senDistID),
		StateID:               stateID,
	})
}

// ClearElectionRollups removes agent rollups for (electionID, partyID) and shared INEC rollups (party_id = 0).
// Only called in dev when resetting simulated results.
func (s *Service) ClearElectionRollups(ctx context.Context, electionID int32, partyID int16) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin clear rollups tx: %w", err)
	}
	defer tx.Rollback(ctx)

	q := queries.New(tx)
	// Delete unit-level result summaries (agent rows for partyID + shared INEC rows)
	if err := q.ClearElectionResultRollups(ctx, queries.ClearElectionResultRollupsParams{
		ElectionID: electionID,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("clear election_result_rollups: %w", err)
	}

	// Delete per-party vote score rollups (agent rows for partyID + shared INEC rows)
	if err := q.ClearElectionPartyVoteRollups(ctx, queries.ClearElectionPartyVoteRollupsParams{
		ElectionID: electionID,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("clear election_party_vote_rollups: %w", err)
	}

	// Delete sparse flag code rollups (agent + enrolled INEC rows for partyID + shared INEC rows)
	if err := q.ClearElectionFlagCodeRollups(ctx, queries.ClearElectionFlagCodeRollupsParams{
		ElectionID: electionID,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("clear election_flag_code_rollups: %w", err)
	}

	// Drop any pending dirty-ward entries so the cron doesn't rebuild cleared results
	if err := q.ClearElectionRollupDirtyQueue(ctx, queries.ClearElectionRollupDirtyQueueParams{
		ElectionID: electionID,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("clear election_rollup_dirty_queue: %w", err)
	}

	return tx.Commit(ctx)
}

// RebuildElectionRollups atomically rebuilds both rollup tables for one (election_id, source, party_id)
// using single-pass GROUPING SETS queries inside one transaction so readers always see a consistent
// snapshot with zero ghost rows.
func (s *Service) RebuildElectionRollups(ctx context.Context, electionID, electionGroupID int32, partyID int16, source string) error {
	// Reject unknown sources before touching the DB
	if source != SourceAgent && source != SourceINEC {
		return fmt.Errorf("invalid rollup source %q: must be 'agent' or 'inec'", source)
	}

	// INEC rollups are shared across all parties, so always normalize party_id to the 0 sentinel
	if source == SourceINEC {
		partyID = 0
	}

	started := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin rebuild rollups tx: %w", err)
	}
	defer tx.Rollback(ctx)

	q := queries.New(tx)
	slog.Info("rebuilding election rollups", "election_id", electionID, "source", source, "party_id", partyID)
	// Keep GROUPING SETS hash/sort tables in RAM instead of spilling to disk at Postgres's 4MB default (auto-resets on tx end)
	if _, err := tx.Exec(ctx, "SET LOCAL work_mem = '64MB'"); err != nil {
		return fmt.Errorf("set local work_mem for rollup rebuild: %w", err)
	}

	// 1. Delete existing rows for this slice (prevents stale ghost rows; MV-CC keeps old snapshot visible until COMMIT)
	stepStart := time.Now()
	// Clear unit-level result summaries & counts (election_result_rollups)
	if err := q.DeleteElectionResultRollupsBySlice(ctx, queries.DeleteElectionResultRollupsBySliceParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete stale election_result_rollups: %w", err)
	}

	// Clear per-party vote scores & won-unit counts (election_party_vote_rollups)
	if err := q.DeleteElectionPartyVoteRollupsBySlice(ctx, queries.DeleteElectionPartyVoteRollupsBySliceParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete stale election_party_vote_rollups: %w", err)
	}
	deleteMs := time.Since(stepStart).Milliseconds()

	// 2. Rebuild unit-level summaries & per-party vote totals across all 7 scopes in one scan per table
	var insertResultsMs, insertVotesMs int64
	if source == SourceAgent {
		// Aggregates agent PU summaries (reported/flagged/over-voted/cancelled counts, totals) across all 7 scopes
		stepStart = time.Now()
		if err := q.InsertAgentResultRollupsAllScopes(ctx, queries.InsertAgentResultRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         partyID,
		}); err != nil {
			return fmt.Errorf("insert agent result rollups: %w", err)
		}
		insertResultsMs = time.Since(stepStart).Milliseconds()

		// Aggregates agent per-party vote scores across all 7 scopes
		stepStart = time.Now()
		if err := q.InsertAgentPartyVoteRollupsAllScopes(ctx, queries.InsertAgentPartyVoteRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         partyID,
		}); err != nil {
			return fmt.Errorf("insert agent party vote rollups: %w", err)
		}
		insertVotesMs = time.Since(stepStart).Milliseconds()
	} else {
		// Aggregates INEC PU summaries (reported/flagged/over-voted/cancelled counts, totals) across all 7 scopes
		stepStart = time.Now()
		if err := q.InsertInecResultRollupsAllScopes(ctx, queries.InsertInecResultRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
		}); err != nil {
			return fmt.Errorf("insert inec result rollups: %w", err)
		}
		insertResultsMs = time.Since(stepStart).Milliseconds()

		// Aggregates INEC per-party vote scores across all 7 scopes
		stepStart = time.Now()
		if err := q.InsertInecPartyVoteRollupsAllScopes(ctx, queries.InsertInecPartyVoteRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
		}); err != nil {
			return fmt.Errorf("insert inec party vote rollups: %w", err)
		}
		insertVotesMs = time.Since(stepStart).Milliseconds()
	}

	// 3. Backfill leading party on result rollups, mark is_leading on party vote rollups, and count won units
	// Avoid O(N^2) nested-loop plans when rollup tables are empty/stale inside the rebuild transaction
	if _, err := tx.Exec(ctx, "SET LOCAL enable_nestloop = off"); err != nil {
		return fmt.Errorf("disable nestloop for leader backfill: %w", err)
	}
	stepStart = time.Now()
	if err := q.BackfillResultRollupLeaders(ctx, queries.BackfillResultRollupLeadersParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("backfill result rollup leaders: %w", err)
	}
	backfillLeadersMs := time.Since(stepStart).Milliseconds()

	stepStart = time.Now()
	if err := q.MarkPartyVoteRollupLeaders(ctx, queries.MarkPartyVoteRollupLeadersParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("mark party vote rollup leaders: %w", err)
	}
	markLeadingMs := time.Since(stepStart).Milliseconds()

	stepStart = time.Now()
	if err := q.BackfillNationwideWonCounts(ctx, queries.BackfillNationwideWonCountsParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("backfill nationwide won counts: %w", err)
	}
	wonCountsMs := time.Since(stepStart).Milliseconds()

	// 4. Rebuild sparse flag code rollups (shared INEC + enrolled parties, or owning agent party)
	if err := rebuildFlagCodeRollupsTx(ctx, q, electionID, electionGroupID, partyID, source); err != nil {
		return fmt.Errorf("rebuild flag code rollups (%s): %w", source, err)
	}

	// 5. Refresh precomputed matches_agent / matches_inec flags on collation_results in the same tx
	if err := ReconcileCollationResults(ctx, q, electionID, partyID, source); err != nil {
		return fmt.Errorf("reconcile collation results (%s): %w", source, err)
	}

	stepStart = time.Now()
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rebuild rollups tx: %w", err)
	}
	commitMs := time.Since(stepStart).Milliseconds()

	slog.Info("rebuilt election rollups", "election_id", electionID, "source", source, "party_id", partyID, "delete_ms", deleteMs, "insert_results_ms", insertResultsMs, "insert_votes_ms", insertVotesMs, "backfill_leaders_ms", backfillLeadersMs, "mark_leading_ms", markLeadingMs, "won_counts_ms", wonCountsMs, "commit_ms", commitMs, "duration_ms", time.Since(started).Milliseconds())
	return nil
}

// rebuildIncrementalForWards recomputes only the dirty ward rows from raw PU tables,
// then re-aggregates the 6 parent scopes directly from the persisted ward rows (skipping untouched wards).
func (s *Service) rebuildIncrementalForWards(
	ctx context.Context,
	electionID int32,
	electionGroupID int32,
	partyID int16,
	source string,
	wardIDs []int32,
	lgaIDs []int32,
	stateIDs []int16,
) error {
	if source != SourceAgent && source != SourceINEC {
		return fmt.Errorf("invalid rollup source %q", source)
	}
	if source == SourceINEC {
		partyID = 0
	}

	started := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin incremental rollup tx: %w", err)
	}
	defer tx.Rollback(ctx)

	q := queries.New(tx)
	// Keep GROUPING SETS hash/sort tables in RAM instead of spilling at Postgres's 4MB default
	if _, err := tx.Exec(ctx, "SET LOCAL work_mem = '64MB'"); err != nil {
		return fmt.Errorf("set local work_mem for incremental rollup: %w", err)
	}

	// 1. Delete only the dirty ward rows from both rollup tables
	stepStart := time.Now()
	if err := q.DeleteResultRollupsForWards(ctx, queries.DeleteResultRollupsForWardsParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
		WardIds:    wardIDs,
	}); err != nil {
		return fmt.Errorf("delete dirty ward result rollups: %w", err)
	}
	if err := q.DeletePartyVoteRollupsForWards(ctx, queries.DeletePartyVoteRollupsForWardsParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
		WardIds:    wardIDs,
	}); err != nil {
		return fmt.Errorf("delete dirty ward party vote rollups: %w", err)
	}
	deleteMs := time.Since(stepStart).Milliseconds()

	// 2. Recompute only the dirty ward rows from the raw PU result tables
	stepStart = time.Now()
	if source == SourceAgent {
		if err := q.InsertAgentResultRollupsForWards(ctx, queries.InsertAgentResultRollupsForWardsParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         partyID,
			StateIds:        stateIDs,
			LgaIds:          lgaIDs,
			WardIds:         wardIDs,
		}); err != nil {
			return fmt.Errorf("insert agent result rollups for dirty wards: %w", err)
		}
		if err := q.InsertAgentPartyVoteRollupsForWards(ctx, queries.InsertAgentPartyVoteRollupsForWardsParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         partyID,
			StateIds:        stateIDs,
			LgaIds:          lgaIDs,
			WardIds:         wardIDs,
		}); err != nil {
			return fmt.Errorf("insert agent party vote rollups for dirty wards: %w", err)
		}
	} else {
		if err := q.InsertInecResultRollupsForWards(ctx, queries.InsertInecResultRollupsForWardsParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			WardIds:         wardIDs,
		}); err != nil {
			return fmt.Errorf("insert inec result rollups for dirty wards: %w", err)
		}
		if err := q.InsertInecPartyVoteRollupsForWards(ctx, queries.InsertInecPartyVoteRollupsForWardsParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			WardIds:         wardIDs,
		}); err != nil {
			return fmt.Errorf("insert inec party vote rollups for dirty wards: %w", err)
		}
	}
	recomputeWardsMs := time.Since(stepStart).Milliseconds()

	// 3. Re-aggregate the 6 parent scopes directly from persisted ward rows joined to wards (~8.8k wards)
	stepStart = time.Now()
	if err := q.DeleteNonWardResultRollupsBySlice(ctx, queries.DeleteNonWardResultRollupsBySliceParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete non-ward result rollups: %w", err)
	}
	if err := q.DeleteNonWardPartyVoteRollupsBySlice(ctx, queries.DeleteNonWardPartyVoteRollupsBySliceParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete non-ward party vote rollups: %w", err)
	}
	if err := q.RollupResultParentsFromWards(ctx, queries.RollupResultParentsFromWardsParams{
		ElectionID:      electionID,
		ElectionGroupID: electionGroupID,
		Source:          source,
		PartyID:         partyID,
	}); err != nil {
		return fmt.Errorf("rollup result parents from wards: %w", err)
	}
	if err := q.RollupPartyVoteParentsFromWards(ctx, queries.RollupPartyVoteParentsFromWardsParams{
		ElectionID:      electionID,
		ElectionGroupID: electionGroupID,
		Source:          source,
		PartyID:         partyID,
	}); err != nil {
		return fmt.Errorf("rollup party vote parents from wards: %w", err)
	}
	rollupParentsMs := time.Since(stepStart).Milliseconds()

	// 4. Refresh leading party, is_leading flags, and won-unit counts (avoid O(N^2) nested-loop plans)
	stepStart = time.Now()
	if _, err := tx.Exec(ctx, "SET LOCAL enable_nestloop = off"); err != nil {
		return fmt.Errorf("disable nestloop for leader backfill: %w", err)
	}
	if err := q.BackfillResultRollupLeaders(ctx, queries.BackfillResultRollupLeadersParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("backfill result rollup leaders: %w", err)
	}
	if err := q.MarkPartyVoteRollupLeaders(ctx, queries.MarkPartyVoteRollupLeadersParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("mark party vote rollup leaders: %w", err)
	}
	if err := q.BackfillNationwideWonCounts(ctx, queries.BackfillNationwideWonCountsParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("backfill nationwide won counts: %w", err)
	}
	leadersMs := time.Since(stepStart).Milliseconds()

	// 5. Incrementally refresh sparse flag code rollups for dirty wards + parent scopes
	if err := rebuildFlagCodeRollupsIncrementalTx(ctx, q, electionID, electionGroupID, partyID, source, wardIDs); err != nil {
		return fmt.Errorf("incremental flag code rollups (%s): %w", source, err)
	}

	// 6. Refresh precomputed matches_agent / matches_inec flags on collation_results in the same tx
	if err := ReconcileCollationResults(ctx, q, electionID, partyID, source); err != nil {
		return fmt.Errorf("reconcile collation results (%s): %w", source, err)
	}

	stepStart = time.Now()
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit incremental rollup tx: %w", err)
	}
	commitMs := time.Since(stepStart).Milliseconds()

	slog.Info("incrementally flushed dirty election rollups", "election_id", electionID, "source", source, "party_id", partyID, "dirty_wards", len(wardIDs), "delete_ms", deleteMs, "recompute_wards_ms", recomputeWardsMs, "rollup_parents_ms", rollupParentsMs, "leaders_ms", leadersMs, "commit_ms", commitMs, "duration_ms", time.Since(started).Milliseconds())
	return nil
}

// FlushDirtyRollups lists all dirty (election_id, source, party_id) slices, updates each one
// incrementally from dirty wards (or falls back to a full rebuild for large bursts),
// and only acknowledges rows marked at or before the snapshot time after the tx commits.
func (s *Service) FlushDirtyRollups(ctx context.Context) (int, error) {
	// Fetch distinct (election_id, source, party_id) slices that have dirty wards, along with each slice's latest marked_at snapshot
	slices, err := s.queries.ListDirtyRollupSlices(ctx)
	if err != nil {
		return 0, fmt.Errorf("list dirty rollup slices: %w", err)
	}
	if len(slices) == 0 {
		return 0, nil
	}

	// Count how many dirty slices succeeded in this flush pass
	rebuilt := 0

	// Process each dirty slice sequentially to avoid overloading the Postgres pool
	for _, sl := range slices {
		dirtyWards, err := s.queries.ListDirtyRollupWardsForSlice(ctx, queries.ListDirtyRollupWardsForSliceParams{
			ElectionID: sl.ElectionID,
			Source:     sl.Source,
			PartyID:    sl.PartyID,
			MarkedAt:   sl.MaxMarkedAt,
		})
		if err != nil {
			slog.Error("failed listing dirty wards for slice; leaving dirty rows for retry", "election_id", sl.ElectionID, "source", sl.Source, "party_id", sl.PartyID, "err", err)
			continue
		}
		if len(dirtyWards) == 0 {
			continue
		}

		// Fall back to full rebuild on massive bursts; otherwise update only dirty wards + parent scopes
		if len(dirtyWards) >= maxIncrementalDirtyWards {
			err = s.RebuildElectionRollups(ctx, sl.ElectionID, sl.ElectionGroupID, sl.PartyID, sl.Source)
		} else {
			wardIDs := make([]int32, 0, len(dirtyWards))
			lgaSeen := make(map[int32]struct{}, len(dirtyWards))
			stateSeen := make(map[int16]struct{}, len(dirtyWards))
			lgaIDs := make([]int32, 0, len(dirtyWards))
			stateIDs := make([]int16, 0, len(dirtyWards))
			for _, w := range dirtyWards {
				wardIDs = append(wardIDs, w.WardID)
				if _, ok := lgaSeen[w.LgaID]; !ok {
					lgaSeen[w.LgaID] = struct{}{}
					lgaIDs = append(lgaIDs, w.LgaID)
				}
				if _, ok := stateSeen[w.StateID]; !ok {
					stateSeen[w.StateID] = struct{}{}
					stateIDs = append(stateIDs, w.StateID)
				}
			}
			err = s.rebuildIncrementalForWards(ctx, sl.ElectionID, sl.ElectionGroupID, sl.PartyID, sl.Source, wardIDs, lgaIDs, stateIDs)
		}
		if err != nil {
			slog.Error("flush dirty rollup slice failed; leaving dirty rows for retry", "election_id", sl.ElectionID, "source", sl.Source, "party_id", sl.PartyID, "err", err)
			continue
		}

		// Delete only dirty rows marked at or before this snapshot (newer arrivals stay for the next tick)
		if err := s.queries.AckDirtyRollupSlice(ctx, queries.AckDirtyRollupSliceParams{
			ElectionID: sl.ElectionID,
			Source:     sl.Source,
			PartyID:    sl.PartyID,
			MarkedAt:   sl.MaxMarkedAt,
		}); err != nil {
			slog.Warn("failed acknowledging dirty rollup slice", "election_id", sl.ElectionID, "source", sl.Source, "party_id", sl.PartyID, "err", err)
		}

		rebuilt++
	}
	return rebuilt, nil
}
