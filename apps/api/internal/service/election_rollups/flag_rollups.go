package election_rollups

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"free9ja/api/internal/db/queries"
)

// rebuildFlagCodeRollupsTx rebuilds election_flag_code_rollups for all 7 scopes inside an active transaction.
// For source='inec', it always rebuilds the shared party_id=0 slice plus every party enrolled in election_flag_rollup_parties.
func rebuildFlagCodeRollupsTx(ctx context.Context, q *queries.Queries, electionID, electionGroupID int32, partyID int16, source string) error {
	if source == SourceAgent {
		// Clear old agent flag counts for this election and party before rebuilding
		if err := q.DeleteFlagCodeRollupsBySlice(ctx, queries.DeleteFlagCodeRollupsBySliceParams{
			ElectionID: electionID,
			Source:     SourceAgent,
			PartyID:    partyID,
		}); err != nil {
			return fmt.Errorf("delete stale agent flag code rollups: %w", err)
		}

		// Recompute and insert agent flag counts across all 7 geographic scopes
		if err := q.InsertAgentFlagCodeRollupsAllScopes(ctx, queries.InsertAgentFlagCodeRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         partyID,
		}); err != nil {
			return fmt.Errorf("insert agent flag code rollups: %w", err)
		}

		// Done for agent source; skip the INEC branch below
		return nil
	}

	// Shared INEC slice (party_id = 0) + every enrolled party slice
	partyIDs, err := enrolledInecPartyIDs(ctx, q, electionID)
	if err != nil {
		return err
	}

	// Rebuild INEC flag counts for the shared slice (0) and each enrolled party
	for _, pid := range partyIDs {
		// Clear old INEC flag rows for this slice before inserting fresh counts
		if err := q.DeleteFlagCodeRollupsBySlice(ctx, queries.DeleteFlagCodeRollupsBySliceParams{
			ElectionID: electionID,
			Source:     SourceINEC,
			PartyID:    pid,
		}); err != nil {
			return fmt.Errorf("delete stale inec flag code rollups (party_id=%d): %w", pid, err)
		}

		// Recompute and insert INEC flag counts across all 7 geographic scopes
		if err := q.InsertInecFlagCodeRollupsAllScopes(ctx, queries.InsertInecFlagCodeRollupsAllScopesParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PartyID:         pid,
		}); err != nil {
			return fmt.Errorf("insert inec flag code rollups (party_id=%d): %w", pid, err)
		}
	}
	return nil
}

// rebuildFlagCodeRollupsIncrementalTx updates only dirty ward rows and re-aggregates parent scopes from wards.
func rebuildFlagCodeRollupsIncrementalTx(ctx context.Context, q *queries.Queries, electionID, electionGroupID int32, partyID int16, source string, wardIDs []int32) error {
	var partyIDs []int16

	// Agent source only updates this party; INEC updates shared (0) plus every enrolled party
	if source == SourceAgent {
		partyIDs = []int16{partyID}
	} else {
		// Load shared INEC slice (0) and all enrolled parties for this election
		var err error
		partyIDs, err = enrolledInecPartyIDs(ctx, q, electionID)
		if err != nil {
			return err
		}
	}

	// Rebuild only the dirty wards and re-aggregate parent scopes for each target party slice
	for _, pid := range partyIDs {
		// Clear old flag counts only for the dirty wards before recomputing them
		if err := q.DeleteFlagCodeRollupsForWards(ctx, queries.DeleteFlagCodeRollupsForWardsParams{
			ElectionID: electionID,
			Source:     source,
			PartyID:    pid,
			WardIds:    wardIDs,
		}); err != nil {
			return fmt.Errorf("delete dirty ward flag code rollups (%s, party_id=%d): %w", source, pid, err)
		}

		// Recompute dirty ward rows from the matching source table
		if source == SourceAgent {
			// Insert fresh agent flag counts for the dirty wards
			if err := q.InsertAgentFlagCodeRollupsForWards(ctx, queries.InsertAgentFlagCodeRollupsForWardsParams{
				ElectionID:      electionID,
				ElectionGroupID: electionGroupID,
				PartyID:         pid,
				WardIds:         wardIDs,
			}); err != nil {
				return fmt.Errorf("insert agent flag code rollups for dirty wards: %w", err)
			}
		} else {
			// Insert fresh INEC flag counts for the dirty wards
			if err := q.InsertInecFlagCodeRollupsForWards(ctx, queries.InsertInecFlagCodeRollupsForWardsParams{
				ElectionID:      electionID,
				ElectionGroupID: electionGroupID,
				PartyID:         pid,
				WardIds:         wardIDs,
			}); err != nil {
				return fmt.Errorf("insert inec flag code rollups for dirty wards (party_id=%d): %w", pid, err)
			}
		}

		// Clear LGA, constituency, state, and nationwide rows so they can be re-summed from wards
		if err := q.DeleteNonWardFlagCodeRollupsBySlice(ctx, queries.DeleteNonWardFlagCodeRollupsBySliceParams{
			ElectionID: electionID,
			Source:     source,
			PartyID:    pid,
		}); err != nil {
			return fmt.Errorf("delete non-ward flag code rollups (%s, party_id=%d): %w", source, pid, err)
		}

		// Re-aggregate all parent scopes directly from the updated ward rows
		if err := q.RollupFlagCodeParentsFromWards(ctx, queries.RollupFlagCodeParentsFromWardsParams{
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			Source:          source,
			PartyID:         pid,
		}); err != nil {
			return fmt.Errorf("rollup flag code parents from wards (%s, party_id=%d): %w", source, pid, err)
		}
	}
	return nil
}

// RebuildInecFlagRollupsForParty builds the sparse INEC flag-code outcome slice for one newly enrolled party.
func (s *Service) RebuildInecFlagRollupsForParty(ctx context.Context, electionID, electionGroupID int32, partyID int16) error {
	if partyID <= 0 {
		return nil
	}

	started := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin inec flag rollup tx: %w", err)
	}
	defer tx.Rollback(ctx)

	q := queries.New(tx)
	if _, err := tx.Exec(ctx, "SET LOCAL work_mem = '64MB'"); err != nil {
		return fmt.Errorf("set local work_mem for inec flag rollup: %w", err)
	}

	// Clear any existing INEC flag rows for this party before rebuilding
	if err := q.DeleteFlagCodeRollupsBySlice(ctx, queries.DeleteFlagCodeRollupsBySliceParams{
		ElectionID: electionID,
		Source:     SourceINEC,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete stale inec flag code rollups: %w", err)
	}

	// Recompute and insert INEC flag counts (including won/lost) across all geographic scopes
	if err := q.InsertInecFlagCodeRollupsAllScopes(ctx, queries.InsertInecFlagCodeRollupsAllScopesParams{
		ElectionID:      electionID,
		ElectionGroupID: electionGroupID,
		PartyID:         partyID,
	}); err != nil {
		return fmt.Errorf("insert inec flag code rollups: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit inec flag rollup tx: %w", err)
	}

	slog.Info("rebuilt inec flag code rollups for party", "election_id", electionID, "party_id", partyID, "duration_ms", time.Since(started).Milliseconds())
	return nil
}

// RebuildInecFlagRollupsForPartyWithQueries builds the sparse INEC flag-code outcome slice for one
// newly enrolled party using an existing *queries.Queries handle (for callers without direct pool access).
func RebuildInecFlagRollupsForPartyWithQueries(ctx context.Context, q *queries.Queries, electionID, electionGroupID int32, partyID int16) error {
	if partyID <= 0 {
		return nil
	}
	started := time.Now()

	// Clear any existing INEC flag rows for this party before rebuilding
	if err := q.DeleteFlagCodeRollupsBySlice(ctx, queries.DeleteFlagCodeRollupsBySliceParams{
		ElectionID: electionID,
		Source:     SourceINEC,
		PartyID:    partyID,
	}); err != nil {
		return fmt.Errorf("delete stale inec flag code rollups: %w", err)
	}

	// Recompute and insert INEC flag counts (including won/lost) across all geographic scopes
	if err := q.InsertInecFlagCodeRollupsAllScopes(ctx, queries.InsertInecFlagCodeRollupsAllScopesParams{
		ElectionID:      electionID,
		ElectionGroupID: electionGroupID,
		PartyID:         partyID,
	}); err != nil {
		return fmt.Errorf("insert inec flag code rollups: %w", err)
	}

	slog.Info("rebuilt inec flag code rollups for party", "election_id", electionID, "party_id", partyID, "duration_ms", time.Since(started).Milliseconds())
	return nil
}

// enrolledInecPartyIDs returns [0] (shared INEC totals) followed by all enrolled party IDs for the election.
func enrolledInecPartyIDs(ctx context.Context, q *queries.Queries, electionID int32) ([]int16, error) {
	enrolled, err := q.ListEnrolledFlagRollupParties(ctx, electionID)
	if err != nil {
		return nil, fmt.Errorf("list enrolled flag rollup parties: %w", err)
	}

	ids := make([]int16, 0, len(enrolled)+1)
	ids = append(ids, 0)
	ids = append(ids, enrolled...)
	return ids, nil
}
