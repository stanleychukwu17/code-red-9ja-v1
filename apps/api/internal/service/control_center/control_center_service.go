package controlcenter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type SenatorialDistrictLookup interface {
	GetSenatorialDistrictByID(ctx context.Context, id int32) (queries.SenatorialDistrict, error)
}

type FederalConstituencyLookup interface {
	GetFederalConstituencyByID(ctx context.Context, id int32) (queries.FederalConstituency, error)
}

type StateConstituencyLookup interface {
	GetStateConstituencyByID(ctx context.Context, id int32) (queries.StateConstituency, error)
}

type LGALookup interface {
	GetLGAByID(ctx context.Context, id int32) (queries.Lga, error)
	GetLGAs(ctx context.Context, stateID int32) ([]queries.Lga, error)
}

type WardLookup interface {
	GetWardByID(ctx context.Context, id int32) (queries.Ward, error)
}

type PollingUnitLookup interface {
	GetPollingUnitByID(ctx context.Context, id int32) (queries.PollingUnit, error)
}

type Service struct {
	queries                      *queries.Queries
	rdb                          *redis.Client
	senatorialDistrictsService   SenatorialDistrictLookup
	federalConstituenciesService FederalConstituencyLookup
	stateConstituenciesService   StateConstituencyLookup
	bodiesService                LGALookup
	wardsService                 WardLookup
	pollingUnitsService          PollingUnitLookup
}

type ScopedGeoFilters struct {
	StateID               *int16  `json:"state_id"`
	LgaID                 *int32  `json:"lga_id"`
	LgaIDs                []int32 `json:"lga_ids,omitempty"`
	WardID                *int32  `json:"ward_id"`
	PollingUnitID         *int32  `json:"polling_unit_id"`
	SenatorialDistrictID  *int32  `json:"senatorial_district_id"`
	FederalConstituencyID *int32  `json:"federal_constituency_id"`
	StateConstituencyID   *int32  `json:"state_constituency_id"`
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

type PartyResultUploadSummaryParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
}

// GetPartyResultUploadSummary counts uploaded, disrupted, and INEC-mismatched final results for a party.
func (s *Service) GetPartyResultUploadSummary(ctx context.Context, params PartyResultUploadSummaryParams) (queries.GetPartyResultUploadSummaryCountsRow, error) {
	return s.queries.GetPartyResultUploadSummaryCounts(ctx, queries.GetPartyResultUploadSummaryCountsParams{
		ElectionID:    params.ElectionID,
		PartyID:       utils.PgInt2FromInt16(params.PartyID),
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
	})
}

type InecUploadSummaryParams struct {
	ElectionID int32
	Geo        ScopedGeoFilters
}

// CountPollingUnitsForSummary reads pre-computed polling_units_count for the tightest scope between election and geo filters.
func (s *Service) CountPollingUnitsForSummary(ctx context.Context, electionID int32, geo ScopedGeoFilters) (int64, error) {
	if geo.PollingUnitID != nil {
		return 1, nil
	}

	election, err := s.queries.GetElectionInstanceByID(ctx, electionID)
	if err != nil {
		return 0, err
	}

	if wardID := firstNonNilInt32(geo.WardID, utils.PtrFromPgInt4(election.WardID)); wardID != nil {
		row, err := s.queries.GetWardByID(ctx, *wardID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	if len(geo.LgaIDs) > 0 {
		return s.queries.SumLGAPollingUnitsCountByIDs(ctx, geo.LgaIDs)
	}

	if lgaID := firstNonNilInt32(geo.LgaID, utils.PtrFromPgInt4(election.LgaID)); lgaID != nil {
		row, err := s.queries.GetLGAByID(ctx, *lgaID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	if stateConstID := firstNonNilInt32(geo.StateConstituencyID, utils.PtrFromPgInt4(election.StateConstituencyID)); stateConstID != nil {
		row, err := s.queries.GetStateConstituencyByID(ctx, *stateConstID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	if fedConstID := firstNonNilInt32(geo.FederalConstituencyID, utils.PtrFromPgInt4(election.FederalConstituencyID)); fedConstID != nil {
		row, err := s.queries.GetFederalConstituencyByID(ctx, *fedConstID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	if senDistID := firstNonNilInt32(geo.SenatorialDistrictID, utils.PtrFromPgInt4(election.SenatorialDistrictID)); senDistID != nil {
		row, err := s.queries.GetSenatorialDistrictByID(ctx, *senDistID)
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	var stateID *int16
	if geo.StateID != nil {
		stateID = geo.StateID
	} else if election.StateID.Valid {
		v := election.StateID.Int16
		stateID = &v
	}
	if stateID != nil {
		row, err := s.queries.GetStateDetailsByID(ctx, int32(*stateID))
		if err != nil {
			return 0, err
		}
		return int64(row.PollingUnitsCount), nil
	}

	nm, err := s.queries.GetNationalMetrics(ctx)
	if err != nil {
		return 0, err
	}
	return int64(nm.PollingUnitsCount), nil
}

func firstNonNilInt32(a, b *int32) *int32 {
	if a != nil {
		return a
	}
	return b
}

// GetInecUploadSummary counts scraped INEC results and flagged INEC results for the selected filters.
func (s *Service) GetInecUploadSummary(ctx context.Context, params InecUploadSummaryParams) (queries.GetInecUploadSummaryCountsRow, error) {
	return s.queries.GetInecUploadSummaryCounts(ctx, queries.GetInecUploadSummaryCountsParams{
		ElectionID:    params.ElectionID,
		StateID:       utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:        params.Geo.LgaIDs,
		WardID:        utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID: utils.PgInt4FromPtr(params.Geo.PollingUnitID),
	})
}

type InecUploadedResultItem struct {
	queries.ListINECPollingUnitResultsRow
	Scores []queries.InecPollingUnitResultScore `json:"scores"`
}

type InecUploadedResultsPage struct {
	Results    []InecUploadedResultItem `json:"results"`
	NextCursor *int64                   `json:"next_cursor,omitempty"`
	HasMore    bool                     `json:"has_more"`
}

type ListInecUploadedResultsParams struct {
	ElectionGroupID int32
	ElectionID      *int32
	Geo             ScopedGeoFilters
	Cursor          *int64
	Limit           int32
}

// ListInecUploadedResults returns paginated INEC uploaded result sheets and their party scores for the given filters.
func (s *Service) ListInecUploadedResults(ctx context.Context, params ListInecUploadedResultsParams) (*InecUploadedResultsPage, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	rows, err := s.queries.ListINECPollingUnitResults(ctx, queries.ListINECPollingUnitResultsParams{
		ElectionGroupID: params.ElectionGroupID,
		ElectionID:      utils.PgInt4FromPtr(params.ElectionID),
		StateID:         utils.PgInt2FromPtrNullable(params.Geo.StateID),
		LgaIds:          params.Geo.LgaIDs,
		WardID:          utils.PgInt4FromPtr(params.Geo.WardID),
		PollingUnitID:   utils.PgInt4FromPtr(params.Geo.PollingUnitID),
		Cursor:          utils.PgInt8FromPtr(params.Cursor),
		LimitVal:        limit + 1,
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

	return &InecUploadedResultsPage{
		Results:    items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}
