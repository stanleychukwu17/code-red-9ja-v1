package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"free9ja/api/internal/db/queries"
	inecgrabber "free9ja/api/internal/service/inec_grabber"

	"github.com/hibiken/asynq"
)

const (
	TaskSyncINECGrabber = "inec_grabber:sync"
)

// INECGrabberSyncService defines the service contract needed by the worker to run INEC grabber sync jobs.
type INECGrabberSyncService interface {
	SyncGrabber(ctx context.Context, grabberID int64, opts inecgrabber.SyncOptions) (*queries.InecResultGrabberLog, error)
}

// SyncINECGrabberPayload wraps a queued INEC grabber sync job.
type SyncINECGrabberPayload struct {
	GrabberID int64                   `json:"grabber_id"`
	Options   inecgrabber.SyncOptions `json:"options"`
}

// DistributeTaskSyncINECGrabber enqueues an INEC grabber sync task onto the Asynq background queue.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskSyncINECGrabber(ctx context.Context, payload *SyncINECGrabberPayload, opts ...asynq.Option) error {
	// Turn the job data into JSON text.
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal inec grabber sync payload: %w", err)
	}

	// Run once, allow up to 24 hours, and use the default queue.
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(24 * time.Hour),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	// Put the job into the background queue.
	task := asynq.NewTask(TaskSyncINECGrabber, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue inec grabber sync task: %w", err)
	}

	// Log that the job is waiting in line.
	slog.Info("enqueued INEC grabber sync task", "grabber_id", payload.GrabberID, "queue", info.Queue, "task_id", info.ID)
	return nil
}

// ProcessTaskSyncINECGrabber executes a queued INEC grabber sync task in the background worker.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskSyncINECGrabber(ctx context.Context, task *asynq.Task) error {
	// Read the job data back from JSON.
	var payload SyncINECGrabberPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal inec grabber sync payload: %w", err)
	}

	// Run the sync and stop if it fails.
	logRecord, err := redisTaskProcessor.inecGrabberService.SyncGrabber(ctx, payload.GrabberID, payload.Options)
	if err != nil {
		slog.Error("completed INEC grabber sync task with error", "grabber_id", payload.GrabberID, "err", err)
		return err
	}

	// Log how many results were saved.
	slog.Info("completed INEC grabber sync task", "grabber_id", payload.GrabberID, "log_id", logRecord.ID, "results_collected", logRecord.ResultsCollectedCount, "status", logRecord.Status)
	return nil
}
