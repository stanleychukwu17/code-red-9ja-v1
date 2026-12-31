package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	simulationservice "free9ja/api/internal/service/simulation"

	"github.com/hibiken/asynq"
)

const (
	TaskRunSimulationDemo      = "simulation:run_full_day_demo"
	TaskRunResultsSimulation   = "simulation:run_results"
	TaskResetResultsSimulation = "simulation:reset_results"
	TaskRebuildElectionRollups = "simulation:rebuild_rollups"
)

// SimulationService defines the service contract needed by the worker to execute simulation jobs.
type SimulationService interface {
	RunFullDayDemo(ctx context.Context, req simulationservice.RunFullDayDemoRequest, jobID string) (*simulationservice.RunFullDayDemoResponse, error)
	RunResultsSimulation(ctx context.Context, req simulationservice.RunResultsSimulationRequest) (*simulationservice.RunResultsSimulationResponse, error)
	ResetResultsSimulation(ctx context.Context, req simulationservice.ResetResultsSimulationRequest) (*simulationservice.ResetResultsSimulationResponse, error)
	RebuildElectionRollups(ctx context.Context, req simulationservice.RebuildRollupsRequest) (*simulationservice.RebuildRollupsResponse, error)
}

// RunSimulationDemoPayload wraps a queued full-day simulation run.
type RunSimulationDemoPayload struct {
	JobID   string                                  `json:"job_id"`
	Request simulationservice.RunFullDayDemoRequest `json:"request"`
}

// DistributeTaskRunSimulationDemo puts a full-day demo job onto the background queue.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskRunSimulationDemo(
	ctx context.Context,
	payload *RunSimulationDemoPayload,
	opts ...asynq.Option,
) error {
	// Turn the job data into JSON so we can put it in the queue
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal simulation demo payload: %w", err)
	}

	// Set default retry limit (0 so partial chunk writes never double-run), max runtime, and queue name
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	// Create the task and send it to the Asynq queue
	task := asynq.NewTask(TaskRunSimulationDemo, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue simulation demo task: %w", err)
	}

	slog.Info("enqueued full-day simulation demo task",
		"job_id", payload.JobID,
		"election_group_id", payload.Request.ElectionGroupID,
		"party_id", payload.Request.PartyID,
		"queue", info.Queue,
	)
	return nil
}

// ProcessTaskRunSimulationDemo picks up a queued demo job and runs it in the background.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskRunSimulationDemo(ctx context.Context, task *asynq.Task) error {
	// Read the job data back from JSON
	var payload RunSimulationDemoPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal simulation demo payload: %w", err)
	}

	// Run the full-day demo simulation
	res, err := redisTaskProcessor.simulationService.RunFullDayDemo(ctx, payload.Request, payload.JobID)
	if err != nil {
		return err
	}

	// Log how many updates were created and how long it took
	slog.Info("completed full-day simulation demo task",
		"job_id", payload.JobID,
		"updates_created", res.UpdatesCreated,
		"duration_ms", res.DurationMs,
	)

	return nil
}

// RunResultsSimulationPayload wraps a queued PU/INEC results simulation run.
type RunResultsSimulationPayload struct {
	Request simulationservice.RunResultsSimulationRequest `json:"request"`
}

// DistributeTaskRunResultsSimulation enqueues a results simulation job on Asynq.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskRunResultsSimulation(
	ctx context.Context,
	payload *RunResultsSimulationPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal results simulation payload: %w", err)
	}

	// Do not retry on fail, and give it up to 30 minutes to run
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	// Create the background task and put it in the queue
	task := asynq.NewTask(TaskRunResultsSimulation, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue results simulation task: %w", err)
	}

	// Log that the task was queued
	slog.Info("enqueued results simulation task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID, "queue", info.Queue)
	return nil
}

// ProcessTaskRunResultsSimulation runs a queued PU/INEC results simulation job in the background.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskRunResultsSimulation(ctx context.Context, task *asynq.Task) error {
	var payload RunResultsSimulationPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal results simulation payload: %w", err)
	}

	// Run the results simulation
	slog.Info("starting results simulation task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID)
	res, err := redisTaskProcessor.simulationService.RunResultsSimulation(ctx, payload.Request)
	if err != nil {
		return err
	}

	slog.Info("completed results simulation task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID, "total_units_processed", res.TotalUnitsProcessed, "duration_ms", res.DurationMs)
	return nil
}

// ResetResultsSimulationPayload wraps a queued PU/INEC results reset run.
type ResetResultsSimulationPayload struct {
	Request simulationservice.ResetResultsSimulationRequest `json:"request"`
}

// DistributeTaskResetResultsSimulation enqueues a results reset job on Asynq.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskResetResultsSimulation(
	ctx context.Context,
	payload *ResetResultsSimulationPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal reset results simulation payload: %w", err)
	}

	// Deduplicate accidental double-clicks; no retries on fail, generous runtime for large elections + vacuum.
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
		asynq.Unique(5 * time.Minute),
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskResetResultsSimulation, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		if errors.Is(err, asynq.ErrTaskIDConflict) || errors.Is(err, asynq.ErrDuplicateTask) {
			slog.Info("results simulation reset task already queued, skipping duplicate", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID)
			return nil
		}
		return fmt.Errorf("failed to enqueue reset results simulation task: %w", err)
	}

	slog.Info("enqueued reset results simulation task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID, "queue", info.Queue)
	return nil
}

// ProcessTaskResetResultsSimulation runs a queued PU/INEC results reset job in the background.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskResetResultsSimulation(ctx context.Context, task *asynq.Task) error {
	var payload ResetResultsSimulationPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal reset results simulation payload: %w", err)
	}

	slog.Info("starting reset results simulation task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID)
	res, err := redisTaskProcessor.simulationService.ResetResultsSimulation(ctx, payload.Request)
	if err != nil {
		return err
	}

	slog.Info("completed reset results simulation task",
		"election_id", payload.Request.ElectionID,
		"party_id", payload.Request.PartyID,
		"deleted_agent", res.DeletedAgentResults,
		"deleted_final", res.DeletedFinalResults,
		"deleted_inec", res.DeletedInecResults,
		"deleted_collation", res.DeletedCollationResults,
		"deleted_dirty_queue", res.DeletedDirtyQueue,
		"deleted_grabber_logs", res.DeletedGrabberLogs,
	)
	return nil
}

// RebuildElectionRollupsPayload wraps a queued election rollups rebuild job.
type RebuildElectionRollupsPayload struct {
	Request simulationservice.RebuildRollupsRequest `json:"request"`
}

// DistributeTaskRebuildElectionRollups enqueues a rollups rebuild job on Asynq.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskRebuildElectionRollups(
	ctx context.Context,
	payload *RebuildElectionRollupsPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal rebuild rollups payload: %w", err)
	}

	// Do not retry on fail, and give it up to 30 minutes to run
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskRebuildElectionRollups, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue rebuild rollups task: %w", err)
	}

	slog.Info("enqueued rebuild election rollups task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID, "queue", info.Queue)
	return nil
}

// ProcessTaskRebuildElectionRollups rebuilds agent and shared INEC rollup tables in the background.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskRebuildElectionRollups(ctx context.Context, task *asynq.Task) error {
	var payload RebuildElectionRollupsPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal rebuild rollups payload: %w", err)
	}

	slog.Info("starting rebuild election rollups task", "election_id", payload.Request.ElectionID, "party_id", payload.Request.PartyID)
	res, err := redisTaskProcessor.simulationService.RebuildElectionRollups(ctx, payload.Request)
	if err != nil {
		return err
	}

	slog.Info("completed rebuild election rollups task", "election_id", res.ElectionID, "party_id", res.PartyID, "duration_ms", res.DurationMs)
	return nil
}
