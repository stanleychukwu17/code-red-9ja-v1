package worker

import (
	"context"

	notificationsservice "free9ja/api/internal/service/notifications"

	"github.com/hibiken/asynq"
)

// TaskDistributor defines the interface for enqueueing tasks across all services.
type TaskDistributor interface {
	DistributeTaskCalculateFinalResult(ctx context.Context, payload *CalculateFinalResultPayload, opts ...asynq.Option) error
	// PU result AI extraction
	DistributeTaskExtractPUResultAI(ctx context.Context, payload *ExtractPUResultAIPayload, opts ...asynq.Option) error
	// Collation result (EC8B/EC8C/EC8D) Phase 1 AI extraction
	DistributeTaskExtractCollationResultAI(ctx context.Context, payload *ExtractCollationResultAIPayload, opts ...asynq.Option) error
	// Asset cleanup task
	DistributeTaskDeleteAsset(ctx context.Context, payload *DeleteAssetPayload, opts ...asynq.Option) error
	DistributeTaskCheckOrphanFile(ctx context.Context, payload *CheckOrphanFilePayload, opts ...asynq.Option) error
	// Campaign group auto-enrollment and removal
	DistributeTaskEnrollAgentInCampaignGroup(ctx context.Context, payload *EnrollAgentInCampaignGroupPayload, opts ...asynq.Option) error
	DistributeTaskRemoveAgentFromCampaignGroup(ctx context.Context, payload *RemoveAgentFromCampaignGroupPayload, opts ...asynq.Option) error
	// Agent milestone earnings calculation & wallet credit
	DistributeTaskCalculateAgentEarnings(ctx context.Context, payload *CalculateAgentEarningsPayload, opts ...asynq.Option) error
	// User & party notification dispatch
	DistributeTaskSendNotification(ctx context.Context, payload *notificationsservice.CreateNotificationInput, opts ...asynq.Option) error
	DistributeTaskSendPartyNotification(ctx context.Context, payload *notificationsservice.CreatePartyNotificationInput, opts ...asynq.Option) error
	// Full-day election simulation playback
	DistributeTaskRunSimulationDemo(ctx context.Context, payload *RunSimulationDemoPayload, opts ...asynq.Option) error
	// Full-scale PU/INEC results simulation
	DistributeTaskRunResultsSimulation(ctx context.Context, payload *RunResultsSimulationPayload, opts ...asynq.Option) error
	// Full-scale PU/INEC results simulation reset
	DistributeTaskResetResultsSimulation(ctx context.Context, payload *ResetResultsSimulationPayload, opts ...asynq.Option) error
	// Manual full rebuild of election result rollup tables
	DistributeTaskRebuildElectionRollups(ctx context.Context, payload *RebuildElectionRollupsPayload, opts ...asynq.Option) error
	// INEC IReV result grabber background sync
	DistributeTaskSyncINECGrabber(ctx context.Context, payload *SyncINECGrabberPayload, opts ...asynq.Option) error
	// Background seeding of approved party agents & supervisors
	DistributeTaskSeedApprovedPartyAgents(ctx context.Context, payload *SeedApprovedPartyAgentsPayload, opts ...asynq.Option) error
}

// RedisTaskDistributor is a task distributor that uses Redis to enqueue tasks.
type RedisTaskDistributor struct {
	asynqClient *asynq.Client
}

// NewRedisTaskDistributor creates a new RedisTaskDistributor connected to Redis.
func NewRedisTaskDistributor(redisOpt asynq.RedisClientOpt) TaskDistributor {
	// Initializes a dedicated Redis client and connection pool managed by Asynq
	// specifically for task producer operations (separate from general application cache rdb).
	asynqClient := asynq.NewClient(redisOpt)

	return &RedisTaskDistributor{
		asynqClient: asynqClient,
	}
}
