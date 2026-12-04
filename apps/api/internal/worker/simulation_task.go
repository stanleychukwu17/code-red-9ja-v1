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

func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskRunSimulationDemo(
	ctx context.Context,
	payload *RunSimulationDemoPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal simulation demo payload: %w", err)
	}

	defaults := []asynq.Option{
		asynq.MaxRetry(1),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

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

func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskRunSimulationDemo(ctx context.Context, task *asynq.Task) error {
	if redisTaskProcessor.simulationService == nil {
		return fmt.Errorf("simulation service is not wired on task processor")
	}

	var payload RunSimulationDemoPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal simulation demo payload: %w", err)
	}

	res, err := redisTaskProcessor.simulationService.RunFullDayDemo(ctx, payload.Request, payload.JobID)
	if err != nil {
		return err
	}

	slog.Info("completed full-day simulation demo task",
		"job_id", payload.JobID,
		"updates_created", res.UpdatesCreated,
		"duration_ms", res.DurationMs,
	)
	return nil
}
