package simulation

import "time"

// StateZoneSlug maps a Nigerian c_states.id (from 20260418180438_insert_states.sql)
// to its canonical geopolitical zone folder slug.
// Note: We map directly from c_states.id rather than c_zones_nigeria because
// c_zones_nigeria has an off-by-1 shift on several states after Enugu.
func StateZoneSlug(stateID int16) string {
	switch stateID {
	case 1, 4, 11, 14, 17: // Abia, Anambra, Ebonyi, Enugu, Imo
		return "south-east"
	case 3, 6, 9, 10, 12, 33: // Akwa Ibom, Bayelsa, Cross River, Delta, Edo, Rivers
		return "south-south"
	case 13, 25, 28, 29, 30, 31: // Ekiti, Lagos, Ogun, Ondo, Osun, Oyo
		return "south-west"
	case 7, 15, 23, 24, 26, 27, 32: // Benue, FCT, Kogi, Kwara, Nasarawa, Niger, Plateau
		return "north-central"
	case 2, 5, 8, 16, 35, 36: // Adamawa, Bauchi, Borno, Gombe, Taraba, Yobe
		return "north-east"
	case 18, 19, 20, 21, 22, 34, 37: // Jigawa, Kaduna, Kano, Katsina, Kebbi, Sokoto, Zamfara
		return "north-west"
	default:
		return "general"
	}
}

// AllNigerianStateIDs lists all 36 states + FCT (c_states.id 1..37).
var AllNigerianStateIDs = []int16{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
	31, 32, 33, 34, 35, 36, 37,
}

type PreviewRequest struct {
	ElectionGroupID int32   `json:"election_group_id"`
	PartyID         *int16  `json:"party_id,omitempty"`
	StateIDs        []int16 `json:"state_ids,omitempty"`
	MaxPerState     int     `json:"max_per_state,omitempty"`
	MediaRootPrefix string  `json:"media_root_prefix,omitempty"`
}

type StateAssignmentCount struct {
	StateID             int16  `json:"state_id"`
	StateName           string `json:"state_name"`
	ZoneSlug            string `json:"zone_slug"`
	PollingAgents       int    `json:"polling_agents"`
	CappedPollingAgents int    `json:"capped_polling_agents"`
	WardSupervisors     int    `json:"ward_supervisors"`
	LgaSupervisors      int    `json:"lga_supervisors"`
	StateSupervisors    int    `json:"state_supervisors"`
}

type ResolvedMediaFolderSummary struct {
	FolderID     int32  `json:"folder_id"`
	R2Prefix     string `json:"r2_prefix"`
	ScenarioSlug string `json:"scenario_slug"`
	ZoneSlug     string `json:"zone_slug"`
	MediaType    string `json:"media_type"`
	AssetCount   int    `json:"asset_count"`
}

type PreviewResponse struct {
	ElectionGroupID       int32                        `json:"election_group_id"`
	AssignedPollingAgents int                          `json:"assigned_polling_agents"`
	CappedPollingAgents   int                          `json:"capped_polling_agents"`
	WardSupervisors       int                          `json:"ward_supervisors"`
	LgaSupervisors        int                          `json:"lga_supervisors"`
	StateSupervisors      int                          `json:"state_supervisors"`
	ExistingUpdatesCount  int                          `json:"existing_updates_count"`
	ExistingIssuesCount   int                          `json:"existing_issues_count"`
	TotalMediaAssets      int                          `json:"total_media_assets"`
	ByState               []StateAssignmentCount       `json:"by_state"`
	MediaFolders          []ResolvedMediaFolderSummary `json:"media_folders"`
}

type RunUpdatesWaveRequest struct {
	ElectionGroupID    int32      `json:"election_group_id"`
	PartyID            *int16     `json:"party_id,omitempty"`
	StateIDs           []int16    `json:"state_ids,omitempty"`
	MaxPerState        int        `json:"max_per_state,omitempty"`
	Limit              int        `json:"limit,omitempty"`
	Wave               string     `json:"wave"` // arrival, setup, active, issues_surge, counting, results_declared, collation, mixed
	IncludeAgents      *bool      `json:"include_agents,omitempty"`
	IncludeSupervisors *bool      `json:"include_supervisors,omitempty"`
	IssueRate          int        `json:"issue_rate"`        // 0..100
	EmergencyRate      int        `json:"emergency_rate"`    // 0..100
	MediaAttachRate    int        `json:"media_attach_rate"` // 0..100
	MediaRootPrefix    string     `json:"media_root_prefix,omitempty"`
	SimulatedTime      *time.Time `json:"simulated_time,omitempty"`
}

type RunUpdatesWaveResponse struct {
	Wave               string `json:"wave"`
	TargetAgents       int    `json:"target_agents"`
	TargetSupervisors  int    `json:"target_supervisors"`
	UpdatesCreated     int    `json:"updates_created"`
	MediaAttached      int    `json:"media_attached"`
	IssuesCreated      int    `json:"issues_created"`
	EmergenciesCreated int    `json:"emergencies_created"`
	DurationMs         int64  `json:"duration_ms"`
}

type ResetUpdatesRequest struct {
	ElectionGroupID int32   `json:"election_group_id"`
	PartyID         *int16  `json:"party_id,omitempty"`
	StateIDs        []int16 `json:"state_ids,omitempty"`
}

type ResetUpdatesResponse struct {
	DeletedIssues  int64 `json:"deleted_issues"`
	DeletedUpdates int64 `json:"deleted_updates"`
	DurationMs     int64 `json:"duration_ms"`
}
