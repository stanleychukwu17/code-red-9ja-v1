package controlcenter

import (
	"context"
	"encoding/json"
	"free9ja/api/internal/db/queries"
	electionsservice "free9ja/api/internal/service/elections"
	teamservice "free9ja/api/internal/service/team"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	ResultSourceAgents = "agents"
	ResultSourceINEC   = "inec"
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
	CheckStateByID(ctx context.Context, stateID int16) (queries.CState, error)
	GetLGAByID(ctx context.Context, id int32) (queries.Lga, error)
	GetLGAs(ctx context.Context, stateID int32) ([]queries.Lga, error)
	GetNationalMetrics(ctx context.Context) (queries.NationalMetric, error)
}

type WardLookup interface {
	GetWardByID(ctx context.Context, id int32) (queries.Ward, error)
}

type PollingUnitLookup interface {
	GetPollingUnitByID(ctx context.Context, id int32) (queries.PollingUnit, error)
}

type ElectionLookup interface {
	GetElectionByID(ctx context.Context, id int32) (queries.ElectionDetails, error)
	GetElectionCandidates(ctx context.Context, electionID int32) ([]electionsservice.ElectionCandidateItem, error)
}

type TeamLookup interface {
	GetPollingAgents(ctx context.Context, partyID int16, electionGroupID int32, stateID int16, lgaID int32, wardID int32, pollingUnitID int32) ([]teamservice.TeamMemberItem, error)
	GetWardSupervisors(ctx context.Context, partyID int16, electionGroupID int32, stateID int16, lgaID int32, wardID int32) ([]teamservice.TeamMemberItem, error)
	GetLgaSupervisors(ctx context.Context, partyID int16, electionGroupID int32, stateID int16, lgaID int32) ([]teamservice.TeamMemberItem, error)
	GetStateSupervisors(ctx context.Context, partyID int16, electionGroupID int32, stateID int16) ([]teamservice.TeamMemberItem, error)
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

type PartyResultUploadSummaryParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
}

type InecUploadSummaryParams struct {
	ElectionID int32
	Geo        ScopedGeoFilters
}

type InecUploadedResultItem struct {
	queries.ListINECPollingUnitResultsRow
	Scores []queries.InecPollingUnitResultScore `json:"scores"`
}

type FinalResultItem struct {
	queries.ListControlCenterFinalResultsRow
	CandidateResults json.RawMessage `json:"candidate_results"`
}

type FinalResultsPage struct {
	Total                     *int64            `json:"total,omitempty"`
	InecElectionIDForThatYear string            `json:"inec_election_id_for_that_year,omitempty"`
	Results                   []FinalResultItem `json:"results"`
	NextCursor                *int64            `json:"next_cursor,omitempty"`
	HasMore                   bool              `json:"has_more"`
}

type ListFinalResultsParams struct {
	ElectionID   int32
	PartyID      int16
	Geo          ScopedGeoFilters
	MatchesINEC  *bool
	ResultStatus *string
	PUOutcome    *string
	DisputeCode  *string
	Cursor       *int64
	Limit        int32
}

type InecUploadedResultsPage struct {
	Total                     *int64                   `json:"total,omitempty"`
	InecElectionIDForThatYear string                   `json:"inec_election_id_for_that_year,omitempty"`
	Results                   []InecUploadedResultItem `json:"results"`
	NextCursor                *int64                   `json:"next_cursor,omitempty"`
	HasMore                   bool                     `json:"has_more"`
}

type ListInecUploadedResultsParams struct {
	ElectionID  int32
	PartyID     int16
	Geo         ScopedGeoFilters
	Statuses    []string
	DisputeCode *string
	Cursor      *int64
	Limit       int32
}

type InecNotUploadedPollingUnitsPage struct {
	Total                     *int64                                          `json:"total,omitempty"`
	InecElectionIDForThatYear string                                          `json:"inec_election_id_for_that_year,omitempty"`
	Results                   []queries.ListPollingUnitsWithoutINECResultsRow `json:"results"`
	NextCursor                *int32                                          `json:"next_cursor,omitempty"`
	HasMore                   bool                                            `json:"has_more"`
}

type ListInecNotUploadedPollingUnitsParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
	Cursor     *int32
	Limit      int32
}

type AgentsNotUploadedPage struct {
	Total      *int64                                         `json:"total,omitempty"`
	Results    []queries.ListPollingUnitsAgentsNotUploadedRow `json:"results"`
	NextCursor *int64                                         `json:"next_cursor,omitempty"`
	HasMore    bool                                           `json:"has_more"`
}

type ListAgentsNotUploadedParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
	Cursor     *int64
	Limit      int32
}

type PUDetailsINECResult struct {
	ID                           int64                                `json:"id"`
	ResultSheetImageURL          string                               `json:"result_sheet_image_url"`
	Status                       string                               `json:"status"`
	RegisteredVoters             int32                                `json:"registered_voters"`
	AccreditedVoters             int32                                `json:"accredited_voters"`
	BallotPapersIssued           int32                                `json:"ballot_papers_issued"`
	UnusedBallotPapers           int32                                `json:"unused_ballot_papers"`
	SpoiledBallotPapers          int32                                `json:"spoiled_ballot_papers"`
	RejectedVotes                int32                                `json:"rejected_votes"`
	ValidVotes                   int32                                `json:"valid_votes"`
	UsedBallotPapers             int32                                `json:"used_ballot_papers"`
	VotesCast                    int32                                `json:"votes_cast"`
	SerialNumber                 string                               `json:"serial_number"`
	SheetDate                    pgtype.Date                          `json:"sheet_date"`
	PresidingOfficerName         string                               `json:"presiding_officer_name"`
	HasPresidingOfficerSignature bool                                 `json:"has_presiding_officer_signature"`
	DocumentCapturedAt           pgtype.Timestamptz                   `json:"document_captured_at"`
	DocumentDeviceModel          pgtype.Text                          `json:"document_device_model"`
	DocumentMetadata             json.RawMessage                      `json:"document_metadata,omitempty"`
	Scores                       []queries.InecPollingUnitResultScore `json:"scores"`
}

type PUDetailsFinalResult struct {
	queries.GetControlCenterPUFinalResultRow
	CandidateResults json.RawMessage `json:"candidate_results"`
}

type PUDetailsResponse struct {
	Agents      []queries.ListControlCenterPUAgentsWithSubmissionsRow `json:"agents"`
	InecResult  *PUDetailsINECResult                                  `json:"inec_result,omitempty"`
	FinalResult *PUDetailsFinalResult                                 `json:"final_result,omitempty"`
}

type GetPollingUnitDetailsParams struct {
	ElectionID      int32
	ElectionGroupID int32
	PartyID         int16
	PollingUnitID   int32
	IncludeINEC     bool
	IncludeFinal    bool
}

type PUAgentsAndSupervisorsResponse struct {
	Agents          []teamservice.TeamMemberItem `json:"agents"`
	WardSupervisors []teamservice.TeamMemberItem `json:"ward_supervisors"`
}

type CollationSupervisorsParams struct {
	ElectionGroupID int32
	PartyID         int16
	FormType        string
	ScopeID         int32
	StateID         int16
	LgaID           int32
}

type CollationSupervisorsResponse struct {
	Supervisors       []teamservice.TeamMemberItem `json:"supervisors"`
	ParentSupervisors []teamservice.TeamMemberItem `json:"parent_supervisors"`
}

type ListPollingUnitUpdatesFeedParams struct {
	ElectionGroupID int32
	PartyID         int16
	Geo             ScopedGeoFilters
	RoleType        *string
	UserID          *int64
	HasIssues       *bool
	HasMedia        *bool
	Cursor          *int64
	Limit           int32
}

type PollingUnitUpdateFeedItem struct {
	queries.ListControlCenterPollingUnitUpdatesRow
	Media []queries.PollingUnitUpdateMedium `json:"media"`
}

type PollingUnitUpdatesFeedPage struct {
	Updates    []PollingUnitUpdateFeedItem `json:"updates"`
	NextCursor *int64                      `json:"next_cursor,omitempty"`
	HasMore    bool                        `json:"has_more"`
}

type ListIncidentsParams struct {
	ElectionGroupID int32
	PartyID         int16
	Geo             ScopedGeoFilters
	IsActive        *bool
	Severity        *string
	IssueOptionIDs  []int16
	Cursor          *int64
	Limit           int32
}

type IncidentsSummary struct {
	TotalCount    int64 `json:"total_count"`
	ActiveCount   int64 `json:"active_count"`
	ResolvedCount int64 `json:"resolved_count"`
}

type IncidentsPage struct {
	Summary    *IncidentsSummary                       `json:"summary,omitempty"`
	TopIssues  []queries.GetControlCenterTopIssuesRow  `json:"top_issues,omitempty"`
	Incidents  []queries.ListControlCenterIncidentsRow `json:"incidents"`
	NextCursor *int64                                  `json:"next_cursor,omitempty"`
	HasMore    bool                                    `json:"has_more"`
}

type PartyVoteTotalsParams struct {
	ElectionID int32
	PartyID    int16
	Source     string
	Geo        ScopedGeoFilters
	Limit      int32
}

type PartyVoteTotalItem struct {
	PartyShortName string `json:"party_short_name"`
	TotalVotes     int64  `json:"total_votes"`
	CandidateName  string `json:"candidate_name,omitempty"`
}

type PartyVoteTotalsResult struct {
	Source string               `json:"source"`
	Totals []PartyVoteTotalItem `json:"totals"`
}

type ResultFiguresOverviewParams struct {
	ElectionID int32
	PartyID    int16
	Source     string
	Geo        ScopedGeoFilters
}

type ResultFiguresCandidateItem struct {
	PartyID                           int16   `json:"party_id,omitempty"`
	PartyShortName                    string  `json:"party_short_name"`
	PartyLogo                         string  `json:"party_logo,omitempty"`
	PartyColorHex                     *string `json:"party_color_hex,omitempty"`
	PartyDarkColorHex                 *string `json:"party_dark_color_hex,omitempty"`
	CandidateName                     string  `json:"candidate_name,omitempty"`
	CandidateAvatar                   *string `json:"candidate_avatar,omitempty"`
	VoteCount                         int64   `json:"vote_count"`
	VoteShare                         float64 `json:"vote_share"`
	IsLeading                         bool    `json:"is_leading"`
	PollingUnitsWinningCount          int32   `json:"polling_units_winning_count"`
	WardsWinningCount                 int32   `json:"wards_winning_count"`
	StateConstituencyWinningCount     int32   `json:"state_constituency_winning_count"`
	LGAsWinningCount                  int32   `json:"lgas_winning_count"`
	FederalConstituenciesWinningCount int32   `json:"federal_constituencies_winning_count"`
	SenatorialDistrictsWinningCount   int32   `json:"senatorial_districts_winning_count"`
	StatesWinningCount                int32   `json:"states_winning_count"`
}

type ResultFiguresOverviewResult struct {
	Source           string                       `json:"source"`
	ScopeType        string                       `json:"scope_type"`
	ScopeID          int32                        `json:"scope_id"`
	CandidateResults []ResultFiguresCandidateItem `json:"candidate_results"`
}

type CollationTierSummary struct {
	Code          string  `json:"code"`
	Total         int64   `json:"total"`
	Processed     int64   `json:"processed"`
	Pending       int64   `json:"pending"`
	Flagged       int64   `json:"flagged"`
	AgentMismatch int64   `json:"agent_mismatch"`
	InecMismatch  int64   `json:"inec_mismatch"`
	Pct           float64 `json:"pct"`
}

type CollationResultsSummaryParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
}

type CollationResultsSummaryResult struct {
	EC8A CollationTierSummary `json:"ec8a"`
	EC8B CollationTierSummary `json:"ec8b"`
	EC8C CollationTierSummary `json:"ec8c"`
	EC8D CollationTierSummary `json:"ec8d"`
}

type CollationStateBreakdownParams struct {
	ElectionID int32
	PartyID    int16
	Geo        ScopedGeoFilters
}

type CollationStateBreakdownItem struct {
	StateID      int16  `json:"state_id"`
	StateName    string `json:"state_name"`
	TotalPUs     int64  `json:"total_pus"`
	EC8AUploaded int64  `json:"ec8a_uploaded"`
	TotalWards   int64  `json:"total_wards"`
	EC8BUploaded int64  `json:"ec8b_uploaded"`
	TotalLGAs    int64  `json:"total_lgas"`
	EC8CUploaded int64  `json:"ec8c_uploaded"`
	TotalStates  int64  `json:"total_states"`
	EC8DUploaded int64  `json:"ec8d_uploaded"`
}

type CollationResultItem struct {
	queries.ListControlCenterCollationResultsRow
	CandidateResults json.RawMessage `json:"candidate_results"`
}

type CollationResultsPage struct {
	Total      *int64                `json:"total,omitempty"`
	Results    []CollationResultItem `json:"results"`
	NextCursor *int64                `json:"next_cursor,omitempty"`
	HasMore    bool                  `json:"has_more"`
}

type CollationRollupPartyVote struct {
	PartyShortName string `json:"party_short_name"`
	VoteCount      int64  `json:"vote_count"`
}

type CollationRollupSnapshot struct {
	UploadedCount    int32                      `json:"uploaded_count"`
	RegisteredVoters int64                      `json:"registered_voters"`
	AccreditedVoters int64                      `json:"accredited_voters"`
	VotesCast        int64                      `json:"votes_cast"`
	ValidVotes       int64                      `json:"valid_votes"`
	RejectedVotes    int64                      `json:"rejected_votes"`
	PartyVotes       []CollationRollupPartyVote `json:"party_votes"`
}

type CollationRollupComparisonParams struct {
	ElectionID int32
	PartyID    int16
	FormType   string
	ScopeID    int32
}

type CollationRollupComparisonResult struct {
	ScopeType string                   `json:"scope_type"`
	ScopeID   int32                    `json:"scope_id"`
	Agent     *CollationRollupSnapshot `json:"agent"`
	Inec      *CollationRollupSnapshot `json:"inec"`
}

type ListCollationResultsParams struct {
	ElectionID   int32
	PartyID      int16
	FormType     string
	Geo          ScopedGeoFilters
	Status       *string
	MatchesAgent *bool
	MatchesINEC  *bool
	Cursor       *int64
	Limit        int32
}

type ListCollationAreasNotUploadedParams struct {
	ElectionID int32
	PartyID    int16
	FormType   string
	Geo        ScopedGeoFilters
	Cursor     *int32
	Limit      int32
}

type CollationAreaNotUploadedItem struct {
	ScopeID           int32  `json:"scope_id"`
	StateID           int16  `json:"state_id,omitempty"`
	LgaID             int32  `json:"lga_id,omitempty"`
	UnitName          string `json:"unit_name"`
	StateName         string `json:"state_name"`
	LgaName           string `json:"lga_name"`
	TotalPus          int32  `json:"total_pus"`
	AgentEc8aUploaded int32  `json:"agent_ec8a_uploaded"`
	InecEc8aUploaded  int32  `json:"inec_ec8a_uploaded"`
}

type CollationAreasNotUploadedPage struct {
	Total      *int64                         `json:"total,omitempty"`
	Results    []CollationAreaNotUploadedItem `json:"results"`
	NextCursor *int32                         `json:"next_cursor,omitempty"`
	HasMore    bool                           `json:"has_more"`
}

type FlaggedSummaryParams struct {
	ElectionGroupID int32
	ElectionID      int32
	PartyID         int16
	Source          string // "inec" or "agent"
	Geo             ScopedGeoFilters
}

type FlagCodeSummaryItem struct {
	FlagCategory string `json:"flag_category"`
	FlagCode     string `json:"flag_code"`
	PUCount      int32  `json:"pu_count"`
	LostPUCount  int32  `json:"lost_pu_count"`
	WonPUCount   int32  `json:"won_pu_count"`
}

type FlaggedSummaryResult struct {
	Source             string                `json:"source"`
	ScopeType          string                `json:"scope_type"`
	UploadedCount      int32                 `json:"uploaded_count"`
	FlaggedCount       int32                 `json:"flagged_count"`
	OverVotingCount    int32                 `json:"over_voting_count"`
	PartyOutcomesReady bool                  `json:"party_outcomes_ready"`
	Codes              []FlagCodeSummaryItem `json:"codes"`
}
