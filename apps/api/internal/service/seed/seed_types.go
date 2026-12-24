package seedservice

type SeedUserRequest struct {
	Num                 int               `json:"num"`
	Email               string            `json:"email"`
	Avatar              string            `json:"avatar"`
	Phone               *string           `json:"phone"`
	Username            *string           `json:"username"`
	Password            string            `json:"password"`
	LastName            string            `json:"last_name"`
	FirstName           string            `json:"first_name"`
	MiddleName          *string           `json:"middle_name"`
	Gender              string            `json:"gender"`
	DateOfBirth         string            `json:"date_of_birth"`
	CurrentCountry      int16             `json:"current_country"`
	CurrentState        int16             `json:"current_state"`
	CurrentLga          *int32            `json:"current_lga"`
	CurrentWard         *int32            `json:"current_ward"`
	CurrentCity         *int32            `json:"current_city"`
	PollingUnitID       *int32            `json:"polling_unit_id"`
	StateOfOrigin       *int16            `json:"state_of_origin"`
	PartyID             *int16            `json:"party_id"`
	AccountStatus       string            `json:"account_status"`
	IsVerified          bool              `json:"is_verified"`
	VerificationTypeID  *int16            `json:"verification_type_id,omitempty"`
	VerificationTypeIDs []int16           `json:"verification_type_ids,omitempty"`
	IsPolitician        bool              `json:"is_politician"`
	Position            *SeedUserPosition `json:"position,omitempty"`
}

type SeedUserPosition struct {
	Level        string `json:"level"` // "state", "lga", "national"
	PositionID   int32  `json:"position_id"`
	PositionName string `json:"position_name,omitempty"`
}

type PartyAdminsData struct {
	ID              int16   `json:"id"` // partyID
	PartyAdmin      []int64 `json:"party_admin"`
	SuperPartyAdmin []int64 `json:"super_party_admin"`
}

type SeedAdminsRequest struct {
	SuperAdmins []int64                      `json:"super_admins"`
	Admins      []int64                      `json:"admins"`
	Parties     []map[string]PartyAdminsData `json:"parties"`
}

type SeedElectionGroupRequest struct {
	Name         string  `json:"name"`
	ElectionDate string  `json:"election_date"`
	Description  *string `json:"description,omitempty"`
}

// SetElectionGroupTodayRequest defines the input payload for shifting an election group to today.
type SetElectionGroupTodayRequest struct {
	ElectionGroupID int32  `json:"election_group_id"`
	Date            string `json:"date,omitempty"` // Optional YYYY-MM-DD; defaults to today if empty.
}

// SetElectionGroupTodayResponse defines the result of shifting an election group to today.
type SetElectionGroupTodayResponse struct {
	ElectionGroupID       int32  `json:"election_group_id"`
	ElectionGroupName     string `json:"election_group_name"`
	PreviousElectionDate  string `json:"previous_election_date"`
	NewElectionDate       string `json:"new_election_date"`
	UpdatedElectionsCount int64  `json:"updated_elections_count"`
}

// SeedElectionInstanceRequest represents an election instance to be seeded.
type SeedElectionInstanceRequest struct {
	OfficeID               int16   `json:"office_id"`
	OfficeName             string  `json:"office_name,omitempty"`
	Scope                  string  `json:"scope"`
	ElectionDate           string  `json:"election_date"`
	StateIDs               []int16 `json:"state_ids,omitempty"`
	SenatorialDistrictIDs  []int32 `json:"senatorial_district_ids,omitempty"`
	FederalConstituencyIDs []int32 `json:"federal_constituency_ids,omitempty"`
	StateConstituencyIDs   []int32 `json:"state_constituency_ids,omitempty"`
}

// CandidateProfile contains personal and demographic user fields common to candidates and running mates.
type CandidateProfile struct {
	Num                 int     `json:"num,omitempty"`
	Role                string  `json:"role,omitempty"`
	Name                string  `json:"name,omitempty"`
	FirstName           string  `json:"first_name"`
	MiddleName          *string `json:"middle_name,omitempty"`
	LastName            string  `json:"last_name"`
	Username            *string `json:"username,omitempty"`
	Email               string  `json:"email"`
	Phone               *string `json:"phone,omitempty"`
	Avatar              string  `json:"avatar,omitempty"`
	IsPolitician        bool    `json:"is_politician,omitempty"`
	IsVerified          bool    `json:"is_verified,omitempty"`
	VerificationTypeID  *int16  `json:"verification_type_id,omitempty"`
	VerificationTypeIDs []int16 `json:"verification_type_ids,omitempty"`
	PartyID             int16   `json:"party_id"`
	PartyShortName      string  `json:"party_short_name,omitempty"`
	CurrentCountry      int16   `json:"current_country"`
	CurrentState        int16   `json:"current_state"`
	StateOfOrigin       *int16  `json:"state_of_origin,omitempty"`
	CurrentLga          *int32  `json:"current_lga,omitempty"`
	CurrentWard         *int32  `json:"current_ward,omitempty"`
	CurrentCity         *int32  `json:"current_city,omitempty"`
	PollingUnitID       *int32  `json:"polling_unit_id,omitempty"`
	DateOfBirth         string  `json:"date_of_birth"`
	Gender              string  `json:"gender"`
	Qualifications      string  `json:"qualifications,omitempty"`
}

type PresidentialCandidateRequest struct {
	TicketNum      int               `json:"ticket_num,omitempty"`
	PartyShortName string            `json:"party_short_name,omitempty"`
	PartyID        int16             `json:"party_id"`
	Candidate      CandidateProfile  `json:"candidate"`
	RunningMate    *CandidateProfile `json:"running_mate,omitempty"`
}

type GovernorshipCandidateRequest struct {
	StateName      string            `json:"state_name,omitempty"`
	StateID        int16             `json:"state_id"`
	TicketNum      int               `json:"ticket_num,omitempty"`
	PartyShortName string            `json:"party_short_name,omitempty"`
	PartyID        int16             `json:"party_id"`
	Candidate      CandidateProfile  `json:"candidate"`
	RunningMate    *CandidateProfile `json:"running_mate,omitempty"`
}

type SenateCandidateRequest struct {
	CandidateProfile
	SenatorialDistrictID int32 `json:"senatorial_district_id"`
}

type HouseOfRepsCandidateRequest struct {
	CandidateProfile
	FederalConstituencyID int32 `json:"federal_constituency_id"`
}

type StateAssemblyCandidateRequest struct {
	CandidateProfile
	StateConstituencyID int32 `json:"state_constituency_id"`
}

type candidateTicketMeta struct {
	electionID      int32
	electionGroupID int32
	candidateID     int64
	runningMateID   *int64
	partyID         int16
}

type electionTargetMeta struct {
	electionID      int32
	electionGroupID int32
}

type SeedPartyLeaderItem struct {
	PartyID          int16             `json:"party_id"`
	Order            int               `json:"order,omitempty"`
	PositionName     string            `json:"position_name"`
	PositionID       int32             `json:"position_id"`
	TypeOfAccount    string            `json:"type_of_account"`             // "new" or "existing"
	ExistingUsername string            `json:"existing_username,omitempty"` // used if type_of_account is "existing"
	User             *CandidateProfile `json:"user,omitempty"`              // profile to seed if type_of_account is "new"
}

type SyncCampaignGroupsRequest struct {
	ElectionGroupID int32   `json:"election_group_id"`
	PartyIDs        []int16 `json:"party_ids"`
}

type SyncCampaignGroupsResponse struct {
	GroupsProvisioned  int     `json:"groups_provisioned"`
	CandidatesEnrolled int     `json:"candidates_enrolled"`
	OfficialsEnrolled  int     `json:"officials_enrolled"`
	PartyIDs           []int16 `json:"party_ids"`
}

// SeedPartyAgentApplicationsRequest holds parameters for creating sample pending party agent applications.
type SeedPartyAgentApplicationsRequest struct {
	PartyID         int16  `json:"party_id"`
	StateID         int16  `json:"state_id"`
	Count           int    `json:"count"`
	ElectionGroupID int32  `json:"election_group_id,omitempty"`
	Role            string `json:"role,omitempty"`
}

// SeedPartyAgentApplicationsResponse represents the outcome of the agent application seeding.
type SeedPartyAgentApplicationsResponse struct {
	PartyID             int16  `json:"party_id"`
	ElectionGroupID     int32  `json:"election_group_id"`
	StateID             int16  `json:"state_id"`
	ApplicationsCreated int    `json:"applications_created"`
	TargetCount         int    `json:"target_count"`
	Role                string `json:"role"`
}

// SeedApprovedPartyAgentsRequest holds parameters for directly seeding approved/assigned party agents and supervisors.
type SeedApprovedPartyAgentsRequest struct {
	PartyID           int16   `json:"party_id"`
	StateIDs          []int16 `json:"state_ids,omitempty"`
	Count             int     `json:"count"`
	ElectionGroupID   int32   `json:"election_group_id,omitempty"`
	OnlyUnassignedPUs bool    `json:"only_unassigned_pus,omitempty"`
}

// SeedApprovedPartyAgentsResponse represents the outcome of directly seeding approved party agents and supervisors.
type SeedApprovedPartyAgentsResponse struct {
	PartyID             int16   `json:"party_id"`
	ElectionGroupID     int32   `json:"election_group_id"`
	StateIDs            []int16 `json:"state_ids"`
	AgentsAssigned      int     `json:"agents_assigned"`
	SupervisorsAssigned int     `json:"supervisors_assigned"`
	TargetCount         int     `json:"target_count"`
}

type seedGeoTarget struct {
	pollingUnitID *int32
	stateID       int16
	lgaID         *int32
	wardID        *int32
}
