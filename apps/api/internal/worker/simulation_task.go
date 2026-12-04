package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	simulationservice "free9ja/api/internal/service/simulation"

	"github.com/hibiken/asynq"
)

const (
	TaskRunSimulationDemo = "simulation:run_full_day_demo"
)

// SimulationService defines the service contract needed by the worker to execute full-day demo jobs.
type SimulationService interface {
	RunFullDayDemo(ctx context.Context, req simulationservice.RunFullDayDemoRequest, jobID string) (*simulationservice.RunFullDayDemoResponse, error)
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
