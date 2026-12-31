package controlcenter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/service/election_rollups"
	teamservice "free9ja/api/internal/service/team"
	"free9ja/api/internal/utils"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	queries                      *queries.Queries
	rdb                          *redis.Client
	senatorialDistrictsService   SenatorialDistrictLookup
	federalConstituenciesService FederalConstituencyLookup
	stateConstituenciesService   StateConstituencyLookup
	bodiesService                LGALookup
	wardsService                 WardLookup
	pollingUnitsService          PollingUnitLookup
	electionsService             ElectionLookup
	teamService                  TeamLookup
}

func NewService(
	q *queries.Queries,
	rdb *redis.Client,
	senatorialDistrictsService SenatorialDistrictLookup,
	federalConstituenciesService FederalConstituencyLookup,
	stateConstituenciesService StateConstituencyLookup,
	bodiesService LGALookup,
	wardsService WardLookup,
	pollingUnitsService PollingUnitLookup,
	electionsService ElectionLookup,
	teamService TeamLookup,
) *Service {
	return &Service{
		queries:                      q,
		rdb:                          rdb,
		senatorialDistrictsService:   senatorialDistrictsService,
		federalConstituenciesService: federalConstituenciesService,
		stateConstituenciesService:   stateConstituenciesService,
		bodiesService:                bodiesService,
		wardsService:                 wardsService,
		pollingUnitsService:          pollingUnitsService,
		electionsService:             electionsService,
		teamService:                  teamService,
	}
}

// Makes the Redis key name for one user's access.
func (s *Service) accessCacheKey(userID int64, partyID int16, electionGroupID int32) string {
	return fmt.Sprintf("%s%d:party:%d:eg:%d", db.RedisControlCenterAccess, userID, partyID, electionGroupID)
}

// GetUserAccess returns a user's control-center access row for a party and election group, using Redis cache first.
func (s *Service) GetUserAccess(ctx context.Context, userID int64, partyID int16, electionGroupID int32) (*queries.GetControlCenterAccessByUserPartyAndElectionGroupRow, error) {
	if userID <= 0 || partyID <= 0 || electionGroupID <= 0 {
		return nil, errors.New("user_id, party_id, and election_group_id must be positive")
	}

	// Check Redis cache first.
	if cached, err := s.rdb.Get(ctx, s.accessCacheKey(userID, partyID, electionGroupID)).Bytes(); err == nil {
		var row queries.GetControlCenterAccessByUserPartyAndElectionGroupRow
		if jsonErr := json.Unmarshal(cached, &row); jsonErr == nil {
			return &row, nil
		}
	}

	// If not in Redis, ask the database.
	row, err := s.queries.GetControlCenterAccessByUserPartyAndElectionGroup(ctx, queries.GetControlCenterAccessByUserPartyAndElectionGroupParams{
		UserID:          userID,
		PartyID:         partyID,
		ElectionGroupID: electionGroupID,
	})
	if err != nil {
		// No row means this user has no access.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	// Save it in Redis for next time.
	if jsonBytes, mErr := json.Marshal(row); mErr == nil {
		_ = s.rdb.Set(ctx, s.accessCacheKey(userID, partyID, electionGroupID), jsonBytes, db.RedisSevenDaysTTL).Err()
	}

	return &row, nil
}

// Checks if a place is inside the user's allowed state.
func belongsToState(err error, recordStateID, allowedStateID int32) bool {
	return err == nil && recordStateID == allowedStateID
}

// ResolveScopedFilters ensures every requested geo ID belongs to the user's allowed scope.
func (s *Service) ResolveScopedFilters(ctx context.Context, scope string, allowedStateID *int16, req ScopedGeoFilters) ScopedGeoFilters {
	// National users can see every place.
	if scope == "national" {
		s.expandDistrictOrConstituencyLGAs(ctx, &req)
		return req
	}

	// If the state is missing, block all filters.
	if scope != "state" || allowedStateID == nil || *allowedStateID <= 0 {
		return ScopedGeoFilters{}
	}

	// Always lock them to their own state.
	stateID32 := int32(*allowedStateID)
	req.StateID = allowedStateID

	// Drop any smaller place that is not inside their state.
	if req.SenatorialDistrictID != nil {
		row, err := s.senatorialDistrictsService.GetSenatorialDistrictByID(ctx, *req.SenatorialDistrictID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.SenatorialDistrictID = nil
		}
	}

	// Drop the federal constituency if it is not in this state
	if req.FederalConstituencyID != nil {
		row, err := s.federalConstituenciesService.GetFederalConstituencyByID(ctx, *req.FederalConstituencyID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.FederalConstituencyID = nil
		}
	}

	// Drop the state constituency if it is not in this state
	if req.StateConstituencyID != nil {
		row, err := s.stateConstituenciesService.GetStateConstituencyByID(ctx, *req.StateConstituencyID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.StateConstituencyID = nil
		}
	}

	// Drop the LGA if it is not in this state
	if req.LgaID != nil {
		row, err := s.bodiesService.GetLGAByID(ctx, *req.LgaID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.LgaID = nil
		}
	}

	// Drop the ward if it is not in this state
	if req.WardID != nil {
		row, err := s.wardsService.GetWardByID(ctx, *req.WardID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.WardID = nil
		}
	}

	// Drop the polling unit if it is not in this state
	if req.PollingUnitID != nil {
		row, err := s.pollingUnitsService.GetPollingUnitByID(ctx, *req.PollingUnitID)
		if !belongsToState(err, row.StateID, stateID32) {
			req.PollingUnitID = nil
		}
	}

	s.expandDistrictOrConstituencyLGAs(ctx, &req)
	return req
}

// Finds all LGA IDs inside a senatorial district or federal constituency when no single LGA is picked.
func (s *Service) expandDistrictOrConstituencyLGAs(ctx context.Context, req *ScopedGeoFilters) {
	if req.LgaID != nil {
		req.LgaIDs = []int32{*req.LgaID}
		return
	}
	if req.WardID != nil || req.PollingUnitID != nil {
		return
	}
	if req.SenatorialDistrictID == nil && req.FederalConstituencyID == nil {
		return
	}

	// Stop if there is no state ID
	if req.StateID == nil || *req.StateID <= 0 {
		return
	}

	// Get all LGAs in that state
	lgas, err := s.bodiesService.GetLGAs(ctx, int32(*req.StateID))
	if err != nil {
		return
	}

	// Keep only the LGAs inside the chosen district or constituency
	var ids []int32
	for _, lga := range lgas {
		if req.FederalConstituencyID != nil {
			if lga.FederalConstituencyID.Valid && lga.FederalConstituencyID.Int32 == *req.FederalConstituencyID {
				ids = append(ids, lga.ID)
			}
		} else if req.SenatorialDistrictID != nil {
			if lga.SenatorialDistrictID.Valid && lga.SenatorialDistrictID.Int32 == *req.SenatorialDistrictID {
				ids = append(ids, lga.ID)
			}
		}
	}

	// Save those matching LGA IDs
	if len(ids) > 0 {
		req.LgaIDs = ids
	}
}

// CountPartyAgents counts party agents assigned for a party in an election group, filtered by geo scope.
func (s *Service) CountPartyAgents(ctx context.Context, electionGroupID int32, partyID int16, geo ScopedGeoFilters) (int64, error) {
	return s.queries.CountPartyAgentsByElectionGroupAndParty(ctx, queries.CountPartyAgentsByElectionGroupAndPartyParams{
		ElectionGroupID: electionGroupID,
		PartyID:         partyID,
		StateID:         utils.PgInt2FromPtrNullable(geo.StateID),
		LgaID:           utils.PgInt4FromPtr(geo.LgaID),
		LgaIds:          geo.LgaIDs,
		WardID:          utils.PgInt4FromPtr(geo.WardID),
		PollingUnitID:   utils.PgInt4FromPtr(geo.PollingUnitID),
	})
}

// resolveRollupScope maps ScopedGeoFilters to the tightest pre-aggregated rollup scope.
// Returns ok=false for single polling-unit filters or arbitrary LGA lists (not stored as a single rollup row).
func resolveRollupScope(geo ScopedGeoFilters) (scopeType string, scopeID int32, ok bool) {
	// Single polling units aren't stored in rollup tables; fall back to the live query
	if geo.PollingUnitID != nil {
		return "", 0, false
	}

	// Pick the smallest area filter that is set
	if geo.WardID != nil {
		return "ward", *geo.WardID, true
	}
	if geo.LgaID != nil {
		return "lga", *geo.LgaID, true
	}
	if geo.StateConstituencyID != nil {
		return "state_constituency", *geo.StateConstituencyID, true
	}
	if geo.FederalConstituencyID != nil {
		return "federal_constituency", *geo.FederalConstituencyID, true
	}
	if geo.SenatorialDistrictID != nil {
		return "senatorial_district", *geo.SenatorialDistrictID, true
	}

	// Arbitrary LGA list (mainly populated for senatorial districts or federal constituencies when no single scope ID is set)
	if len(geo.LgaIDs) > 0 {
		return "", 0, false
	}

	// Otherwise, use the state filter if one is set
	if geo.StateID != nil {
		return "state", int32(*geo.StateID), true
	}

	// If no area filter is set, use nationwide
	return "nationwide", 0, true
}

// GetPartyResultUploadSummary counts uploaded, disrupted, and INEC-mismatched final results for a party.
// Reads from pre-aggregated election_result_rollups when available, falling back to the live query.
func (s *Service) GetPartyResultUploadSummary(ctx context.Context, params PartyResultUploadSummaryParams) (queries.GetPartyResultUploadSummaryCountsRow, error) {

	// Check if the selected area has a saved summary
	if scopeType, scopeID, ok := resolveRollupScope(params.Geo); ok {
		// Look up the saved summary counts for this party and area
		rollup, err := s.queries.GetElectionResultRollup(ctx, queries.GetElectionResultRollupParams{
			ElectionID: params.ElectionID,
			Source:     election_rollups.SourceAgent,
			PartyID:    params.PartyID,
			ScopeType:  scopeType,
			ScopeID:    scopeID,
		})

		// Return the saved counts if we found them
		if err == nil {
			return queries.GetPartyResultUploadSummaryCountsRow{
				UploadedCount:              int64(rollup.UploadedCount),
				DisruptedCount:             int64(rollup.DisruptedCount),
				InecMismatchCount:          int64(rollup.InecMismatchCount),
				AgentsFlaggedCount:         int64(rollup.FlaggedCount),
				DisruptedInecUploadedCount: int64(rollup.DisruptedInecUploadedCount),
			}, nil
		}

		// Stop and return the error unless it just means no summary was saved yet
		if !errors.Is(err, pgx.ErrNoRows) {
			return queries.GetPartyResultUploadSummaryCountsRow{}, err
		}
	}

	// No saved summary found, so count directly from the database
	return s.queries.GetPartyResultUploadSummaryCounts(ctx, queries.GetPartyResultUploadSummaryCountsParams{
		ElectionID:    params.ElectionID,
		PartyID:       utils.PgInt2FromInt16(params.PartyID),
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
	})
}

// CountPollingUnitsForSummary reads pre-computed polling_units_count for the tightest scope between election and geo filters.
func (s *Service) CountPollingUnitsForSummary(ctx context.Context, electionID int32, geo ScopedGeoFilters) (int64, error) {
	// One polling unit picked means the total is 1.
	if geo.PollingUnitID != nil {
		return 1, nil
	}

	// Look up the election to see what area it covers.
	election, err := s.electionsService.GetElectionByID(ctx, electionID)
	if err != nil {
		return 0, err
	}

	// If a ward is picked, return how many polling units are in that ward.
	// If filtered to one ward, there is only 1 ward, 1 LGA, and 1 state.
	if wardID := firstNonNilInt32(geo.WardID, utils.PtrFromPgInt4(election.WardID)); wardID != nil {
		row, err := s.wardsService.GetWardByID(ctx, *wardID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	// If one LGA is picked, return how many polling units are in it.
	// If filtered to one LGA, return how many wards are in it.
	if lgaID := firstNonNilInt32(geo.LgaID, utils.PtrFromPgInt4(election.LgaID)); lgaID != nil {
		row, err := s.bodiesService.GetLGAByID(ctx, *lgaID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	// If a federal constituency is picked, return how many polling units are in it.
	if fedConstID := firstNonNilInt32(geo.FederalConstituencyID, utils.PtrFromPgInt4(election.FederalConstituencyID)); fedConstID != nil {
		row, err := s.federalConstituenciesService.GetFederalConstituencyByID(ctx, *fedConstID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	// If a senatorial district is picked, return how many polling units are in it.
	if senDistID := firstNonNilInt32(geo.SenatorialDistrictID, utils.PtrFromPgInt4(election.SenatorialDistrictID)); senDistID != nil {
		row, err := s.senatorialDistrictsService.GetSenatorialDistrictByID(ctx, *senDistID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	// Fallback for an arbitrary list of LGAs (checked after constituency/district so those hit their single Redis key).
	if len(geo.LgaIDs) > 0 {
		return s.queries.SumLGAPollingUnitsCountByIDs(ctx, geo.LgaIDs)
	}

	// If a state is picked, return how many polling units are in that state.
	// Pick the state from the filter first, otherwise from the election.
	var stateID *int16
	if geo.StateID != nil {
		stateID = geo.StateID
	} else if election.StateID.Valid {
		v := election.StateID.Int16
		stateID = &v
	}

	// Fetch and return the polling unit count for that state.
	if stateID != nil {
		row, err := s.bodiesService.CheckStateByID(ctx, *stateID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	// If no smaller place is picked, get the numbers for the whole country.
	nm, err := s.bodiesService.GetNationalMetrics(ctx)
	if err != nil {
		return 0, err
	}

	// Return the total polling units in the country.
	return int64(nm.PollingUnitsCount), nil
}

// Pick the first number that is not empty
func firstNonNilInt32(a, b *int32) *int32 {
	if a != nil {
		return a
	}

	return b
}

// GetInecUploadSummary counts scraped INEC results and flagged INEC results for the selected filters.
// Reads from shared pre-aggregated election_result_rollups (party_id = 0) when available, falling back to the live query.
func (s *Service) GetInecUploadSummary(ctx context.Context, params InecUploadSummaryParams) (queries.GetInecUploadSummaryCountsRow, error) {
	// Check if the selected area has a saved summary
	if scopeType, scopeID, ok := resolveRollupScope(params.Geo); ok {
		// Look up the shared INEC summary counts for this area
		rollup, err := s.queries.GetElectionResultRollup(ctx, queries.GetElectionResultRollupParams{
			ElectionID: params.ElectionID,
			Source:     election_rollups.SourceINEC,
			PartyID:    0,
			ScopeType:  scopeType,
			ScopeID:    scopeID,
		})

		// Return the saved counts if we found them
		if err == nil {
			return queries.GetInecUploadSummaryCountsRow{
				InecUploadedCount: int64(rollup.UploadedCount),
				InecFlaggedCount:  int64(rollup.FlaggedCount),
			}, nil
		}

		// Stop and return the error unless it just means no summary was saved yet
		if !errors.Is(err, pgx.ErrNoRows) {
			return queries.GetInecUploadSummaryCountsRow{}, err
		}
	}

	// No saved summary found, so count directly from the database
	return s.queries.GetInecUploadSummaryCounts(ctx, queries.GetInecUploadSummaryCountsParams{
		ElectionID:    params.ElectionID,
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
	})
}

// ListFinalResults returns paginated consensus final polling unit results for the given party, election, and geo filters.
func (s *Service) ListFinalResults(ctx context.Context, params ListFinalResultsParams) (*FinalResultsPage, error) {
	// Keep page size between 1 and 100
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	// Fetch 1 extra row so we can tell if there is a next page
	rows, err := s.queries.ListControlCenterFinalResults(ctx, queries.ListControlCenterFinalResultsParams{
		ElectionID:    params.ElectionID,
		PartyID:       utils.PgInt2FromInt16(params.PartyID),
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
		MatchesInec:   utils.PgBoolFromPtr(params.MatchesINEC),
		ResultStatus:  utils.PgTextFromPtr(params.ResultStatus),
		PuOutcome:     utils.PgTextFromPtr(params.PUOutcome),
		DisputeCode:   utils.PgTextFromPtr(params.DisputeCode),
		Cursor:        utils.PgInt8FromPtr(params.Cursor),
		LimitVal:      limit + 1,
	})
	if err != nil {
		return nil, err
	}

	// If we got that extra row, there are more pages — drop the extra one
	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	// Remember the last ID on this page so the next page starts after it
	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	// Wrap candidate_results as json.RawMessage so encoding/json emits a JSON array instead of base64.
	items := make([]FinalResultItem, 0, len(rows))
	for _, r := range rows {
		candJSON := json.RawMessage(r.CandidateResults)
		if len(candJSON) == 0 {
			candJSON = json.RawMessage("[]")
		}
		items = append(items, FinalResultItem{
			ListControlCenterFinalResultsRow: r,
			CandidateResults:                 candJSON,
		})
	}

	// Only count total matching results and load INEC election ID on the first page (cursor == nil).
	var total *int64
	inecElectionIDForThatYear := ""
	if params.Cursor == nil {
		if election, elErr := s.electionsService.GetElectionByID(ctx, params.ElectionID); elErr == nil && election.InecElectionIDForThatYear.Valid {
			inecElectionIDForThatYear = election.InecElectionIDForThatYear.String
		}

		if params.DisputeCode != nil && *params.DisputeCode != "" {
			cnt, err := s.queries.CountControlCenterFinalResultsByDisputeCode(ctx, queries.CountControlCenterFinalResultsByDisputeCodeParams{
				ElectionID:    params.ElectionID,
				PartyID:       utils.PgInt2FromInt16(params.PartyID),
				DisputeCode:   *params.DisputeCode,
				StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
				LgaIds:        params.Geo.LgaIDs,
				WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
				PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
				MatchesInec:   utils.PgBoolFromPtr(params.MatchesINEC),
				ResultStatus:  utils.PgTextFromPtr(params.ResultStatus),
				PuOutcome:     utils.PgTextFromPtr(params.PUOutcome),
			})
			if err != nil {
				return nil, err
			}
			total = &cnt
		} else {
			counts, err := s.GetPartyResultUploadSummary(ctx, PartyResultUploadSummaryParams{
				ElectionID: params.ElectionID,
				PartyID:    params.PartyID,
				Geo:        params.Geo,
			})
			if err != nil {
				return nil, err
			}

			// Pick the matching summary total for whichever filtered tab is being queried
			if params.PUOutcome != nil && *params.PUOutcome == "disrupted" {
				total = &counts.DisruptedCount
			} else if params.ResultStatus != nil && *params.ResultStatus == "disputed" {
				total = &counts.AgentsFlaggedCount
			} else if params.MatchesINEC != nil && !*params.MatchesINEC {
				total = &counts.InecMismatchCount
			} else {
				total = &counts.UploadedCount
			}
		}
	}

	return &FinalResultsPage{
		Total:                     total,
		InecElectionIDForThatYear: inecElectionIDForThatYear,
		Results:                   items,
		NextCursor:                nextCursor,
		HasMore:                   hasMore,
	}, nil
}

// ListInecUploadedResults returns paginated INEC uploaded result sheets and their party scores for the given filters.
func (s *Service) ListInecUploadedResults(ctx context.Context, params ListInecUploadedResultsParams) (*InecUploadedResultsPage, error) {
	// Keep page size between 1 and 100
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	// Fetch one extra row to see if there is a next page
	rows, err := s.queries.ListINECPollingUnitResults(ctx, queries.ListINECPollingUnitResultsParams{
		ElectionID:    params.ElectionID,
		PartyID:       params.PartyID,
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
		Statuses:      params.Statuses,
		DisputeCode:   utils.PgTextFromPtr(params.DisputeCode),
		Cursor:        utils.PgInt8FromPtr(params.Cursor),
		LimitVal:      limit + 1,
	})
	if err != nil {
		return nil, err
	}

	// Check if more rows exist and trim the extra one
	// If we got that extra row, there are more pages — drop the extra one
	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	// Save the last row's ID so the next page can start after it
	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	// Load party scores for all these results and group them by result ID
	scoresByResult := make(map[int64][]queries.InecPollingUnitResultScore)
	if len(rows) > 0 {
		resultIDs := make([]int64, len(rows))
		for i, r := range rows {
			resultIDs[i] = r.ID
		}
		scores, err := s.queries.ListINECPollingUnitResultScoresByResultIDs(ctx, resultIDs)
		if err != nil {
			return nil, err
		}
		for _, sc := range scores {
			scoresByResult[sc.InecResultID] = append(scoresByResult[sc.InecResultID], sc)
		}
	}

	// Put each result together with its party scores
	items := make([]InecUploadedResultItem, 0, len(rows))
	for _, r := range rows {
		sc := scoresByResult[r.ID]
		if sc == nil {
			sc = []queries.InecPollingUnitResultScore{}
		}
		items = append(items, InecUploadedResultItem{
			ListINECPollingUnitResultsRow: r,
			Scores:                        sc,
		})
	}

	// Only count total matching results on the first page (cursor == nil) so scrolling doesn't re-count.
	var total *int64
	if params.Cursor == nil {
		if params.DisputeCode != nil && *params.DisputeCode != "" {
			cnt, err := s.queries.CountINECPollingUnitResultsByDisputeCode(ctx, queries.CountINECPollingUnitResultsByDisputeCodeParams{
				ElectionID:    params.ElectionID,
				DisputeCode:   *params.DisputeCode,
				StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
				LgaIds:        params.Geo.LgaIDs,
				WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
				PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
				Statuses:      params.Statuses,
			})
			if err != nil {
				return nil, err
			}
			total = &cnt
		} else {
			counts, err := s.queries.GetInecUploadSummaryCounts(ctx, queries.GetInecUploadSummaryCountsParams{
				ElectionID:    params.ElectionID,
				StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
				LgaIds:        params.Geo.LgaIDs,
				WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
				PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
			})
			if err != nil {
				return nil, err
			}
			if len(params.Statuses) > 0 {
				total = &counts.InecFlaggedCount
			} else {
				total = &counts.InecUploadedCount
			}
		}
	}

	// Resolve the INEC election ID for the first page so cards can build ward-level IReV fallback links.
	inecElectionIDForThatYear := ""
	if params.Cursor == nil {
		if election, elErr := s.electionsService.GetElectionByID(ctx, params.ElectionID); elErr == nil && election.InecElectionIDForThatYear.Valid {
			inecElectionIDForThatYear = election.InecElectionIDForThatYear.String
		}
	}

	return &InecUploadedResultsPage{
		Total:                     total,
		InecElectionIDForThatYear: inecElectionIDForThatYear,
		Results:                   items,
		NextCursor:                nextCursor,
		HasMore:                   hasMore,
	}, nil
}

// mergeElectionGeoBounds locks the user's location filters to the area this election covers.
// Returns false if the user picked a state/area outside the election.
func mergeElectionGeoBounds(election queries.ElectionDetails, geo ScopedGeoFilters) (ScopedGeoFilters, bool) {
	// If the election is only for one state, lock to that state or stop if they picked another.
	if election.StateID.Valid {
		v := election.StateID.Int16
		if geo.StateID != nil && *geo.StateID != v {
			// Wrong state for this election, so return empty.
			return ScopedGeoFilters{}, false
		}

		geo.StateID = &v
	}

	// Read the smaller place IDs from the election.
	senDist := utils.PtrFromPgInt4(election.SenatorialDistrictID)
	fedConst := utils.PtrFromPgInt4(election.FederalConstituencyID)
	stateConst := utils.PtrFromPgInt4(election.StateConstituencyID)
	lga := utils.PtrFromPgInt4(election.LgaID)
	ward := utils.PtrFromPgInt4(election.WardID)

	// Pair each user place filter with the election's matching place.
	bounds := []struct {
		geoVal      *int32
		electionVal *int32
	}{
		{geo.SenatorialDistrictID, senDist},
		{geo.FederalConstituencyID, fedConst},
		{geo.StateConstituencyID, stateConst},
		{geo.LgaID, lga},
		{geo.WardID, ward},
	}

	// Stop if the user picked a different place than the election.
	for _, b := range bounds {
		if b.electionVal != nil && b.geoVal != nil && *b.geoVal != *b.electionVal {
			// wrong geo selection, so return empty
			return ScopedGeoFilters{}, false
		}
	}

	// Use the election's place if it has one, otherwise keep what the user picked.
	geo.SenatorialDistrictID = firstNonNilInt32(senDist, geo.SenatorialDistrictID)
	geo.FederalConstituencyID = firstNonNilInt32(fedConst, geo.FederalConstituencyID)
	geo.StateConstituencyID = firstNonNilInt32(stateConst, geo.StateConstituencyID)
	geo.LgaID = firstNonNilInt32(lga, geo.LgaID)
	geo.WardID = firstNonNilInt32(ward, geo.WardID)

	return geo, true
}

// ListInecNotUploadedPollingUnits returns paginated polling units where INEC has not uploaded results yet.
func (s *Service) ListInecNotUploadedPollingUnits(ctx context.Context, params ListInecNotUploadedPollingUnitsParams) (*InecNotUploadedPollingUnitsPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 30
	} else if limit > 100 {
		limit = 100
	}

	// Look up the election to see what area it covers.
	election, err := s.electionsService.GetElectionByID(ctx, params.ElectionID)
	if err != nil {
		return nil, err
	}

	// Make sure the user's picked area is inside the election's area.
	mergedGeo, ok := mergeElectionGeoBounds(election, params.Geo)
	if !ok {
		zero := int64(0)
		return &InecNotUploadedPollingUnitsPage{
			Total:   &zero,
			Results: []queries.ListPollingUnitsWithoutINECResultsRow{},
		}, nil
	}

	// Change state ID to a bigger number type because the polling units table uses int32.
	var stateID32 *int32
	if mergedGeo.StateID != nil {
		v := int32(*mergedGeo.StateID)
		stateID32 = &v
	}

	// Fetch 1 extra row so we can tell if there is a next page
	rows, err := s.queries.ListPollingUnitsWithoutINECResults(ctx, queries.ListPollingUnitsWithoutINECResultsParams{
		StateID:               utils.PgInt4FromPtr(stateID32),
		SenatorialDistrictID:  utils.PgInt4FromPtr(mergedGeo.SenatorialDistrictID),
		FederalConstituencyID: utils.PgInt4FromPtr(mergedGeo.FederalConstituencyID),
		StateConstituencyID:   utils.PgInt4FromPtr(mergedGeo.StateConstituencyID),
		LgaIds:                mergedGeo.LgaIDs,
		LgaID:                 utils.PgInt4FromPtr(mergedGeo.LgaID),
		WardID:                utils.PgInt4FromPtr(mergedGeo.WardID),
		PollingUnitID:         utils.PgInt4FromPtr(mergedGeo.PollingUnitID),
		Cursor:                utils.PgInt4FromPtr(params.Cursor),
		ElectionID:            params.ElectionID,
		PartyID:               utils.PgInt2FromInt16(params.PartyID),
		LimitVal:              limit + 1,
	})
	if err != nil {
		return nil, err
	}

	// If we got that extra row, there are more pages — drop the extra one
	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	// Remember the last ID on this page so the next page starts after it
	var nextCursor *int32
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	// Send an empty list instead of null if nothing matched
	if rows == nil {
		rows = []queries.ListPollingUnitsWithoutINECResultsRow{}
	}

	// Get the INEC election ID for that year if we have it
	inecElectionIDForThatYear := ""
	if election.InecElectionIDForThatYear.Valid {
		inecElectionIDForThatYear = election.InecElectionIDForThatYear.String
	}

	// Only count total matching polling units on the first page (cursor == nil) so scrolling doesn't re-count.
	var total *int64
	if params.Cursor == nil {
		count, err := s.queries.CountPollingUnitsWithoutINECResults(ctx, queries.CountPollingUnitsWithoutINECResultsParams{
			StateID:               utils.PgInt4FromPtr(stateID32),
			SenatorialDistrictID:  utils.PgInt4FromPtr(mergedGeo.SenatorialDistrictID),
			FederalConstituencyID: utils.PgInt4FromPtr(mergedGeo.FederalConstituencyID),
			StateConstituencyID:   utils.PgInt4FromPtr(mergedGeo.StateConstituencyID),
			LgaIds:                mergedGeo.LgaIDs,
			LgaID:                 utils.PgInt4FromPtr(mergedGeo.LgaID),
			WardID:                utils.PgInt4FromPtr(mergedGeo.WardID),
			PollingUnitID:         utils.PgInt4FromPtr(mergedGeo.PollingUnitID),
			ElectionID:            params.ElectionID,
		})
		if err != nil {
			return nil, err
		}
		total = &count
	}

	return &InecNotUploadedPollingUnitsPage{
		Total:                     total,
		InecElectionIDForThatYear: inecElectionIDForThatYear,
		Results:                   rows,
		NextCursor:                nextCursor,
		HasMore:                   hasMore,
	}, nil
}

// ListAgentsNotUploaded returns paginated polling units with assigned party agents that have not uploaded results yet.
func (s *Service) ListAgentsNotUploaded(ctx context.Context, params ListAgentsNotUploadedParams) (*AgentsNotUploadedPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 30
	} else if limit > 100 {
		limit = 100
	}

	// Look up the election to see what area it covers.
	election, err := s.electionsService.GetElectionByID(ctx, params.ElectionID)
	if err != nil {
		return nil, err
	}

	// Make sure the user's picked area is inside the election's area.
	mergedGeo, ok := mergeElectionGeoBounds(election, params.Geo)
	if !ok {
		zero := int64(0)
		return &AgentsNotUploadedPage{
			Total:   &zero,
			Results: []queries.ListPollingUnitsAgentsNotUploadedRow{},
		}, nil
	}

	// Fetch 1 extra row so we can tell if there is a next page.
	rows, err := s.queries.ListPollingUnitsAgentsNotUploaded(ctx, queries.ListPollingUnitsAgentsNotUploadedParams{
		ElectionGroupID:       election.ElectionGroupID,
		PartyID:               params.PartyID,
		StateID:               utils.PgInt2FromPtrNullable(mergedGeo.StateID),
		SenatorialDistrictID:  utils.PgInt4FromPtr(mergedGeo.SenatorialDistrictID),
		FederalConstituencyID: utils.PgInt4FromPtr(mergedGeo.FederalConstituencyID),
		StateConstituencyID:   utils.PgInt4FromPtr(mergedGeo.StateConstituencyID),
		LgaIds:                mergedGeo.LgaIDs,
		LgaID:                 utils.PgInt4FromPtr(mergedGeo.LgaID),
		WardID:                utils.PgInt4FromPtr(mergedGeo.WardID),
		PollingUnitID:         utils.PgInt4FromPtr(mergedGeo.PollingUnitID),
		Cursor:                utils.PgInt8FromPtr(params.Cursor),
		ElectionID:            params.ElectionID,
		LimitVal:              limit + 1,
	})
	if err != nil {
		return nil, err
	}

	// If we got that extra row, there are more pages — drop the extra one.
	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	// Remember the last ID on this page so the next page starts after it.
	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	// Send an empty list instead of null if nothing matched.
	if rows == nil {
		rows = []queries.ListPollingUnitsAgentsNotUploadedRow{}
	}

	// Only count total matching polling units on the first page (cursor == nil) so scrolling doesn't re-count.
	var total *int64
	if params.Cursor == nil {
		count, err := s.queries.CountPollingUnitsAgentsNotUploaded(ctx, queries.CountPollingUnitsAgentsNotUploadedParams{
			ElectionGroupID:       election.ElectionGroupID,
			PartyID:               params.PartyID,
			StateID:               utils.PgInt2FromPtrNullable(mergedGeo.StateID),
			SenatorialDistrictID:  utils.PgInt4FromPtr(mergedGeo.SenatorialDistrictID),
			FederalConstituencyID: utils.PgInt4FromPtr(mergedGeo.FederalConstituencyID),
			StateConstituencyID:   utils.PgInt4FromPtr(mergedGeo.StateConstituencyID),
			LgaIds:                mergedGeo.LgaIDs,
			LgaID:                 utils.PgInt4FromPtr(mergedGeo.LgaID),
			WardID:                utils.PgInt4FromPtr(mergedGeo.WardID),
			PollingUnitID:         utils.PgInt4FromPtr(mergedGeo.PollingUnitID),
			ElectionID:            params.ElectionID,
		})
		if err != nil {
			return nil, err
		}
		total = &count
	}

	return &AgentsNotUploadedPage{
		Total:      total,
		Results:    rows,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetPollingUnitDetails returns assigned agents (and their submissions) plus requested INEC/party final results for one polling unit.
func (s *Service) GetPollingUnitDetails(ctx context.Context, params GetPollingUnitDetailsParams) (*PUDetailsResponse, error) {
	// Get all party agents at this polling unit and what they uploaded
	agents, err := s.queries.ListControlCenterPUAgentsWithSubmissions(ctx, queries.ListControlCenterPUAgentsWithSubmissionsParams{
		ElectionID:      params.ElectionID,
		ElectionGroupID: params.ElectionGroupID,
		PartyID:         params.PartyID,
		PollingUnitID:   params.PollingUnitID,
	})
	if err != nil {
		return nil, err
	}
	if agents == nil {
		agents = []queries.ListControlCenterPUAgentsWithSubmissionsRow{}
	}

	// Only fetch INEC result when requested (e.g. opened from agent/final results view)
	var inecResult *PUDetailsINECResult
	if params.IncludeINEC {
		inecRow, err := s.queries.GetINECPollingUnitResultByElectionAndPU(ctx, queries.GetINECPollingUnitResultByElectionAndPUParams{
			ElectionID:    params.ElectionID,
			PollingUnitID: params.PollingUnitID,
		})

		if err == nil {
			// If INEC has a result, grab all its party vote counts too
			scores, scoreErr := s.queries.GetINECPollingUnitResultScoresByResultID(ctx, inecRow.ID)
			if scoreErr != nil || scores == nil {
				scores = []queries.InecPollingUnitResultScore{}
			}

			// Pack the INEC sheet info and party scores together
			inecResult = &PUDetailsINECResult{
				ID:                           inecRow.ID,
				ResultSheetImageURL:          inecRow.ResultSheetImageUrl.String,
				Status:                       inecRow.Status,
				RegisteredVoters:             inecRow.RegisteredVoters,
				AccreditedVoters:             inecRow.AccreditedVoters,
				BallotPapersIssued:           inecRow.BallotPapersIssued,
				UnusedBallotPapers:           inecRow.UnusedBallotPapers,
				SpoiledBallotPapers:          inecRow.SpoiledBallotPapers,
				RejectedVotes:                inecRow.RejectedVotes,
				ValidVotes:                   inecRow.ValidVotes,
				UsedBallotPapers:             inecRow.UsedBallotPapers,
				VotesCast:                    inecRow.VotesCast,
				SerialNumber:                 inecRow.SerialNumber.String,
				SheetDate:                    inecRow.SheetDate,
				PresidingOfficerName:         inecRow.PresidingOfficerName.String,
				HasPresidingOfficerSignature: inecRow.HasPresidingOfficerSignature,
				DocumentCapturedAt:           inecRow.DocumentCapturedAt,
				DocumentDeviceModel:          inecRow.DocumentDeviceModel,
				DocumentMetadata:             json.RawMessage(inecRow.DocumentMetadata),
				Scores:                       scores,
			}
		}
	}

	// Only fetch party final result when requested (e.g. opened from INEC uploaded view)
	var finalResult *PUDetailsFinalResult
	if params.IncludeFinal {
		finalRow, err := s.queries.GetControlCenterPUFinalResult(ctx, queries.GetControlCenterPUFinalResultParams{
			ElectionID:    params.ElectionID,
			PartyID:       utils.PgInt2FromInt16(params.PartyID),
			PollingUnitID: params.PollingUnitID,
		})

		if err == nil {
			candJSON := json.RawMessage(finalRow.CandidateResults)
			if len(candJSON) == 0 {
				candJSON = json.RawMessage("[]")
			}

			finalResult = &PUDetailsFinalResult{
				GetControlCenterPUFinalResultRow: finalRow,
				CandidateResults:                 candJSON,
			}
		}
	}

	return &PUDetailsResponse{
		Agents:      agents,
		InecResult:  inecResult,
		FinalResult: finalResult,
	}, nil
}

// GetPUAgentsAndWardSupervisors returns assigned polling unit agents and ward supervisors for one polling unit using cached team rosters.
func (s *Service) GetPUAgentsAndWardSupervisors(ctx context.Context, electionGroupID int32, partyID int16, pollingUnitID int32) (*PUAgentsAndSupervisorsResponse, error) {
	// Fetch PU agents from Redis-cached team roster
	agents, err := s.teamService.GetPollingAgents(ctx, partyID, electionGroupID, 0, 0, 0, pollingUnitID)
	if err != nil {
		return nil, err
	}
	if agents == nil {
		agents = []teamservice.TeamMemberItem{}
	}

	// Resolve the polling unit's ward ID from Redis cache so we can look up its ward supervisors
	pu, err := s.pollingUnitsService.GetPollingUnitByID(ctx, pollingUnitID)
	if err != nil {
		return nil, err
	}

	// Fetch ward supervisors for that ward from Redis-cached team roster
	wardSupervisors, err := s.teamService.GetWardSupervisors(ctx, partyID, electionGroupID, 0, 0, pu.WardID)
	if err != nil {
		return nil, err
	}
	if wardSupervisors == nil {
		wardSupervisors = []teamservice.TeamMemberItem{}
	}

	return &PUAgentsAndSupervisorsResponse{
		Agents:          agents,
		WardSupervisors: wardSupervisors,
	}, nil
}

// ListPollingUnitUpdatesFeed returns paginated live field updates and attached media for the control-center timeline feed.
func (s *Service) ListPollingUnitUpdatesFeed(ctx context.Context, params ListPollingUnitUpdatesFeedParams) (*PollingUnitUpdatesFeedPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	rows, err := s.queries.ListControlCenterPollingUnitUpdates(ctx, queries.ListControlCenterPollingUnitUpdatesParams{
		ElectionGroupID:             params.ElectionGroupID,
		PartyID:                     utils.PgInt2FromInt16(params.PartyID),
		StateID:                     utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:                      params.Geo.LgaIDs,
		WardID:                      utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID:               utils.PgInt4FromPtr(params.Geo.PollingUnitID),
		SenatorialDistrictID:        utils.PgInt4FromPtr(params.Geo.SenatorialDistrictID),
		FederalConstituencyID:       utils.PgInt4FromPtr(params.Geo.FederalConstituencyID),
		StateAssemblyConstituencyID: utils.PgInt4FromPtr(params.Geo.StateConstituencyID),
		RoleType:                    utils.PgTextFromPtr(params.RoleType),
		UserID:                      utils.PgInt8FromPtr(params.UserID),
		HasIssues:                   utils.PgBoolFromPtr(params.HasIssues),
		HasMedia:                    utils.PgBoolFromPtr(params.HasMedia),
		Cursor:                      utils.PgInt8FromPtr(params.Cursor),
		LimitVal:                    limit + 1,
	})
	if err != nil {
		return nil, err
	}

	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	mediaByUpdateID := make(map[int64][]queries.PollingUnitUpdateMedium)
	if len(rows) > 0 {
		updateIDs := make([]int64, len(rows))
		for i, r := range rows {
			updateIDs[i] = r.ID
		}
		mediaRows, err := s.queries.ListMediaByUpdateIDs(ctx, updateIDs)
		if err != nil {
			return nil, err
		}
		for _, m := range mediaRows {
			mediaByUpdateID[m.UpdateID] = append(mediaByUpdateID[m.UpdateID], m)
		}
	}

	items := make([]PollingUnitUpdateFeedItem, 0, len(rows))
	for _, r := range rows {
		m := mediaByUpdateID[r.ID]
		if m == nil {
			m = []queries.PollingUnitUpdateMedium{}
		}
		items = append(items, PollingUnitUpdateFeedItem{
			ListControlCenterPollingUnitUpdatesRow: r,
			Media:                                  m,
		})
	}

	return &PollingUnitUpdatesFeedPage{
		Updates:    items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// ListIncidents returns paginated polling unit incidents plus summary and top issue counts on the first page.
func (s *Service) ListIncidents(ctx context.Context, params ListIncidentsParams) (*IncidentsPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	partyID := utils.PgInt2FromInt16(params.PartyID)
	stateID := utils.PgInt2FromPtrNullable(params.Geo.StateID)
	wardID := utils.PgInt4FromPtr(params.Geo.WardID)
	puID := utils.PgInt4FromPtr(params.Geo.PollingUnitID)
	senID := utils.PgInt4FromPtr(params.Geo.SenatorialDistrictID)
	fedID := utils.PgInt4FromPtr(params.Geo.FederalConstituencyID)
	stateConstID := utils.PgInt4FromPtr(params.Geo.StateConstituencyID)

	rows, err := s.queries.ListControlCenterIncidents(ctx, queries.ListControlCenterIncidentsParams{
		ElectionGroupID:             params.ElectionGroupID,
		PartyID:                     partyID,
		StateID:                     stateID,
		LgaIds:                      params.Geo.LgaIDs,
		WardID:                      wardID,
		PollingUnitID:               puID,
		SenatorialDistrictID:        senID,
		FederalConstituencyID:       fedID,
		StateAssemblyConstituencyID: stateConstID,
		IsActive:                    utils.PgBoolFromPtr(params.IsActive),
		Severity:                    utils.PgTextFromPtr(params.Severity),
		IssueOptionIds:              params.IssueOptionIDs,
		Cursor:                      utils.PgInt8FromPtr(params.Cursor),
		LimitVal:                    limit + 1,
	})
	if err != nil {
		return nil, err
	}

	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}
	if rows == nil {
		rows = []queries.ListControlCenterIncidentsRow{}
	}

	var summary *IncidentsSummary
	var topIssues []queries.GetControlCenterTopIssuesRow
	if params.Cursor == nil {
		sumRow, err := s.queries.GetControlCenterIncidentsSummary(ctx, queries.GetControlCenterIncidentsSummaryParams{
			ElectionGroupID:             params.ElectionGroupID,
			PartyID:                     partyID,
			StateID:                     stateID,
			LgaIds:                      params.Geo.LgaIDs,
			WardID:                      wardID,
			PollingUnitID:               puID,
			SenatorialDistrictID:        senID,
			FederalConstituencyID:       fedID,
			StateAssemblyConstituencyID: stateConstID,
		})
		if err != nil {
			return nil, err
		}
		summary = &IncidentsSummary{
			TotalCount:    sumRow.TotalCount,
			ActiveCount:   sumRow.ActiveCount,
			ResolvedCount: sumRow.ResolvedCount,
		}

		topIssues, err = s.queries.GetControlCenterTopIssues(ctx, queries.GetControlCenterTopIssuesParams{
			ElectionGroupID:             params.ElectionGroupID,
			PartyID:                     partyID,
			StateID:                     stateID,
			LgaIds:                      params.Geo.LgaIDs,
			WardID:                      wardID,
			PollingUnitID:               puID,
			SenatorialDistrictID:        senID,
			FederalConstituencyID:       fedID,
			StateAssemblyConstituencyID: stateConstID,
		})
		if err != nil {
			return nil, err
		}
	}

	return &IncidentsPage{
		Summary:    summary,
		TopIssues:  topIssues,
		Incidents:  rows,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetResultsUploadedPartyTotals aggregates party vote totals from either agent final results or INEC results for the active geo filters.
func (s *Service) GetResultsUploadedPartyTotals(ctx context.Context, params PartyVoteTotalsParams) (*PartyVoteTotalsResult, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 5
	} else if limit > 20 {
		limit = 20
	}

	// Prepare the list to hold the top party vote totals
	items := make([]PartyVoteTotalItem, 0, limit)

	// Fast path: read pre-aggregated leaderboard directly from election_party_vote_rollups
	usedRollup := false
	if scopeType, scopeID, ok := resolveRollupScope(params.Geo); ok {
		// Default to agent rollups scoped to the requesting party
		rollupSource := election_rollups.SourceAgent
		rollupPartyID := params.PartyID

		// Switch to shared INEC rollups (party_id = 0) when INEC totals are requested
		if params.Source == ResultSourceINEC {
			rollupSource = election_rollups.SourceINEC
			rollupPartyID = 0
		}

		// Fetch pre-sorted top parties by vote count for this scope from the leaderboard index
		rows, err := s.queries.ListElectionPartyVoteRollups(ctx, queries.ListElectionPartyVoteRollupsParams{
			ElectionID: params.ElectionID,
			Source:     rollupSource,
			PartyID:    rollupPartyID,
			ScopeType:  scopeType,
			ScopeID:    scopeID,
			LimitVal:   limit,
		})
		if err != nil {
			return nil, err
		}

		// Map rollup rows into the response slice when rollups exist for this scope
		if len(rows) > 0 {
			for _, r := range rows {
				items = append(items, PartyVoteTotalItem{
					PartyShortName: r.PartyShortName,
					TotalVotes:     r.VoteCount,
				})
			}

			// Skip the live aggregation fallback queries below
			usedRollup = true
		}
	}

	// Fallback to live aggregation when filtered to a single PU or before rollups are built
	if !usedRollup && params.Source == ResultSourceINEC {
		rows, err := s.queries.GetINECPartyVoteTotals(ctx, queries.GetINECPartyVoteTotalsParams{
			ElectionID:            params.ElectionID,
			StateID:               utils.PgInt2FromPtrNullable(params.Geo.StateID),
			SenatorialDistrictID:  utils.PgInt4FromPtr(params.Geo.SenatorialDistrictID),
			FederalConstituencyID: utils.PgInt4FromPtr(params.Geo.FederalConstituencyID),
			StateConstituencyID:   utils.PgInt4FromPtr(params.Geo.StateConstituencyID),
			LgaIds:                params.Geo.LgaIDs,
			WardID:                utils.PgInt4FromPtr(params.Geo.WardID),
			PollingUnitID:         utils.PgInt4FromPtr(params.Geo.PollingUnitID),
			LimitVal:              limit,
		})
		if err != nil {
			return nil, err
		}

		// Copy each INEC party row into the response list
		for _, r := range rows {
			items = append(items, PartyVoteTotalItem{
				PartyShortName: r.PartyShortName,
				TotalVotes:     r.TotalVotes,
			})
		}
	} else if !usedRollup {
		// Otherwise get totals from our agents' uploaded final results
		rows, err := s.queries.GetAgentPartyVoteTotals(ctx, queries.GetAgentPartyVoteTotalsParams{
			ElectionID:            params.ElectionID,
			PartyID:               utils.PgInt2FromInt16(params.PartyID),
			StateID:               utils.PgInt2FromPtrNullable(params.Geo.StateID),
			SenatorialDistrictID:  utils.PgInt4FromPtr(params.Geo.SenatorialDistrictID),
			FederalConstituencyID: utils.PgInt4FromPtr(params.Geo.FederalConstituencyID),
			StateConstituencyID:   utils.PgInt4FromPtr(params.Geo.StateConstituencyID),
			LgaIds:                params.Geo.LgaIDs,
			WardID:                utils.PgInt4FromPtr(params.Geo.WardID),
			PollingUnitID:         utils.PgInt4FromPtr(params.Geo.PollingUnitID),
			LimitVal:              limit,
		})
		if err != nil {
			return nil, err
		}

		// Copy each agent party row into the response list
		for _, r := range rows {
			items = append(items, PartyVoteTotalItem{
				PartyShortName: r.PartyShortName,
				TotalVotes:     r.TotalVotes,
			})
		}
	}

	// Attach candidate names from the Redis-cached election candidates roster
	s.attachCandidateNames(ctx, params.ElectionID, items)

	// Return the source and sorted party vote totals
	return &PartyVoteTotalsResult{
		Source: params.Source,
		Totals: items,
	}, nil
}

// attachCandidateNames populates CandidateName on each party total using the Redis-cached candidate roster.
func (s *Service) attachCandidateNames(ctx context.Context, electionID int32, items []PartyVoteTotalItem) {
	// Nothing to attach if no party totals were returned
	if len(items) == 0 {
		return
	}

	// Load candidate roster from Redis cache (falls back to DB on miss)
	candidates, err := s.electionsService.GetElectionCandidates(ctx, electionID)
	if err != nil || len(candidates) == 0 {
		return
	}

	// Lookup map from party short name -> candidate full name
	candidateByParty := make(map[string]string, len(candidates))

	// Populate the map from party short name to candidate full name
	for _, c := range candidates {
		candidateByParty[c.PartyShortName] = c.FullName
	}

	// Fill in CandidateName on each returned party total item
	for idx := range items {
		items[idx].CandidateName = candidateByParty[items[idx].PartyShortName]
	}
}

// GetResultFiguresOverview reads pre-aggregated per-party votes and won-unit counts directly
// from election_party_vote_rollups (<5ms), hydrated with candidate names, avatars, and party
// branding from the Redis-cached candidate roster.
func (s *Service) GetResultFiguresOverview(ctx context.Context, params ResultFiguresOverviewParams) (*ResultFiguresOverviewResult, error) {
	// Default to agent rollups scoped to the requesting party; switch to shared INEC rollups (party_id = 0) for INEC
	sourceLabel := ResultSourceAgent
	rollupSource := election_rollups.SourceAgent
	rollupPartyID := params.PartyID
	if params.Source == ResultSourceINEC {
		sourceLabel = ResultSourceINEC
		rollupSource = election_rollups.SourceINEC
		rollupPartyID = 0
	}

	// Resolve the active geographic scope (defaults to nationwide when no geo filter is set)
	scopeType, scopeID, ok := resolveRollupScope(params.Geo)
	if !ok {
		return &ResultFiguresOverviewResult{
			Source:           sourceLabel,
			ScopeType:        "unsupported",
			CandidateResults: []ResultFiguresCandidateItem{},
		}, nil
	}

	// Fetch all contesting parties ranked by vote_count DESC so vote_share uses the exact total across all parties
	voteRows, err := s.queries.ListElectionPartyVoteRollups(ctx, queries.ListElectionPartyVoteRollupsParams{
		ElectionID: params.ElectionID,
		Source:     rollupSource,
		PartyID:    rollupPartyID,
		ScopeType:  scopeType,
		ScopeID:    scopeID,
		LimitVal:   50,
	})
	if err != nil {
		return nil, err
	}

	// Compute exact total votes across all contesting parties before capping the response to the top 10
	var totalVotes int64
	for _, r := range voteRows {
		totalVotes += r.VoteCount
	}

	// Keep only the top 10 parties for the overview leaderboard
	const overviewLimit = 10
	if len(voteRows) > overviewLimit {
		voteRows = voteRows[:overviewLimit]
	}

	// Map rollup rows into the overview candidate list
	items := make([]ResultFiguresCandidateItem, 0, len(voteRows))
	for _, r := range voteRows {
		var share float64
		if totalVotes > 0 {
			share = math.Round((float64(r.VoteCount)/float64(totalVotes))*10000) / 100
		}

		items = append(items, ResultFiguresCandidateItem{
			PartyShortName:                    r.PartyShortName,
			VoteCount:                         r.VoteCount,
			VoteShare:                         share,
			IsLeading:                         r.IsLeading,
			PollingUnitsWinningCount:          r.PollingUnitsWon,
			WardsWinningCount:                 r.WardsWon,
			StateConstituencyWinningCount:     r.StateConstituenciesWon,
			LGAsWinningCount:                  r.LgasWon,
			FederalConstituenciesWinningCount: r.FederalConstituenciesWon,
			SenatorialDistrictsWinningCount:   r.SenatorialDistrictsWon,
			StatesWinningCount:                r.StatesWon,
		})
	}

	// Hydrate candidate names, avatars, and party colors from the Redis-cached candidate roster
	if len(items) > 0 {
		if candidates, candErr := s.electionsService.GetElectionCandidates(ctx, params.ElectionID); candErr == nil && len(candidates) > 0 {
			type candMeta struct {
				partyID   int16
				partyLogo string
				colorHex  *string
				darkColor *string
				fullName  string
				avatar    *string
			}

			// Save each party's candidate and logo details in a map
			metaByParty := make(map[string]candMeta, len(candidates))
			for _, c := range candidates {
				metaByParty[c.PartyShortName] = candMeta{
					partyID:   c.PartyID,
					partyLogo: c.PartyLogo,
					colorHex:  c.PartyColorHex,
					darkColor: c.PartyDarkColorHex,
					fullName:  c.FullName,
					avatar:    c.Avatar,
				}
			}

			// Copy candidate and party details onto each result item
			for idx := range items {
				if m, ok := metaByParty[items[idx].PartyShortName]; ok {
					items[idx].PartyID = m.partyID
					items[idx].PartyLogo = m.partyLogo
					items[idx].PartyColorHex = m.colorHex
					items[idx].PartyDarkColorHex = m.darkColor
					items[idx].CandidateName = m.fullName
					items[idx].CandidateAvatar = m.avatar
				}
			}
		}
	}

	// Return the source, area scope, and final candidate results
	return &ResultFiguresOverviewResult{
		Source:           sourceLabel,
		ScopeType:        scopeType,
		ScopeID:          scopeID,
		CandidateResults: items,
	}, nil
}

// buildCollationTierSummary formats processed/total counts with clamped pending, flagged count, and 1-decimal percentage.
func buildCollationTierSummary(code string, total, processed, flagged, agentMismatch, inecMismatch int64) CollationTierSummary {
	processed = max(int64(0), processed)
	flagged = max(int64(0), flagged)
	agentMismatch = max(int64(0), agentMismatch)
	inecMismatch = max(int64(0), inecMismatch)
	if total <= 0 {
		return CollationTierSummary{
			Code:          code,
			Processed:     processed,
			Flagged:       flagged,
			AgentMismatch: agentMismatch,
			InecMismatch:  inecMismatch,
		}
	}

	pending := max(int64(0), total-processed)                        // Never go below zero
	pct := math.Round((float64(processed)/float64(total))*1000) / 10 // Round percentage to 1 decimal place
	if pct > 100 {
		pct = 100
	}

	return CollationTierSummary{
		Code:          code,
		Total:         total,
		Processed:     processed,
		Pending:       pending,
		Flagged:       flagged,
		AgentMismatch: agentMismatch,
		InecMismatch:  inecMismatch,
		Pct:           pct,
	}
}

// countCollationGeoTotals returns total wards, LGAs, and states covered by the election and geo filters
// using precomputed, Redis-cached geographic records.
func (s *Service) countCollationGeoTotals(ctx context.Context, electionID int32, geo ScopedGeoFilters) (wards, lgas, states int64, err error) {
	election, err := s.electionsService.GetElectionByID(ctx, electionID)
	if err != nil {
		return 0, 0, 0, err
	}

	// If filtered to one ward, there is only 1 ward, 1 LGA, and 1 state.
	if wardID := firstNonNilInt32(geo.WardID, utils.PtrFromPgInt4(election.WardID)); wardID != nil {
		return 1, 1, 1, nil
	}

	// If filtered to one LGA, return how many wards are in it.
	if lgaID := firstNonNilInt32(geo.LgaID, utils.PtrFromPgInt4(election.LgaID)); lgaID != nil {
		row, err := s.bodiesService.GetLGAByID(ctx, *lgaID)
		if err != nil {
			return 0, 0, 0, err
		}

		return int64(row.WardsCount), 1, 1, nil
	}

	// Pick the state from the filter first, otherwise from the election.
	var stateID *int16
	if geo.StateID != nil {
		stateID = geo.StateID
	} else if election.StateID.Valid {
		v := election.StateID.Int16
		stateID = &v
	}

	// If filtered to one state, return its ward and LGA counts.
	if stateID != nil {
		row, err := s.bodiesService.CheckStateByID(ctx, *stateID)
		if err != nil {
			return 0, 0, 0, err
		}

		return int64(row.WardsCount), int64(row.LgasCount), 1, nil
	}

	// Otherwise, return the totals for the whole country.
	nm, err := s.bodiesService.GetNationalMetrics(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	return int64(nm.WardsCount), int64(nm.LgasCount), int64(nm.StatesCount), nil
}

// GetCollationResultsSummary returns EC8A–EC8D progress counts for the control-center collation header cards.
func (s *Service) GetCollationResultsSummary(ctx context.Context, params CollationResultsSummaryParams) (*CollationResultsSummaryResult, error) {
	// EC8A uses the existing pre-aggregated PU rollup and cached PU denominator
	totalPUs, err := s.CountPollingUnitsForSummary(ctx, params.ElectionID, params.Geo)
	if err != nil {
		return nil, err
	}

	// Get how many polling unit results were uploaded.
	puSummary, err := s.GetPartyResultUploadSummary(ctx, PartyResultUploadSummaryParams{
		ElectionID: params.ElectionID,
		PartyID:    params.PartyID,
		Geo:        params.Geo,
	})
	if err != nil {
		return nil, err
	}

	// Denominators for EC8B (wards), EC8C (LGAs), and EC8D (states)
	totalWards, totalLGAs, totalStates, err := s.countCollationGeoTotals(ctx, params.ElectionID, params.Geo)
	if err != nil {
		return nil, err
	}

	// Single indexed GROUP BY query on collation_results (max ~9.6k rows per election/party)
	var lgaIDs []int32
	if len(params.Geo.LgaIDs) > 0 {
		lgaIDs = params.Geo.LgaIDs
	}
	rows, err := s.queries.GetCollationResultSummaryCounts(ctx, queries.GetCollationResultSummaryCountsParams{
		ElectionID: params.ElectionID,
		PartyID:    params.PartyID,
		StateID:    utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaID:      utils.PgInt4FromPtr(params.Geo.LgaID),
		WardID:     utils.PgInt4FromPtr(params.Geo.WardID),
		LgaIds:     lgaIDs,
	})
	if err != nil {
		return nil, err
	}

	var ec8bProcessed, ec8cProcessed, ec8dProcessed int64
	var ec8bFlagged, ec8cFlagged, ec8dFlagged int64
	var ec8bAgentMismatch, ec8cAgentMismatch, ec8dAgentMismatch int64
	var ec8bInecMismatch, ec8cInecMismatch, ec8dInecMismatch int64
	for _, row := range rows {
		switch row.FormType {
		case "EC8B":
			ec8bProcessed = row.UploadedCount
			ec8bFlagged = row.FlaggedCount
			ec8bAgentMismatch = row.AgentMismatchCount
			ec8bInecMismatch = row.InecMismatchCount
		case "EC8C":
			ec8cProcessed = row.UploadedCount
			ec8cFlagged = row.FlaggedCount
			ec8cAgentMismatch = row.AgentMismatchCount
			ec8cInecMismatch = row.InecMismatchCount
		case "EC8D":
			ec8dProcessed = row.UploadedCount
			ec8dFlagged = row.FlaggedCount
			ec8dAgentMismatch = row.AgentMismatchCount
			ec8dInecMismatch = row.InecMismatchCount
		}
	}

	return &CollationResultsSummaryResult{
		EC8A: buildCollationTierSummary("EC8A", totalPUs, puSummary.UploadedCount, puSummary.AgentsFlaggedCount, 0, 0),
		EC8B: buildCollationTierSummary("EC8B", totalWards, ec8bProcessed, ec8bFlagged, ec8bAgentMismatch, ec8bInecMismatch),
		EC8C: buildCollationTierSummary("EC8C", totalLGAs, ec8cProcessed, ec8cFlagged, ec8cAgentMismatch, ec8cInecMismatch),
		EC8D: buildCollationTierSummary("EC8D", totalStates, ec8dProcessed, ec8dFlagged, ec8dAgentMismatch, ec8dInecMismatch),
	}, nil
}

// GetCollationStateBreakdown returns per-state EC8A–EC8D upload progress for the collation overview table.
func (s *Service) GetCollationStateBreakdown(ctx context.Context, params CollationStateBreakdownParams) ([]CollationStateBreakdownItem, error) {
	// Default to the election's state when no state filter is set (keeps single-state elections clean)
	stateID := params.Geo.StateID
	if stateID == nil {
		election, err := s.electionsService.GetElectionByID(ctx, params.ElectionID)
		if err != nil {
			return nil, err
		}
		if election.StateID.Valid {
			v := election.StateID.Int16
			stateID = &v
		}
	}

	// Get the upload counts for each state from the database.
	rows, err := s.queries.GetCollationStateBreakdown(ctx, queries.GetCollationStateBreakdownParams{
		ElectionID: params.ElectionID,
		PartyID:    params.PartyID,
		CountryID:  constants.NigeriaCountryID,
		StateID:    utils.PgInt2FromPtrNullable(stateID),
	})
	if err != nil {
		return nil, err
	}

	// Copy the database rows into the response list.
	items := make([]CollationStateBreakdownItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, CollationStateBreakdownItem{
			StateID:      r.StateID,
			StateName:    r.StateName,
			TotalPUs:     r.TotalPus,
			EC8AUploaded: r.Ec8aUploaded,
			TotalWards:   r.TotalWards,
			EC8BUploaded: r.Ec8bUploaded,
			TotalLGAs:    r.TotalLgas,
			EC8CUploaded: r.Ec8cUploaded,
			TotalStates:  r.TotalStates,
			EC8DUploaded: r.Ec8dUploaded,
		})
	}
	return items, nil
}

// ListCollationResults returns cursor-paginated EC8B/EC8C/EC8D collation sheets for the control-center tabs.
func (s *Service) ListCollationResults(ctx context.Context, params ListCollationResultsParams) (*CollationResultsPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	// Fetch 1 extra row to determine has_more without an extra query
	rows, err := s.queries.ListControlCenterCollationResults(ctx, queries.ListControlCenterCollationResultsParams{
		ElectionID:   params.ElectionID,
		PartyID:      params.PartyID,
		FormType:     params.FormType,
		StateID:      utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:       params.Geo.LgaIDs,
		LgaID:        utils.PgInt4FromPtr(params.Geo.LgaID),
		WardID:       utils.PgInt4FromPtr(params.Geo.WardID),
		Status:       utils.PgTextFromPtr(params.Status),
		MatchesAgent: utils.PgBoolFromPtr(params.MatchesAgent),
		MatchesInec:  utils.PgBoolFromPtr(params.MatchesINEC),
		Cursor:       utils.PgInt8FromPtr(params.Cursor),
		LimitVal:     limit + 1,
	})
	if err != nil {
		return nil, err
	}

	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	var nextCursor *int64
	if hasMore && len(rows) > 0 {
		id := rows[len(rows)-1].ID
		nextCursor = &id
	}

	items := make([]CollationResultItem, 0, len(rows))
	for _, r := range rows {
		candJSON := json.RawMessage(r.CandidateResults)
		if len(candJSON) == 0 {
			candJSON = json.RawMessage("[]")
		}
		items = append(items, CollationResultItem{
			ListControlCenterCollationResultsRow: r,
			CandidateResults:                     candJSON,
		})
	}

	// Count total matching sheets only on the first page (cursor == nil)
	var total *int64
	if params.Cursor == nil {
		count, countErr := s.queries.CountControlCenterCollationResults(ctx, queries.CountControlCenterCollationResultsParams{
			ElectionID:   params.ElectionID,
			PartyID:      params.PartyID,
			FormType:     params.FormType,
			StateID:      utils.PgInt2FromPtrNullable(params.Geo.StateID),
			LgaIds:       params.Geo.LgaIDs,
			LgaID:        utils.PgInt4FromPtr(params.Geo.LgaID),
			WardID:       utils.PgInt4FromPtr(params.Geo.WardID),
			Status:       utils.PgTextFromPtr(params.Status),
			MatchesAgent: utils.PgBoolFromPtr(params.MatchesAgent),
			MatchesInec:  utils.PgBoolFromPtr(params.MatchesINEC),
		})
		if countErr != nil {
			return nil, countErr
		}
		total = &count
	}

	return &CollationResultsPage{
		Total:      total,
		Results:    items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetCollationRollupComparison loads pre-aggregated agent and INEC rollups for a single EC8B/EC8C/EC8D scope
// using instant PK lookups on election_result_rollups and election_party_vote_rollups.
func (s *Service) GetCollationRollupComparison(ctx context.Context, params CollationRollupComparisonParams) (*CollationRollupComparisonResult, error) {
	var scopeType string
	switch params.FormType {
	case "EC8B":
		scopeType = "ward"
	case "EC8C":
		scopeType = "lga"
	case "EC8D":
		scopeType = "state"
	default:
		return nil, fmt.Errorf("invalid collation form_type: %s", params.FormType)
	}

	// Helper to load saved totals for one source
	loadSnapshot := func(source string, partyID int16) (*CollationRollupSnapshot, error) {
		rollup, err := s.queries.GetElectionResultRollup(ctx, queries.GetElectionResultRollupParams{
			ElectionID: params.ElectionID,
			Source:     source,
			PartyID:    partyID,
			ScopeType:  scopeType,
			ScopeID:    params.ScopeID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}

		// Load each party's vote total
		voteRows, err := s.queries.ListElectionPartyVoteRollups(ctx, queries.ListElectionPartyVoteRollupsParams{
			ElectionID: params.ElectionID,
			Source:     source,
			PartyID:    partyID,
			ScopeType:  scopeType,
			ScopeID:    params.ScopeID,
			LimitVal:   100,
		})
		if err != nil {
			return nil, err
		}

		// Shape party votes into a clean list
		partyVotes := make([]CollationRollupPartyVote, 0, len(voteRows))
		for _, v := range voteRows {
			partyVotes = append(partyVotes, CollationRollupPartyVote{
				PartyShortName: v.PartyShortName,
				VoteCount:      v.VoteCount,
			})
		}

		return &CollationRollupSnapshot{
			UploadedCount:    rollup.UploadedCount,
			RegisteredVoters: rollup.RegisteredVoters,
			AccreditedVoters: rollup.AccreditedVoters,
			VotesCast:        rollup.VotesCast,
			ValidVotes:       rollup.ValidVotes,
			RejectedVotes:    rollup.RejectedVotes,
			PartyVotes:       partyVotes,
		}, nil
	}

	agentSnap, err := loadSnapshot("agent", params.PartyID)
	if err != nil {
		return nil, err
	}
	inecSnap, err := loadSnapshot("inec", 0)
	if err != nil {
		return nil, err
	}

	return &CollationRollupComparisonResult{
		ScopeType: scopeType,
		ScopeID:   params.ScopeID,
		Agent:     agentSnap,
		Inec:      inecSnap,
	}, nil
}

// ListCollationAreasNotUploaded returns cursor-paginated wards, LGAs, or states that do not have
// a collation sheet uploaded yet for the given election, party, and form type.
func (s *Service) ListCollationAreasNotUploaded(ctx context.Context, params ListCollationAreasNotUploadedParams) (*CollationAreasNotUploadedPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 30
	} else if limit > 100 {
		limit = 100
	}

	// Default to the election's state when no state filter is set (keeps single-state elections clean)
	stateID := params.Geo.StateID
	if stateID == nil {
		election, err := s.electionsService.GetElectionByID(ctx, params.ElectionID)
		if err != nil {
			return nil, err
		}
		if election.StateID.Valid {
			v := election.StateID.Int16
			stateID = &v
		}
	}

	// Only pass LGA filter if we have any
	var lgaIDs []int32
	if len(params.Geo.LgaIDs) > 0 {
		lgaIDs = params.Geo.LgaIDs
	}

	// Convert filters to Postgres types
	pgStateID := utils.PgInt2FromPtrNullable(stateID)
	pgLgaID := utils.PgInt4FromPtr(params.Geo.LgaID)
	pgWardID := utils.PgInt4FromPtr(params.Geo.WardID)
	pgCursor := utils.PgInt4FromPtr(params.Cursor)
	fetchLimit := limit + 1

	// Store rows and total count
	items := make([]CollationAreaNotUploadedItem, 0, limit)
	var total *int64

	// Pick the right query for EC8B, EC8C, or EC8D
	switch params.FormType {
	case "EC8B":
		// Load missing wards
		rows, err := s.queries.ListWardsNotUploaded(ctx, queries.ListWardsNotUploadedParams{
			ElectionID: params.ElectionID,
			PartyID:    params.PartyID,
			StateID:    pgStateID,
			LgaIds:     lgaIDs,
			LgaID:      pgLgaID,
			WardID:     pgWardID,
			Cursor:     pgCursor,
			LimitVal:   fetchLimit,
		})
		if err != nil {
			return nil, err
		}

		// Shape ward rows into response items
		for _, r := range rows {
			items = append(items, CollationAreaNotUploadedItem{
				ScopeID:           r.ScopeID,
				StateID:           int16(r.StateID),
				LgaID:             r.LgaID,
				UnitName:          r.UnitName,
				StateName:         r.StateName,
				LgaName:           r.LgaName,
				TotalPus:          r.TotalPus,
				AgentEc8aUploaded: r.AgentEc8aUploaded,
				InecEc8aUploaded:  r.InecEc8aUploaded,
			})
		}

		// Count all missing wards on page 1
		if params.Cursor == nil {
			count, countErr := s.queries.CountWardsNotUploaded(ctx, queries.CountWardsNotUploadedParams{
				ElectionID: params.ElectionID,
				PartyID:    params.PartyID,
				StateID:    pgStateID,
				LgaIds:     lgaIDs,
				LgaID:      pgLgaID,
				WardID:     pgWardID,
			})
			if countErr != nil {
				return nil, countErr
			}
			total = &count
		}

	case "EC8C":
		rows, err := s.queries.ListLGAsNotUploaded(ctx, queries.ListLGAsNotUploadedParams{

			ElectionID: params.ElectionID,
			PartyID:    params.PartyID,
			StateID:    pgStateID,
			LgaIds:     lgaIDs,
			LgaID:      pgLgaID,
			Cursor:     pgCursor,
			LimitVal:   fetchLimit,
		})
		if err != nil {
			return nil, err
		}

		// Shape LGA rows into response items
		for _, r := range rows {
			items = append(items, CollationAreaNotUploadedItem{
				ScopeID:           r.ScopeID,
				StateID:           int16(r.StateID),
				UnitName:          r.UnitName,
				StateName:         r.StateName,
				TotalPus:          r.TotalPus,
				AgentEc8aUploaded: r.AgentEc8aUploaded,
				InecEc8aUploaded:  r.InecEc8aUploaded,
			})
		}

		// Count all missing LGAs on page 1
		if params.Cursor == nil {
			count, countErr := s.queries.CountLGAsNotUploaded(ctx, queries.CountLGAsNotUploadedParams{
				ElectionID: params.ElectionID,
				PartyID:    params.PartyID,
				StateID:    pgStateID,
				LgaIds:     lgaIDs,
				LgaID:      pgLgaID,
			})
			if countErr != nil {
				return nil, countErr
			}
			total = &count
		}

	case "EC8D":
		// Load missing states
		rows, err := s.queries.ListStatesNotUploaded(ctx, queries.ListStatesNotUploadedParams{
			ElectionID: params.ElectionID,
			PartyID:    params.PartyID,
			CountryID:  constants.NigeriaCountryID,
			StateID:    pgStateID,
			Cursor:     pgCursor,
			LimitVal:   fetchLimit,
		})
		if err != nil {
			return nil, err
		}

		// Shape state rows into response items
		for _, r := range rows {
			items = append(items, CollationAreaNotUploadedItem{
				ScopeID:           r.ScopeID,
				StateID:           int16(r.ScopeID),
				UnitName:          r.UnitName,
				StateName:         r.StateName,
				TotalPus:          r.TotalPus,
				AgentEc8aUploaded: r.AgentEc8aUploaded,
				InecEc8aUploaded:  r.InecEc8aUploaded,
			})
		}

		// Count all missing states on page 1
		if params.Cursor == nil {
			count, countErr := s.queries.CountStatesNotUploaded(ctx, queries.CountStatesNotUploadedParams{
				ElectionID: params.ElectionID,
				PartyID:    params.PartyID,
				CountryID:  constants.NigeriaCountryID,
				StateID:    pgStateID,
			})
			if countErr != nil {
				return nil, countErr
			}
			total = &count
		}

	default:
		return nil, fmt.Errorf("invalid collation form_type: %s", params.FormType)
	}

	// Check if there is a next page
	hasMore := len(items) > int(limit)
	if hasMore {
		items = items[:limit]
	}

	// Set cursor to the last item on this page
	var nextCursor *int32
	if hasMore && len(items) > 0 {
		id := items[len(items)-1].ScopeID
		nextCursor = &id
	}

	return &CollationAreasNotUploadedPage{
		Total:      total,
		Results:    items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetCollationSupervisors returns Redis-cached supervisors assigned to a ward, LGA, or state
// along with the next-tier supervisors for escalation.
func (s *Service) GetCollationSupervisors(ctx context.Context, params CollationSupervisorsParams) (*CollationSupervisorsResponse, error) {
	var supervisors []teamservice.TeamMemberItem
	var parentSupervisors []teamservice.TeamMemberItem
	var err error

	switch params.FormType {
	case "EC8B":
		// Load ward supervisors for this ward (Redis-cached).
		supervisors, err = s.teamService.GetWardSupervisors(ctx, params.PartyID, params.ElectionGroupID, 0, 0, params.ScopeID)
		if err != nil {
			return nil, err
		}

		// Also load LGA supervisors for escalation when the parent LGA ID is available.
		if params.LgaID > 0 {
			parentSupervisors, err = s.teamService.GetLgaSupervisors(ctx, params.PartyID, params.ElectionGroupID, 0, params.LgaID)
			if err != nil {
				return nil, err
			}
		}

	case "EC8C":
		// Load LGA supervisors for this LGA (Redis-cached).
		supervisors, err = s.teamService.GetLgaSupervisors(ctx, params.PartyID, params.ElectionGroupID, 0, params.ScopeID)
		if err != nil {
			return nil, err
		}

		// Also load state supervisors for escalation when the parent state ID is available.
		if params.StateID > 0 {
			parentSupervisors, err = s.teamService.GetStateSupervisors(ctx, params.PartyID, params.ElectionGroupID, params.StateID)
			if err != nil {
				return nil, err
			}
		}

	case "EC8D":
		// Load state supervisors for this state (Redis-cached; no higher escalation tier).
		supervisors, err = s.teamService.GetStateSupervisors(ctx, params.PartyID, params.ElectionGroupID, int16(params.ScopeID))
		if err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("invalid collation form_type: %s", params.FormType)
	}

	if supervisors == nil {
		supervisors = []teamservice.TeamMemberItem{}
	}
	if parentSupervisors == nil {
		parentSupervisors = []teamservice.TeamMemberItem{}
	}

	return &CollationSupervisorsResponse{
		Supervisors:       supervisors,
		ParentSupervisors: parentSupervisors,
	}, nil
}

// GetFlaggedSummary reads top-line flagged counts from election_result_rollups and per-code counts
// from election_flag_code_rollups (<5ms PK lookups). For source='inec', it also auto-enrolls the
// viewing party in election_flag_rollup_parties and triggers a one-time async build of its won/lost counts.
func (s *Service) GetFlaggedSummary(ctx context.Context, params FlaggedSummaryParams) (*FlaggedSummaryResult, error) {
	// Pick INEC or agent totals
	rollupSource := election_rollups.SourceINEC
	basePartyID := int16(0)
	if params.Source == election_rollups.SourceAgent {
		rollupSource = election_rollups.SourceAgent
		basePartyID = params.PartyID
	}

	// Pick the area (ward, LGA, state, or country)
	scopeType, scopeID, ok := resolveRollupScope(params.Geo)
	if !ok {
		return &FlaggedSummaryResult{
			Source:    rollupSource,
			ScopeType: "unsupported",
			Codes:     []FlagCodeSummaryItem{},
		}, nil
	}

	// Build the empty response to fill in
	out := &FlaggedSummaryResult{
		Source:             rollupSource,
		ScopeType:          scopeType,
		PartyOutcomesReady: rollupSource == election_rollups.SourceAgent, // Ready right away for agent totals
		Codes:              []FlagCodeSummaryItem{},
	}

	// Top-line counts from election_result_rollups
	rollup, err := s.queries.GetElectionResultRollup(ctx, queries.GetElectionResultRollupParams{
		ElectionID: params.ElectionID,
		Source:     rollupSource,
		PartyID:    basePartyID,
		ScopeType:  scopeType,
		ScopeID:    scopeID,
	})
	if err == nil {
		out.UploadedCount = rollup.UploadedCount
		out.FlaggedCount = rollup.FlaggedCount
		out.OverVotingCount = rollup.OverVotingCount
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Load per-code flag counts.
	// For INEC flags, use this party's own counts (includes won/lost).
	// If it isn't ready yet, we fall back to the shared INEC counts below.
	var codeRows []queries.ListElectionFlagCodeRollupsRow
	if rollupSource == election_rollups.SourceINEC && params.PartyID > 0 {
		enrolled, err := s.queries.IsPartyEnrolledForFlagRollup(ctx, queries.IsPartyEnrolledForFlagRollupParams{
			ElectionID: params.ElectionID,
			PartyID:    params.PartyID,
		})

		// Already enrolled: load this party's INEC flag counts
		if err == nil && enrolled {
			// Query pre-built won/lost counts for flagged areas for this party in the selected area
			partyRows, pErr := s.queries.ListElectionFlagCodeRollups(ctx, queries.ListElectionFlagCodeRollupsParams{
				ElectionID: params.ElectionID,
				Source:     election_rollups.SourceINEC,
				PartyID:    params.PartyID,
				ScopeType:  scopeType,
				ScopeID:    scopeID,
			})
			if pErr == nil && len(partyRows) > 0 {
				codeRows = partyRows
				out.PartyOutcomesReady = true
			}
		} else if err == nil && !enrolled {
			// First time this party views INEC flags: enroll it and build its counts in the background
			inserted, enrollErr := s.queries.EnrollPartyForFlagRollup(ctx, queries.EnrollPartyForFlagRollupParams{
				ElectionID: params.ElectionID,
				PartyID:    params.PartyID,
			})

			// Only kick off the background build if this request actually enrolled the party (prevents duplicate builds)
			if enrollErr == nil && inserted > 0 {
				qHandle := s.queries
				elID := params.ElectionID
				egID := params.ElectionGroupID
				pID := params.PartyID

				// Build this party's INEC flag counts in the background so this request stays fast
				go func() {
					bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
					defer cancel()

					if buildErr := election_rollups.RebuildInecFlagRollupsForPartyWithQueries(bgCtx, qHandle, elID, egID, pID); buildErr != nil {
						slog.Warn("failed async inec flag rollup build for enrolled party", "election_id", elID, "party_id", pID, "err", buildErr)

						// Un-enroll on failure so the next visit automatically retries instead of staying stuck with 0 rows
						_ = qHandle.UnEnrollPartyForFlagRollup(context.Background(), queries.UnEnrollPartyForFlagRollupParams{
							ElectionID: elID,
							PartyID:    pID,
						})
					}
				}()
			}
		}
	}

	// Fall back to basePartyID (shared party_id=0 for 'inec', owning party_id for 'agent')
	if len(codeRows) == 0 {
		codeRows, err = s.queries.ListElectionFlagCodeRollups(ctx, queries.ListElectionFlagCodeRollupsParams{
			ElectionID: params.ElectionID,
			Source:     rollupSource,
			PartyID:    basePartyID,
			ScopeType:  scopeType,
			ScopeID:    scopeID,
		})
		if err != nil {
			return nil, err
		}
	}

	// Copy each flag count into the response list
	out.Codes = make([]FlagCodeSummaryItem, 0, len(codeRows))
	for _, r := range codeRows {
		out.Codes = append(out.Codes, FlagCodeSummaryItem{
			FlagCategory: r.FlagCategory,
			FlagCode:     r.FlagCode,
			PUCount:      r.PuCount,
			LostPUCount:  r.LostPuCount,
			WonPUCount:   r.WonPuCount,
		})
	}

	return out, nil
}
