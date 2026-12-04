package simulation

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

type ResolvedMediaFolderSummary struct {
	FolderID     int32  `json:"folder_id"`
	R2Prefix     string `json:"r2_prefix"`
	ScenarioSlug string `json:"scenario_slug"`
	ZoneSlug     string `json:"zone_slug"`
	MediaType    string `json:"media_type"`
	AssetCount   int    `json:"asset_count"`
}

type ResetUpdatesRequest struct {
	ElectionGroupID int32 `json:"election_group_id"`
	PartyID         int16 `json:"party_id"`
}

type ResetUpdatesResponse struct {
	DeletedIssues  int64 `json:"deleted_issues"`
	DeletedUpdates int64 `json:"deleted_updates"`
	DeletedRuns    int64 `json:"deleted_runs"`
	DurationMs     int64 `json:"duration_ms"`
}

const DefaultMediaRootPrefix = "election-demo"

type SimulationStatsRequest struct {
	ElectionGroupID int32 `json:"election_group_id"`
	PartyID         int16 `json:"party_id"`
}

type SimulationStatsResponse struct {
	AssignedAgents      int64                        `json:"assigned_agents"`
	AssignedSupervisors int64                        `json:"assigned_supervisors"`
	SimulatedUnits      int64                        `json:"simulated_units"`
	ExistingUpdates     int64                        `json:"existing_updates"`
	ScriptCounts        map[string]int               `json:"script_counts"`
	TotalMediaAssets    int                          `json:"total_media_assets"`
	MediaFolders        []ResolvedMediaFolderSummary `json:"media_folders"`
}

type RunFullDayDemoRequest struct {
	ElectionGroupID       int32 `json:"election_group_id"`
	PartyID               int16 `json:"party_id"`
	DisruptionRatePct     int   `json:"disruption_rate_pct"`
	RescuedSharePct       int   `json:"rescued_share_pct"`
	SupervisorIncidentPct int   `json:"supervisor_incident_pct"`
	ResetBeforeRun        bool  `json:"reset_before_run,omitempty"`
}

type RunFullDayDemoResponse struct {
	AgentsSimulated         int   `json:"agents_simulated"`
	SupervisorsSimulated    int   `json:"supervisors_simulated"`
	AgentGoodCount          int   `json:"agent_good_count"`
	AgentAbandonedCount     int   `json:"agent_abandoned_count"`
	AgentRescuedCount       int   `json:"agent_rescued_count"`
	SupervisorGoodCount     int   `json:"supervisor_good_count"`
	SupervisorIncidentCount int   `json:"supervisor_incident_count"`
	UpdatesCreated          int64 `json:"updates_created"`
	MediaAttached           int64 `json:"media_attached"`
	IssuesOpened            int64 `json:"issues_opened"`
	IssuesResolved          int64 `json:"issues_resolved"`
	ResetDeletedUpdates     int64 `json:"reset_deleted_updates"`
	DurationMs              int64 `json:"duration_ms"`
}

type RunFullDayDemoJobPayload struct {
	JobID   string                `json:"job_id"`
	Request RunFullDayDemoRequest `json:"request"`
}

type SimulationJobStatus struct {
	JobID                   string `json:"job_id"`
	ElectionGroupID         int32  `json:"election_group_id"`
	PartyID                 int16  `json:"party_id"`
	Status                  string `json:"status"` // "queued", "running", "completed", "failed"
	Phase                   string `json:"phase,omitempty"`
	TotalUnits              int    `json:"total_units"`
	UpdatesPlanned          int64  `json:"updates_planned"`
	UpdatesCreated          int64  `json:"updates_created"`
	MediaAttached           int64  `json:"media_attached"`
	IssuesOpened            int64  `json:"issues_opened"`
	IssuesResolved          int64  `json:"issues_resolved"`
	AgentsSimulated         int    `json:"agents_simulated"`
	SupervisorsSimulated    int    `json:"supervisors_simulated"`
	AgentGoodCount          int    `json:"agent_good_count"`
	AgentAbandonedCount     int    `json:"agent_abandoned_count"`
	AgentRescuedCount       int    `json:"agent_rescued_count"`
	SupervisorGoodCount     int    `json:"supervisor_good_count"`
	SupervisorIncidentCount int    `json:"supervisor_incident_count"`
	ResetDeletedUpdates     int64  `json:"reset_deleted_updates"`
	DurationMs              int64  `json:"duration_ms"`
	Error                   string `json:"error,omitempty"`
	StartedAt               string `json:"started_at,omitempty"`
	UpdatedAt               string `json:"updated_at"`
	CompletedAt             string `json:"completed_at,omitempty"`
}

type TestFolderIndexSample struct {
	ScenarioSlug string `json:"scenario_slug"`
	Matched      bool   `json:"matched"`
	FolderID     int32  `json:"folder_id,omitempty"`
	MediaType    string `json:"media_type,omitempty"`
	URL          string `json:"url,omitempty"`
}

type TestFolderIndexResponse struct {
	RootPrefix  string                       `json:"root_prefix"`
	ZoneSlug    string                       `json:"zone_slug"`
	FolderCount int                          `json:"folder_count"`
	TotalAssets int                          `json:"total_assets"`
	Folders     []ResolvedMediaFolderSummary `json:"folders"`
	SamplePicks []TestFolderIndexSample      `json:"sample_picks"`
}

const (
	ScriptKindAgentGood               = "agent_good"
	ScriptKindAgentDisruptedAbandoned = "agent_disrupted_abandoned"
	ScriptKindAgentDisruptedRescued   = "agent_disrupted_rescued"
	ScriptKindSupervisorGood          = "supervisor_good"
	ScriptKindSupervisorIncident      = "supervisor_incident"
)

// ScriptStep represents a single chronological update inside a full-day simulation script.
type ScriptStep struct {
	Step             int    `json:"step"`
	OffsetMin        int    `json:"offset_min"`
	StatusCategoryID int16  `json:"status_cat_id"`
	StatusSlug       string `json:"slug"`
	StatusOptionID   *int16 `json:"option_id,omitempty"`
	IssueCategoryID  *int16 `json:"issue_cat_id,omitempty"`
	IssueOptionID    *int16 `json:"issue_opt_id,omitempty"`
	IsEmergency      bool   `json:"is_emergency,omitempty"`
	HasMedia         bool   `json:"has_media,omitempty"`
	Title            string `json:"title"`
	Message          string `json:"message"`
}

// DayScript defines a full-day sequence of updates for a single agent or supervisor.
type DayScript struct {
	ID     int          `json:"id"`
	ForWho string       `json:"for_who"` // "agent" or "supervisor"
	Kind   string       `json:"kind"`
	Steps  []ScriptStep `json:"steps"`
}
