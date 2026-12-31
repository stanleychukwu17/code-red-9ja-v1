package simulation

// StateZoneSlug maps a Nigerian c_states.id (from 20260418180438_insert_states.sql)
// to its regional media bucket ("north" or "south").
// Note: Mapped directly from c_states.id rather than c_zones_nigeria.
func StateZoneSlug(stateID int16) string {
	switch stateID {
	case 2, 5, 7, 8, 15, 16, 18, 19, 20, 21, 22, 23, 24, 26, 27, 32, 34, 35, 36, 37:
		// Adamawa, Bauchi, Benue, Borno, FCT, Gombe, Jigawa, Kaduna, Kano, Katsina,
		// Kebbi, Kogi, Kwara, Nasarawa, Niger, Plateau, Sokoto, Taraba, Yobe, Zamfara
		return "north"
	case 1, 3, 4, 6, 9, 10, 11, 12, 13, 14, 17, 25, 28, 29, 30, 31, 33:
		// Abia, Akwa Ibom, Anambra, Bayelsa, Cross River, Delta, Ebonyi, Edo, Ekiti,
		// Enugu, Imo, Lagos, Ogun, Ondo, Osun, Oyo, Rivers
		return "south"
	default:
		return "north"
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

// ResultsSimulationStatsRequest queries assigned PUs, existing simulated results, and results media counts.
type ResultsSimulationStatsRequest struct {
	ElectionGroupID int32   `json:"election_group_id"`
	ElectionID      int32   `json:"election_id"`
	PartyID         int16   `json:"party_id"`
	StateIDs        []int16 `json:"state_ids,omitempty"`
}

type ResultsSimulationStatsResponse struct {
	AssignedAgents       int64 `json:"assigned_agents"`
	ExistingAgentResults int64 `json:"existing_agent_results"`
	ExistingFinalResults int64 `json:"existing_final_results"`
	ExistingInecResults  int64 `json:"existing_inec_results"`
	ResultsImagesCount   int   `json:"results_images_count"`
	ResultsVideosCount   int   `json:"results_videos_count"`
}

// ResultsSimulationMixPercentages configures how simulated polling units are split across outcomes.
type ResultsSimulationMixPercentages struct {
	CleanMatchPct   int `json:"clean_match_pct"`   // Agent + Final + INEC all match
	InecMismatchPct int `json:"inec_mismatch_pct"` // Agent differs from INEC
	AgentFlaggedPct int `json:"agent_flagged_pct"` // Agent upload flagged/disputed
	InecFlaggedPct  int `json:"inec_flagged_pct"`  // INEC upload flagged/disputed
	OverVotingPct   int `json:"over_voting_pct"`   // INEC votes_cast > accredited or unsigned
	CancelledPct    int `json:"cancelled_pct"`     // Disrupted / cancelled PU
	InecMissingPct  int `json:"inec_missing_pct"`  // Agent uploaded, INEC missing
	AgentMissingPct int `json:"agent_missing_pct"` // Agent missing (not uploaded)
}

type RunResultsSimulationRequest struct {
	ElectionGroupID int32                           `json:"election_group_id"`
	ElectionID      int32                           `json:"election_id"`
	PartyID         int16                           `json:"party_id"`
	StateIDs        []int16                         `json:"state_ids,omitempty"`
	MaxPUsPerState  int                             `json:"max_pus_per_state,omitempty"`
	Mix             ResultsSimulationMixPercentages `json:"mix"`
}

type RunResultsSimulationResponse struct {
	TotalUnitsProcessed   int64  `json:"total_units_processed"`
	CleanMatchCount       int    `json:"clean_match_count"`
	InecMismatchCount     int    `json:"inec_mismatch_count"`
	AgentFlaggedCount     int    `json:"agent_flagged_count"`
	InecFlaggedCount      int    `json:"inec_flagged_count"`
	OverVotingCount       int    `json:"over_voting_count"`
	CancelledCount        int    `json:"cancelled_count"`
	InecMissingCount      int    `json:"inec_missing_count"`
	AgentMissingCount     int    `json:"agent_missing_count"`
	StatesWith25Pct       int    `json:"states_with_25_pct"`
	LGAsWith25Pct         int    `json:"lgas_with_25_pct"`
	WinningPartyShortName string `json:"winning_party_short_name"`
	DurationMs            int64  `json:"duration_ms"`
}

type ResetResultsSimulationRequest struct {
	ElectionID int32   `json:"election_id"`
	PartyID    int16   `json:"party_id"`
	StateIDs   []int16 `json:"state_ids,omitempty"`
}

type ResetResultsSimulationResponse struct {
	DeletedAgentResults     int64 `json:"deleted_agent_results"`
	DeletedFinalResults     int64 `json:"deleted_final_results"`
	DeletedInecResults      int64 `json:"deleted_inec_results"`
	DeletedCollationResults int64 `json:"deleted_collation_results"`
	DeletedDirtyQueue       int64 `json:"deleted_dirty_queue"`
	DeletedGrabberLogs      int64 `json:"deleted_grabber_logs"`
}

type RebuildRollupsRequest struct {
	ElectionGroupID int32 `json:"election_group_id"`
	ElectionID      int32 `json:"election_id"`
	PartyID         int16 `json:"party_id"`
}

type RebuildRollupsResponse struct {
	ElectionID int32 `json:"election_id"`
	PartyID    int16 `json:"party_id"`
	DurationMs int64 `json:"duration_ms"`
}

type ResetAgentsResponse struct {
	DeletedAssignments      int64 `json:"deleted_assignments"`
	DeletedWardSupervisors  int64 `json:"deleted_ward_supervisors"`
	DeletedLGASupervisors   int64 `json:"deleted_lga_supervisors"`
	DeletedStateSupervisors int64 `json:"deleted_state_supervisors"`
	DurationMs              int64 `json:"duration_ms"`
}

type TruncateAllResultsResponse struct {
	TablesTruncated int   `json:"tables_truncated"`
	DurationMs      int64 `json:"duration_ms"`
}
