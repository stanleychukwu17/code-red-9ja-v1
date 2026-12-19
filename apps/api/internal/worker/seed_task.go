package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
)

const TaskSeedApprovedPartyAgents = "seed:approved_party_agents"

// SeedApprovedPartyAgentsPayload holds the parameters for background approved-agent seeding.
type SeedApprovedPartyAgentsPayload struct {
	PartyID           int16   `json:"party_id"`
	ElectionGroupID   int32   `json:"election_group_id"`
	StateIDs          []int16 `json:"state_ids"`
	Count             int     `json:"count"`
	OnlyUnassignedPUs bool    `json:"only_unassigned_pus"`
}

// SeedService defines the method needed by the worker to seed approved party agents in the background.
type SeedService interface {
	SeedApprovedPartyAgentsJob(ctx context.Context, payload SeedApprovedPartyAgentsPayload) error
}

// DistributeTaskSeedApprovedPartyAgents enqueues an approved party agent seeding job on Asynq.
func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskSeedApprovedPartyAgents(
	ctx context.Context,
	payload *SeedApprovedPartyAgentsPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal seed approved party agents payload: %w", err)
	}

	// No retries and a 30m timeout for large multi-state seeding runs
	defaults := []asynq.Option{
		asynq.MaxRetry(0),
		asynq.Timeout(30 * time.Minute),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskSeedApprovedPartyAgents, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue seed approved party agents task: %w", err)
	}

	slog.Info("enqueued seed approved party agents task", "party_id", payload.PartyID, "election_group_id", payload.ElectionGroupID, "states", len(payload.StateIDs), "count_per_state", payload.Count, "queue", info.Queue)
	return nil
}

// ProcessTaskSeedApprovedPartyAgents runs a queued approved party agent seeding job in the background.
func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskSeedApprovedPartyAgents(ctx context.Context, task *asynq.Task) error {
	var payload SeedApprovedPartyAgentsPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal seed approved party agents payload: %w", err)
	}
	if redisTaskProcessor.seedService == nil {
		return fmt.Errorf("seed service is not configured on task processor")
	}

	slog.Info("starting seed approved party agents task", "party_id", payload.PartyID, "election_group_id", payload.ElectionGroupID, "states", len(payload.StateIDs), "count_per_state", payload.Count)
	if err := redisTaskProcessor.seedService.SeedApprovedPartyAgentsJob(ctx, payload); err != nil {
		return err
	}

	slog.Info("completed seed approved party agents task", "party_id", payload.PartyID, "election_group_id", payload.ElectionGroupID, "states", len(payload.StateIDs))
	return nil
}
