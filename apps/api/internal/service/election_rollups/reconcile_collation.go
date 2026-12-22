package election_rollups

import (
	"context"
	"encoding/json"
	"fmt"

	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
)

type rollupScopeKey struct {
	scopeType string
	scopeID   int32
}

type sheetCandidateEntry struct {
	PartyShortName string `json:"party_short_name"`
	VoteCount      int64  `json:"vote_count"`
}

// Picks the ward, LGA, or state key for this sheet
func collationScope(row queries.ListCollationResultsForReconciliationRow) rollupScopeKey {
	switch row.FormType {
	case "EC8B":
		return rollupScopeKey{scopeType: "ward", scopeID: row.WardID.Int32}
	case "EC8C":
		return rollupScopeKey{scopeType: "lga", scopeID: row.LgaID.Int32}
	default:
		return rollupScopeKey{scopeType: "state", scopeID: int32(row.StateID)}
	}
}

// Turns saved sheet JSON into party vote totals
func parseSheetVotes(raw []byte) map[string]int64 {
	if len(raw) == 0 {
		return nil
	}

	var entries []sheetCandidateEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}

	votes := make(map[string]int64, len(entries))
	for _, e := range entries {
		votes[e.PartyShortName] += e.VoteCount
	}

	return votes
}

// voteMapsEqual compares every party across both maps, treating any omitted party as 0 votes.
func voteMapsEqual(sheetVotes, rollupVotes map[string]int64) bool {
	// Check every party on the collation sheet against the saved rollup (missing keys default to 0,
	// so e.g. ZLP: 0 vs omitted matches, while APC: 450 vs 420 or omitted returns false)
	for party, sheetVote := range sheetVotes {
		if sheetVote != rollupVotes[party] {
			return false
		}
	}

	// Reverse check: catch any party with votes in our rollup that was left off the collation sheet
	for party, rollupVote := range rollupVotes {
		if rollupVote != sheetVotes[party] {
			return false
		}
	}

	return true
}

// ReconcileCollationResults handles reconciliation for both rollup sources against collation_results
// (per party, in Go), updating the match flag only when its value changes:
//   - SourceAgent: compares that party's collation sheets against its agent PU rollups (party_id = partyID) -> matches_agent.
//   - SourceINEC:  compares every party's collation sheets against the shared scraped INEC rollups (party_id = 0) -> matches_inec.
func ReconcileCollationResults(ctx context.Context, q *queries.Queries, electionID int32, partyID int16, source string) error {
	var partyFilter pgtype.Int2
	rollupPartyID := int16(0)
	if source == SourceAgent {
		partyFilter = utils.PgInt2FromInt16(partyID)
		rollupPartyID = partyID
	}

	// Load collation sheets to reconcile: only this party's sheets for SourceAgent,
	// or every party's sheets when partyFilter is NULL for SourceINEC. Exit early if none exist.
	sheets, err := q.ListCollationResultsForReconciliation(ctx, queries.ListCollationResultsForReconciliationParams{
		ElectionID: electionID,
		PartyID:    partyFilter,
	})
	if err != nil {
		return fmt.Errorf("list collation results for reconciliation: %w", err)
	}
	if len(sheets) == 0 {
		return nil
	}

	// Load persisted ward/lga/state party vote rollups for this source:
	// party_id = partyID for SourceAgent uploads, or party_id = 0 for shared scraped INEC results.
	rollupRows, err := q.ListPartyVoteRollupsForCollationScopes(ctx, queries.ListPartyVoteRollupsForCollationScopesParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    rollupPartyID,
	})
	if err != nil {
		return fmt.Errorf("list party vote rollups for collation reconciliation: %w", err)
	}

	// Group saved votes by area (ward, LGA, state) and party
	// rollupsByScope will look like: {"ward", 12}: {"APC": 150, "PDP": 120}
	rollupsByScope := make(map[rollupScopeKey]map[string]int64)
	for _, r := range rollupRows {
		key := rollupScopeKey{scopeType: r.ScopeType, scopeID: r.ScopeID}
		if rollupsByScope[key] == nil {
			rollupsByScope[key] = make(map[string]int64)
		}

		rollupsByScope[key][r.PartyShortName] = r.VoteCount
	}

	// Compare each sheet per party and persist only when the boolean flag actually changes
	for _, sheet := range sheets {
		sheetVotes := parseSheetVotes(sheet.CandidateResults)
		rollupVotes, hasRollup := rollupsByScope[collationScope(sheet)]

		var votesMatch pgtype.Bool
		if len(sheetVotes) > 0 && hasRollup {
			votesMatch = utils.PgBool(voteMapsEqual(sheetVotes, rollupVotes))
		}

		if source == SourceAgent {
			// Skip DB write if matches_agent is already up to date (avoids unnecessary updated_at churn)
			if sheet.MatchesAgent == votesMatch {
				continue
			}

			// Persist the updated matches_agent flag for this collation sheet
			if err := q.UpdateCollationResultMatchesAgent(ctx, queries.UpdateCollationResultMatchesAgentParams{
				ID:           sheet.ID,
				MatchesAgent: votesMatch,
			}); err != nil {
				return fmt.Errorf("update matches_agent for collation result #%d: %w", sheet.ID, err)
			}
		} else {
			// Skip DB write if matches_inec is already up to date (avoids unnecessary updated_at churn)
			if sheet.MatchesInec == votesMatch {
				continue
			}

			// Persist the updated matches_inec flag for this collation sheet
			if err := q.UpdateCollationResultMatchesInec(ctx, queries.UpdateCollationResultMatchesInecParams{
				ID:          sheet.ID,
				MatchesInec: votesMatch,
			}); err != nil {
				return fmt.Errorf("update matches_inec for collation result #%d: %w", sheet.ID, err)
			}
		}
	}

	return nil
}
