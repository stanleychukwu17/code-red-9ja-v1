package simulation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"
	"unicode/utf8"

	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	simulationLockTTL   = 25 * time.Minute
	simulationStatusTTL = 24 * time.Hour
)

var ErrSimulationAlreadyRunning = errors.New("a simulation demo is already running for this election group and party")

type Service struct {
	pool     *pgxpool.Pool
	queries  queries.Querier
	rdb      *redis.Client
	vacuumMu sync.Mutex
}

func NewService(pool *pgxpool.Pool, rdb *redis.Client) *Service {
	return &Service{
		pool:    pool,
		queries: queries.New(pool),
		rdb:     rdb,
	}
}

// simulationLockKey builds the Redis key used to prevent concurrent simulation runs for a given election group and party.
func simulationLockKey(egID int32, partyID int16) string {
	return fmt.Sprintf("%s%d:party:%d", db.RedisSimulationRunLockPrefix, egID, partyID)
}

// simulationStatusKey builds the Redis key where the latest SimulationJobStatus JSON is stored.
func simulationStatusKey(egID int32, partyID int16) string {
	return fmt.Sprintf("%s%d:party:%d", db.RedisSimulationRunStatusPrefix, egID, partyID)
}

// isJobLocked reports whether a simulation run lock currently exists in Redis for the given scope.
func (s *Service) isJobLocked(ctx context.Context, egID int32, partyID int16) bool {
	n, err := s.rdb.Exists(ctx, simulationLockKey(egID, partyID)).Result()
	return err == nil && n > 0
}

// releaseJobLock deletes the Redis simulation run lock for the given election group and party.
func (s *Service) releaseJobLock(ctx context.Context, egID int32, partyID int16) {
	_ = s.rdb.Del(ctx, simulationLockKey(egID, partyID)).Err()
}

// writeJobStatus updates UpdatedAt and persists the serialized SimulationJobStatus to Redis with a TTL.
func (s *Service) writeJobStatus(ctx context.Context, st *SimulationJobStatus) {
	st.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(st)
	if err != nil {
		return
	}

	_ = s.rdb.Set(ctx, simulationStatusKey(st.ElectionGroupID, st.PartyID), raw, simulationStatusTTL).Err()
}

// GetJobStatus returns the latest queued/running/completed/failed simulation job status from Redis.
func (s *Service) GetJobStatus(ctx context.Context, electionGroupID int32, partyID int16) (*SimulationJobStatus, error) {
	if electionGroupID <= 0 || partyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}
	raw, err := s.rdb.Get(ctx, simulationStatusKey(electionGroupID, partyID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read simulation job status: %w", err)
	}
	var st SimulationJobStatus
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, fmt.Errorf("decode simulation job status: %w", err)
	}
	return &st, nil
}

// QueueFullDayDemo acquires a per-scope lock, writes initial queued status, and dispatches the Asynq job.
func (s *Service) QueueFullDayDemo(
	ctx context.Context,
	req RunFullDayDemoRequest,
	enqueue func(context.Context, RunFullDayDemoJobPayload) error,
) (*SimulationJobStatus, error) {
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}
	if enqueue == nil {
		return nil, errors.New("task enqueue callback is required")
	}

	// Make a unique job ID and lock Redis so two demos don't run at the same time
	jobID := fmt.Sprintf("sim-%d-%d-%d", req.ElectionGroupID, req.PartyID, time.Now().UnixMilli())
	err := s.rdb.SetArgs(ctx, simulationLockKey(req.ElectionGroupID, req.PartyID), jobID, redis.SetArgs{
		Mode: "NX",
		TTL:  simulationLockTTL,
	}).Err()
	if errors.Is(err, redis.Nil) {
		return nil, ErrSimulationAlreadyRunning
	}
	if err != nil {
		return nil, fmt.Errorf("acquire simulation lock: %w", err)
	}

	// Build the starting "queued" status for this job
	nowStr := time.Now().UTC().Format(time.RFC3339)
	status := &SimulationJobStatus{
		JobID:           jobID,
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
		Status:          "queued",
		Phase:           "queued",
		UpdatedAt:       nowStr,
	}
	// Save the status in Redis so the UI can check it
	s.writeJobStatus(ctx, status)

	if err := enqueue(ctx, RunFullDayDemoJobPayload{
		JobID:   jobID,
		Request: req,
	}); err != nil {
		s.releaseJobLock(context.Background(), req.ElectionGroupID, req.PartyID)
		status.Status = "failed"
		status.Phase = "failed"
		status.Error = err.Error()
		status.CompletedAt = time.Now().UTC().Format(time.RFC3339)
		s.writeJobStatus(context.Background(), status)
		return nil, fmt.Errorf("enqueue simulation job: %w", err)
	}

	return status, nil
}

// ResetUpdates removes simulated/recorded updates and issues for the specified scope.
// CRITICAL: Deletes polling_unit_with_issues_main BEFORE polling_unit_updates because
// polling_unit_with_issues_main.update_id references polling_unit_updates(id) ON DELETE RESTRICT.
func (s *Service) ResetUpdates(ctx context.Context, req ResetUpdatesRequest) (*ResetUpdatesResponse, error) {
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}
	if req.PartyID <= 0 {
		return nil, errors.New("party_id is required")
	}
	if s.isJobLocked(ctx, req.ElectionGroupID, req.PartyID) {
		return nil, ErrSimulationAlreadyRunning
	}

	res, err := s.resetUpdatesTx(ctx, req)
	if err != nil {
		return nil, err
	}

	_ = s.rdb.Del(ctx, simulationStatusKey(req.ElectionGroupID, req.PartyID)).Err()

	if res.DeletedUpdates > 0 {
		s.vacuumTablesAsync(updatesResetTables)
	}

	return res, nil
}

var (
	updatesResetTables = []string{
		"polling_unit_updates",
		"polling_unit_update_media",
		"polling_unit_with_issues_main",
		"polling_unit_with_issues_each",
		"simulation_script_runs",
	}
)

// vacuumTablesAsync runs VACUUM ANALYZE in the background without blocking HTTP callers.
func (s *Service) vacuumTablesAsync(tables []string) {
	go func() {
		vacCtx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		s.vacuumTables(vacCtx, tables)
	}()
}

// vacuumTables runs VACUUM ANALYZE sequentially with a dedicated timeout and connection per table
// so a slow table cannot close the connection and skip the remaining tables. Parallel maintenance
// workers are disabled to avoid Docker's 64MB /dev/shm limit.
func (s *Service) vacuumTables(ctx context.Context, tables []string) {
	// Serialize vacuum passes so back-to-back resets do not compete on the same tables.
	s.vacuumMu.Lock()
	defer s.vacuumMu.Unlock()

	for _, tbl := range tables {
		if ctx.Err() != nil {
			slog.Warn("simulation vacuum analyze stopped: parent context done", "remaining_from", tbl, "err", ctx.Err())
			return
		}
		if err := s.vacuumSingleTable(ctx, tbl); err != nil {
			slog.Warn("simulation vacuum analyze skipped or failed", "table", tbl, "err", err)
		}
	}
}

func (s *Service) vacuumSingleTable(parentCtx context.Context, table string) error {
	tableCtx, cancel := context.WithTimeout(parentCtx, 3*time.Minute)
	defer cancel()

	conn, err := s.pool.Acquire(tableCtx)
	if err != nil {
		return fmt.Errorf("acquire conn: %w", err)
	}
	defer conn.Release()

	_, _ = conn.Exec(tableCtx, "SET max_parallel_maintenance_workers = 0")
	if _, err := conn.Exec(tableCtx, "VACUUM ANALYZE "+table); err != nil {
		return err
	}
	return nil
}

func (s *Service) resetUpdatesTx(ctx context.Context, req ResetUpdatesRequest) (*ResetUpdatesResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}
	if req.PartyID <= 0 {
		return nil, errors.New("party_id is required")
	}

	// PartyID is required above, so partyFilter always scopes queries to a single party
	partyFilter := req.PartyID

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin reset tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Delete from polling_unit_with_issues_main first (ON DELETE RESTRICT on update_id)
	delIssuesTag, err := tx.Exec(ctx, `
		DELETE FROM polling_unit_with_issues_main
		WHERE election_group_id = $1
		  AND party_id = $2
	`, req.ElectionGroupID, partyFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete issues_main: %w", err)
	}

	// 2. Delete polling_unit_updates (cascades polling_unit_update_media & polling_unit_with_issues_each)
	delUpdatesTag, err := tx.Exec(ctx, `
		DELETE FROM polling_unit_updates
		WHERE election_group_id = $1
		  AND party_id = $2
	`, req.ElectionGroupID, partyFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete polling_unit_updates: %w", err)
	}

	// 3. Clear script playback tracking rows for the reset scope
	delRunsTag, err := tx.Exec(ctx, `
		DELETE FROM simulation_script_runs
		WHERE election_group_id = $1
		  AND party_id = $2
	`, req.ElectionGroupID, partyFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete simulation_script_runs: %w", err)
	}

	// 4. Reset tracking timestamps on matching polling_unit_assignments & supervisor tables
	if _, err := tx.Exec(ctx, `
		UPDATE polling_unit_assignments
		SET arrived_at = NULL,
		    election_started_at = NULL,
		    election_ended_at = NULL,
		    completed_at = NULL,
		    last_update_at = NULL
		WHERE election_group_id = $1
		  AND party_id = $2
	`, req.ElectionGroupID, partyFilter); err != nil {
		return nil, fmt.Errorf("failed to reset polling_unit_assignments timestamps: %w", err)
	}

	for _, tbl := range []string{"ward_election_supervisors", "lga_election_supervisors", "state_election_supervisors"} {
		q := fmt.Sprintf(`
			UPDATE %s
			SET arrived_at = NULL,
			    completed_at = NULL
			WHERE election_group_id = $1
			  AND party_id = $2
		`, tbl)
		if _, err := tx.Exec(ctx, q, req.ElectionGroupID, partyFilter); err != nil {
			return nil, fmt.Errorf("failed to reset %s timestamps: %w", tbl, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit reset tx: %w", err)
	}

	return &ResetUpdatesResponse{
		DeletedIssues:  delIssuesTag.RowsAffected(),
		DeletedUpdates: delUpdatesTag.RowsAffected(),
		DeletedRuns:    delRunsTag.RowsAffected(),
		DurationMs:     time.Since(started).Milliseconds(),
	}, nil
}

// ResetAgentsAndSupervisors deletes all polling unit agents, supervisors, and dependent updates/issues,
// and resets their primary key sequences to 1 (without wiping election_results).
func (s *Service) ResetAgentsAndSupervisors(ctx context.Context) (*ResetAgentsResponse, error) {
	started := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin reset agents tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Clear dependent update/issue tables first (issues_main has ON DELETE RESTRICT on polling_unit_updates)
	for _, tbl := range []string{"polling_unit_with_issues_main", "polling_unit_updates", "simulation_script_runs", "party_agent_applications"} {
		if _, err := tx.Exec(ctx, "DELETE FROM "+tbl); err != nil {
			return nil, fmt.Errorf("failed clearing %s: %w", tbl, err)
		}
	}

	delPU, err := tx.Exec(ctx, "DELETE FROM polling_unit_assignments")
	if err != nil {
		return nil, fmt.Errorf("failed deleting polling_unit_assignments: %w", err)
	}
	delWard, err := tx.Exec(ctx, "DELETE FROM ward_election_supervisors")
	if err != nil {
		return nil, fmt.Errorf("failed deleting ward_election_supervisors: %w", err)
	}
	delLGA, err := tx.Exec(ctx, "DELETE FROM lga_election_supervisors")
	if err != nil {
		return nil, fmt.Errorf("failed deleting lga_election_supervisors: %w", err)
	}
	delState, err := tx.Exec(ctx, "DELETE FROM state_election_supervisors")
	if err != nil {
		return nil, fmt.Errorf("failed deleting state_election_supervisors: %w", err)
	}

	// Reset identity sequences back to 1 so IDs start fresh like TRUNCATE ... RESTART IDENTITY
	for _, tbl := range []string{
		"polling_unit_assignments",
		"ward_election_supervisors",
		"lga_election_supervisors",
		"state_election_supervisors",
		"polling_unit_updates",
		"polling_unit_with_issues_main",
		"simulation_script_runs",
		"party_agent_applications",
	} {
		if _, err := tx.Exec(ctx, "SELECT setval(pg_get_serial_sequence($1, 'id'), 1, false)", tbl); err != nil {
			return nil, fmt.Errorf("failed resetting sequence for %s: %w", tbl, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit reset agents tx: %w", err)
	}

	if delPU.RowsAffected() > 0 || delWard.RowsAffected() > 0 || delLGA.RowsAffected() > 0 || delState.RowsAffected() > 0 {
		s.vacuumTablesAsync([]string{
			"polling_unit_assignments",
			"ward_election_supervisors",
			"lga_election_supervisors",
			"state_election_supervisors",
			"party_agent_applications",
			"polling_unit_updates",
			"polling_unit_with_issues_main",
			"simulation_script_runs",
		})
	}

	return &ResetAgentsResponse{
		DeletedAssignments:      delPU.RowsAffected(),
		DeletedWardSupervisors:  delWard.RowsAffected(),
		DeletedLGASupervisors:   delLGA.RowsAffected(),
		DeletedStateSupervisors: delState.RowsAffected(),
		DurationMs:              time.Since(started).Milliseconds(),
	}, nil
}

// GetStats returns assigned participant counts, existing simulated updates, and resolved media counts.
func (s *Service) GetStats(ctx context.Context, req SimulationStatsRequest) (*SimulationStatsResponse, error) {
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}

	scriptsStore, err := LoadScriptStore()
	if err != nil {
		return nil, fmt.Errorf("load simulation script store: %w", err)
	}

	// Load the demo images and videos grouped by folder
	mediaIdx, err := LoadFolderIndex(ctx, s.queries, DefaultMediaRootPrefix)
	if err != nil {
		return nil, err
	}

	stats, err := s.queries.GetSimulationScopeStats(ctx, queries.GetSimulationScopeStatsParams{
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
	})
	if err != nil {
		return nil, fmt.Errorf("query simulation scope stats: %w", err)
	}

	return &SimulationStatsResponse{
		AssignedAgents:      stats.AssignedAgents,
		AssignedSupervisors: int64(stats.AssignedSupervisors),
		SimulatedUnits:      stats.SimulatedUnits,
		ExistingUpdates:     stats.ExistingUpdates,
		ScriptCounts:        scriptsStore.CountByKind(),
		TotalMediaAssets:    mediaIdx.TotalAssets(),
		MediaFolders:        mediaIdx.Summaries(),
	}, nil
}

// RunFullDayDemo replays full-day 07:30-17:30 scripted updates for assigned agents and supervisors.
func (s *Service) RunFullDayDemo(ctx context.Context, req RunFullDayDemoRequest, jobID string) (*RunFullDayDemoResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}

	// Always unlock Redis when this job finishes or fails
	defer s.releaseJobLock(context.Background(), req.ElectionGroupID, req.PartyID)

	// Set the job status to "running"
	jobStatus := &SimulationJobStatus{
		JobID:           jobID,
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
		Status:          "running",
		Phase:           "starting",
		StartedAt:       started.UTC().Format(time.RFC3339),
	}
	s.writeJobStatus(ctx, jobStatus)

	// Helper to mark the job as failed in Redis and return the error
	failJob := func(err error) (*RunFullDayDemoResponse, error) {
		jobStatus.Status = "failed"
		jobStatus.Phase = "failed"
		jobStatus.Error = err.Error()
		jobStatus.DurationMs = time.Since(started).Milliseconds()
		jobStatus.CompletedAt = time.Now().UTC().Format(time.RFC3339)
		s.writeJobStatus(context.Background(), jobStatus)
		return nil, err
	}

	// Optionally clear existing updates/issues for this scope before replaying the demo
	var resetDeletedUpdates int64
	if req.ResetBeforeRun {
		jobStatus.Phase = "resetting"
		s.writeJobStatus(ctx, jobStatus)

		resetRes, err := s.resetUpdatesTx(ctx, ResetUpdatesRequest{
			ElectionGroupID: req.ElectionGroupID,
			PartyID:         req.PartyID,
		})
		if err != nil {
			return failJob(fmt.Errorf("reset scope before simulation: %w", err))
		}
		resetDeletedUpdates = resetRes.DeletedUpdates
		jobStatus.ResetDeletedUpdates = resetDeletedUpdates
		if resetDeletedUpdates > 0 {
			s.vacuumTables(ctx, updatesResetTables)
		}
	}

	// update the job_status to loading
	jobStatus.Phase = "loading_scope"
	s.writeJobStatus(ctx, jobStatus)

	// Load pre-generated DayScript cohorts and R2 media index
	scriptsStore, err := LoadScriptStore()
	if err != nil {
		return failJob(fmt.Errorf("load script store: %w", err))
	}

	// Load the demo images and videos grouped by folder
	mediaIdx, err := LoadFolderIndex(ctx, s.queries, DefaultMediaRootPrefix)
	if err != nil {
		return failJob(err)
	}

	baseClock := todayDemoStartClock()

	randomizer := rand.New(rand.NewSource(time.Now().UnixNano()))
	disruptionPercent := clampPercent(req.DisruptionRatePct)
	rescuedPercent := clampPercent(req.RescuedSharePct)
	supervisorIncidentPercent := clampPercent(req.SupervisorIncidentPct)

	resp := &RunFullDayDemoResponse{
		ResetDeletedUpdates: resetDeletedUpdates,
	}

	// Load all polling agents assigned to this election and party
	agents, err := s.queries.ListSimulationAgentsByScope(ctx, queries.ListSimulationAgentsByScopeParams{
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
	})
	if err != nil {
		return failJob(fmt.Errorf("list simulation agents: %w", err))
	}

	// Load all supervisors assigned to this election and party
	sups, err := s.queries.ListSimulationSupervisorsByScope(ctx, queries.ListSimulationSupervisorsByScopeParams{
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
	})
	if err != nil {
		return failJob(fmt.Errorf("list simulation supervisors: %w", err))
	}

	// Tell Redis we are now building the demo updates
	jobStatus.Phase = "planning"
	s.writeJobStatus(ctx, jobStatus)

	// Pre-allocate combined slices (~9 steps per agent, ~6 per supervisor) to avoid repeated reallocations
	allUpdates := make([]preparedUpdate, 0, len(agents)*9+len(sups)*6)
	allRuns := make([]scriptRunRecord, 0, len(agents)+len(sups))

	// Generate chronological full-day updates, script run records, and milestones for polling unit agents
	agentUpdates, agentRuns, agentMilestones := buildAgentPlans(buildAgentPlansParams{
		randomizer:        randomizer,
		agents:            agents,
		scriptsStore:      scriptsStore,
		mediaIdx:          mediaIdx,
		baseClock:         baseClock,
		disruptionPercent: disruptionPercent,
		rescuedPercent:    rescuedPercent,
		resp:              resp,
	})
	allUpdates = append(allUpdates, agentUpdates...)
	allRuns = append(allRuns, agentRuns...)

	supUpdates, supRuns, supMilestones := buildSupervisorPlans(
		randomizer, sups, scriptsStore, mediaIdx, baseClock, supervisorIncidentPercent, resp,
	)
	allUpdates = append(allUpdates, supUpdates...)
	allRuns = append(allRuns, supRuns...)

	jobStatus.AgentsSimulated = resp.AgentsSimulated
	jobStatus.SupervisorsSimulated = resp.SupervisorsSimulated
	jobStatus.TotalUnits = resp.AgentsSimulated + resp.SupervisorsSimulated
	jobStatus.AgentGoodCount = resp.AgentGoodCount
	jobStatus.AgentAbandonedCount = resp.AgentAbandonedCount
	jobStatus.AgentRescuedCount = resp.AgentRescuedCount
	jobStatus.SupervisorGoodCount = resp.SupervisorGoodCount
	jobStatus.SupervisorIncidentCount = resp.SupervisorIncidentCount
	jobStatus.UpdatesPlanned = int64(len(allUpdates))
	jobStatus.Phase = "persisting"
	s.writeJobStatus(ctx, jobStatus)

	if len(allUpdates) > 0 {
		lastProgressWrite := time.Now()
		persisted, err := persistPlayback(ctx, s.pool, allUpdates, allRuns, agentMilestones, supMilestones, func(progress persistResult) {
			jobStatus.UpdatesCreated = progress.UpdatesCreated
			jobStatus.MediaAttached = progress.MediaAttached
			jobStatus.IssuesOpened = progress.IssuesOpened
			jobStatus.IssuesResolved = progress.IssuesResolved
			if time.Since(lastProgressWrite) >= 400*time.Millisecond {
				s.writeJobStatus(ctx, jobStatus)
				lastProgressWrite = time.Now()
			}
		})
		if err != nil {
			return failJob(err)
		}
		resp.UpdatesCreated = persisted.UpdatesCreated
		resp.MediaAttached = persisted.MediaAttached
		resp.IssuesOpened = persisted.IssuesOpened
		resp.IssuesResolved = persisted.IssuesResolved
	}

	resp.DurationMs = time.Since(started).Milliseconds()

	jobStatus.Status = "completed"
	jobStatus.Phase = "completed"
	jobStatus.UpdatesCreated = resp.UpdatesCreated
	jobStatus.MediaAttached = resp.MediaAttached
	jobStatus.IssuesOpened = resp.IssuesOpened
	jobStatus.IssuesResolved = resp.IssuesResolved
	jobStatus.DurationMs = resp.DurationMs
	jobStatus.CompletedAt = time.Now().UTC().Format(time.RFC3339)
	s.writeJobStatus(context.Background(), jobStatus)

	return resp, nil
}

func todayDemoStartClock() time.Time {
	watLoc := time.FixedZone("WAT", 3600)
	now := time.Now().In(watLoc)
	return time.Date(now.Year(), now.Month(), now.Day(), 7, 30, 0, 0, watLoc)
}

type buildAgentPlansParams struct {
	randomizer        *rand.Rand
	agents            []queries.ListSimulationAgentsByScopeRow
	scriptsStore      *ScriptStore
	mediaIdx          *FolderMediaIndex
	baseClock         time.Time
	disruptionPercent int
	rescuedPercent    int
	resp              *RunFullDayDemoResponse
}

// buildAgentPlans assigns story types and scripts to each polling agent and expands their timelines into updates, script runs, and milestones.
func buildAgentPlans(params buildAgentPlansParams) ([]preparedUpdate, []scriptRunRecord, []agentMilestoneRecord) {
	updates := make([]preparedUpdate, 0, len(params.agents)*8)
	runs := make([]scriptRunRecord, 0, len(params.agents))
	milestones := make([]agentMilestoneRecord, 0, len(params.agents))

	// Pick and shuffle each agent's story type (good, rescued, or abandoned) to match the exact percentages
	agentStories := buildShuffledAgentStoryTypes(params.randomizer, len(params.agents), params.disruptionPercent, params.rescuedPercent)

	// Assign a script to each polling agent, track its run and milestones, and expand its steps into updates
	for i := range params.agents {
		agent := &params.agents[i]
		storyType := agentStories[i]

		// Pick a random pre-written story script matching this agent's assigned storyType
		agentStory, ok := params.scriptsStore.PickKind(params.randomizer, storyType)
		if !ok || len(agentStory.Steps) == 0 {
			continue
		}

		// Increment simulated agent total and per-story-type breakdown counters for the job summary
		params.resp.AgentsSimulated++
		switch storyType {
		case ScriptKindAgentGood:
			params.resp.AgentGoodCount++
		case ScriptKindAgentDisruptedRescued:
			params.resp.AgentRescuedCount++
		case ScriptKindAgentDisruptedAbandoned:
			params.resp.AgentAbandonedCount++
		}

		// Extract local geographic/constituency IDs and geopolitical zone slug for updates and media lookup
		assignID := agent.AssignmentID
		puID := agent.PollingUnitID
		lgaID := agent.LgaID
		wardID := agent.WardID
		senDistID := utils.PtrFromPgInt4(agent.SenatorialDistrictID)
		fedConstID := utils.PtrFromPgInt4(agent.FederalConstituencyID)
		stateConstID := utils.PtrFromPgInt4(agent.StateConstituencyID)
		zoneSlug := StateZoneSlug(agent.StateID)

		// Record this agent's completed script assignment for simulation_script_runs tracking
		runs = append(runs, scriptRunRecord{
			ElectionGroupID: agent.ElectionGroupID,
			PartyID:         agent.PartyID,
			RoleType:        "polling_agent",
			AssignmentID:    &assignID,
			UserID:          agent.UserID,
			StateID:         agent.StateID,
			PollingUnitID:   &puID,
			ScriptID:        int32(agentStory.ID),
			StoryType:       agentStory.Kind,
			CurrentStep:     int32(len(agentStory.Steps)),
			TotalSteps:      int32(len(agentStory.Steps)),
		})

		// Track this agent's assignment milestone timestamps, open-issue state, and previous step time for strict ordering
		milestone := agentMilestoneRecord{AssignmentID: agent.AssignmentID}
		hasOpenIssue := false
		var prevTimestamp time.Time

		// Expand each script step into a chronological update with media, issue transitions, GPS, and milestones
		for _, storyStep := range agentStory.Steps {
			stepTime := stepTimestamp(params.randomizer, params.baseClock, storyStep.OffsetMin, prevTimestamp)
			prevTimestamp = stepTime

			mediaAssets := pickStepMedia(params.randomizer, params.mediaIdx, storyStep.HasMedia, storyStep.StatusSlug, zoneSlug)

			var optID *int16
			if storyStep.StatusOptionID != nil {
				v := *storyStep.StatusOptionID
				optID = &v
			}
			var issueCatID, issueOptID *int16
			if storyStep.IssueCategoryID != nil && storyStep.IssueOptionID != nil {
				c := *storyStep.IssueCategoryID
				o := *storyStep.IssueOptionID
				issueCatID = &c
				issueOptID = &o
				hasOpenIssue = true
			}

			resolveNow := false
			resolutionNote := ""
			if hasOpenIssue && (storyStep.StatusCategoryID == 4 && storyType == ScriptKindAgentDisruptedRescued || storyStep.StatusCategoryID == 6) {
				resolveNow = true
				hasOpenIssue = false
				if storyType == ScriptKindAgentDisruptedRescued {
					resolutionNote = "Unit stabilized after Ward Supervisor and task force intervention"
				} else {
					resolutionNote = "Issue resolved before conclusion of polling"
				}
			}

			title := truncateUTF8(RenderScriptText(storyStep.Title, agent.PuCode, agent.PuName, agent.WardName, agent.LgaName, agent.StateName, "", "", ""), 255)
			msg := RenderScriptText(storyStep.Message, agent.PuCode, agent.PuName, agent.WardName, agent.LgaName, agent.StateName, "", "", "")

			lat := jitterCoord(params.randomizer, agent.Latitude)
			lng := jitterCoord(params.randomizer, agent.Longitude)
			var acc *float64
			if lat != nil && lng != nil {
				v := 8.0 + params.randomizer.Float64()*14.0
				acc = &v
			}

			stepTimeCopy := stepTime
			switch storyStep.StatusCategoryID {
			case 1:
				if milestone.ArrivedAt == nil {
					milestone.ArrivedAt = &stepTimeCopy
				}
			case 3:
				if milestone.ElectionStartedAt == nil {
					milestone.ElectionStartedAt = &stepTimeCopy
				}
			case 6:
				if milestone.ElectionEndedAt == nil {
					milestone.ElectionEndedAt = &stepTimeCopy
				}
			case 8:
				if milestone.CompletedAt == nil {
					milestone.CompletedAt = &stepTimeCopy
				}
			}
			milestone.LastUpdateAt = &stepTimeCopy

			updates = append(updates, preparedUpdate{
				AssignmentID:                &assignID,
				ElectionGroupID:             agent.ElectionGroupID,
				PartyID:                     agent.PartyID,
				RoleType:                    "polling_agent",
				UserID:                      agent.UserID,
				StateID:                     agent.StateID,
				LgaID:                       &lgaID,
				WardID:                      &wardID,
				SenatorialDistrictID:        senDistID,
				FederalConstituencyID:       fedConstID,
				StateAssemblyConstituencyID: stateConstID,
				PollingUnitID:               &puID,
				StatusCategoryID:            storyStep.StatusCategoryID,
				StatusOptionID:              optID,
				HasIssues:                   issueOptID != nil,
				IsEmergency:                 storyStep.IsEmergency,
				IssueCategoryID:             issueCatID,
				IssueOptionID:               issueOptID,
				ResolvePriorIssues:          resolveNow,
				ResolutionNote:              resolutionNote,
				Title:                       title,
				Message:                     msg,
				Media:                       mediaAssets,
				Latitude:                    lat,
				Longitude:                   lng,
				AccuracyMeters:              acc,
				CreatedAt:                   stepTime,
			})
		}

		milestones = append(milestones, milestone)
	}

	return updates, runs, milestones
}

func buildSupervisorPlans(
	rng *rand.Rand,
	sups []queries.ListSimulationSupervisorsByScopeRow,
	scriptsStore *ScriptStore,
	mediaIdx *FolderMediaIndex,
	baseClock time.Time,
	supIncidentPct int,
	resp *RunFullDayDemoResponse,
) ([]preparedUpdate, []scriptRunRecord, []supervisorMilestoneRecord) {
	updates := make([]preparedUpdate, 0, len(sups)*5)
	runs := make([]scriptRunRecord, 0, len(sups))
	milestones := make([]supervisorMilestoneRecord, 0, len(sups))

	supStoryTypes := buildShuffledSupervisoryStoryTypes(rng, len(sups), supIncidentPct)

	for i := range sups {
		sup := &sups[i]
		kind := supStoryTypes[i]

		script, ok := scriptsStore.PickKind(rng, kind)
		if !ok || len(script.Steps) == 0 {
			continue
		}

		resp.SupervisorsSimulated++
		if kind == ScriptKindSupervisorGood {
			resp.SupervisorGoodCount++
		} else {
			resp.SupervisorIncidentCount++
		}

		lgaID := utils.PtrFromPositive(sup.LgaID)
		wardID := utils.PtrFromPositive(sup.WardID)
		senDistID := utils.PtrFromPgInt4(sup.SenatorialDistrictID)
		fedConstID := utils.PtrFromPgInt4(sup.FederalConstituencyID)
		stateConstID := utils.PtrFromPgInt4(sup.StateConstituencyID)
		zoneSlug := StateZoneSlug(sup.StateID)

		// Record this supervisor's completed script assignment for simulation_script_runs tracking
		runs = append(runs, scriptRunRecord{
			ElectionGroupID: sup.ElectionGroupID,
			PartyID:         sup.PartyID,
			RoleType:        sup.RoleType,
			AssignmentID:    nil,
			UserID:          sup.UserID,
			StateID:         sup.StateID,
			PollingUnitID:   nil,
			ScriptID:        int32(script.ID),
			StoryType:       script.Kind,
			CurrentStep:     int32(len(script.Steps)),
			TotalSteps:      int32(len(script.Steps)),
		})

		ms := supervisorMilestoneRecord{
			RoleType:        sup.RoleType,
			ElectionGroupID: sup.ElectionGroupID,
			UserID:          sup.UserID,
		}
		hasOpenIssue := false
		var prevTS time.Time

		for _, st := range script.Steps {
			ts := stepTimestamp(rng, baseClock, st.OffsetMin, prevTS)
			prevTS = ts

			mediaAssets := pickStepMedia(rng, mediaIdx, st.HasMedia, st.StatusSlug, zoneSlug)

			var optID *int16
			if st.StatusOptionID != nil {
				v := *st.StatusOptionID
				optID = &v
			}
			var issueCatID, issueOptID *int16
			if st.IssueCategoryID != nil && st.IssueOptionID != nil {
				c := *st.IssueCategoryID
				o := *st.IssueOptionID
				issueCatID = &c
				issueOptID = &o
				hasOpenIssue = true
			}

			resolveNow := false
			resolutionNote := ""
			if hasOpenIssue && st.StatusCategoryID == 9 && st.StatusOptionID != nil && *st.StatusOptionID == 41 {
				resolveNow = true
				hasOpenIssue = false
				resolutionNote = "Collation stabilized and completed by supervisor"
			}

			if st.StatusCategoryID == 9 && st.StatusOptionID != nil {
				tsCopy := ts
				switch *st.StatusOptionID {
				case 37:
					if ms.ArrivedAt == nil {
						ms.ArrivedAt = &tsCopy
					}
				case 41:
					if ms.CompletedAt == nil {
						ms.CompletedAt = &tsCopy
					}
				}
			}

			title := truncateUTF8(RenderScriptText(st.Title, "", "", sup.WardName, sup.LgaName, sup.StateName, sup.AreaName, sup.Tier, sup.FormName), 255)
			msg := RenderScriptText(st.Message, "", "", sup.WardName, sup.LgaName, sup.StateName, sup.AreaName, sup.Tier, sup.FormName)

			updates = append(updates, preparedUpdate{
				AssignmentID:                nil,
				ElectionGroupID:             sup.ElectionGroupID,
				PartyID:                     sup.PartyID,
				RoleType:                    sup.RoleType,
				UserID:                      sup.UserID,
				StateID:                     sup.StateID,
				LgaID:                       lgaID,
				WardID:                      wardID,
				SenatorialDistrictID:        senDistID,
				FederalConstituencyID:       fedConstID,
				StateAssemblyConstituencyID: stateConstID,
				PollingUnitID:               nil,
				StatusCategoryID:            st.StatusCategoryID,
				StatusOptionID:              optID,
				HasIssues:                   issueOptID != nil,
				IsEmergency:                 st.IsEmergency,
				IssueCategoryID:             issueCatID,
				IssueOptionID:               issueOptID,
				ResolvePriorIssues:          resolveNow,
				ResolutionNote:              resolutionNote,
				Title:                       title,
				Message:                     msg,
				Media:                       mediaAssets,
				CreatedAt:                   ts,
			})
		}

		milestones = append(milestones, ms)
	}

	return updates, runs, milestones
}

// pickStepMedia selects 1 (60%), 2 (25%), 3 (10%), or 4 (5%) distinct media attachments at runtime
// so multi-image carousel cards appear naturally in the Control Center feed.
func pickStepMedia(randomizer *rand.Rand, mediaIdx *FolderMediaIndex, hasMedia bool, statusSlug, zoneSlug string) []DemoMediaAsset {
	if !hasMedia {
		return nil
	}

	roll := randomizer.Intn(100)
	desired := 1
	switch {
	case roll >= 95:
		desired = 4
	case roll >= 85:
		desired = 3
	case roll >= 60:
		desired = 2
	}

	return mediaIdx.PickMediaBatch(randomizer, statusSlug, zoneSlug, desired)
}

// stepTimestamp computes a step's timestamp from baseClock + offsetMin with 0-44s random jitter,
// clamping forward by 1s if needed so steps remain strictly chronological after prev.
func stepTimestamp(rng *rand.Rand, baseClock time.Time, offsetMin int, prev time.Time) time.Time {
	// Add 0-44 seconds of random jitter so concurrent agents don't post on the exact same second
	jitter := time.Duration(rng.Intn(45)) * time.Second
	ts := baseClock.Add(time.Duration(offsetMin)*time.Minute + jitter).Truncate(time.Second)

	// Guarantee strict monotonic ordering even if jitter pushes a step onto/before the previous step
	if !prev.IsZero() && !ts.After(prev) {
		ts = prev.Add(time.Second)
	}
	return ts
}

func clampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// Turn a percentage (e.g. 15% of 200 units = 30) into a whole number, rounded cleanly.
func allocatePercentCount(total, pct int) int {
	if total <= 0 || pct <= 0 {
		return 0
	}

	if pct >= 100 {
		return total
	}

	// Adding 50 before dividing by 100 rounds to the nearest whole number (e.g. 7.5 -> 8 instead of 7)
	return (total*pct + 50) / 100
}

// Pick the exact script type for every agent (rescued, abandoned, or smooth),
// then shuffle them like a deck of cards so disruptions land in random places.
func buildShuffledAgentStoryTypes(rng *rand.Rand, total, disruptionPct, rescuedPct int) []string {
	// Example with 100 agents, 15% disrupted, 50% rescued:
	// 15 disrupted total -> 8 rescued, 7 abandoned, and 85 smooth/good
	disruptedCount := allocatePercentCount(total, disruptionPct)
	rescuedCount := allocatePercentCount(disruptedCount, rescuedPct)
	abandonedCount := disruptedCount - rescuedCount

	// Fill one slot per agent in order: rescued first, then abandoned, then smooth
	storyTypes := make([]string, total)
	idx := 0
	for i := 0; i < rescuedCount; i++ {
		storyTypes[idx] = ScriptKindAgentDisruptedRescued
		idx++
	}
	for i := 0; i < abandonedCount; i++ {
		storyTypes[idx] = ScriptKindAgentDisruptedAbandoned
		idx++
	}
	for idx < total {
		storyTypes[idx] = ScriptKindAgentGood
		idx++
	}

	// Mix the slots randomly so bad days don't all cluster in the first state
	rng.Shuffle(len(storyTypes), func(i, j int) {
		storyTypes[i], storyTypes[j] = storyTypes[j], storyTypes[i]
	})
	return storyTypes
}

// Pick the exact script type for every supervisor (incident vs routine),
// then shuffle them randomly across all states, LGAs, and wards.
func buildShuffledSupervisoryStoryTypes(rng *rand.Rand, total, incidentPct int) []string {
	incidentCount := allocatePercentCount(total, incidentPct)
	storyTypes := make([]string, total)

	// Fill the list with the incident slots first, then normal slots for the rest
	for i := 0; i < total; i++ {
		if i < incidentCount {
			storyTypes[i] = ScriptKindSupervisorIncident
		} else {
			storyTypes[i] = ScriptKindSupervisorGood
		}
	}

	// Mix the slots randomly so incidents aren't grouped in one tier or state
	rng.Shuffle(len(storyTypes), func(i, j int) {
		storyTypes[i], storyTypes[j] = storyTypes[j], storyTypes[i]
	})
	return storyTypes
}

func jitterCoord(rng *rand.Rand, v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	val := v.Float64 + (rng.Float64()-0.5)*0.0006
	return &val
}

func truncateUTF8(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}
