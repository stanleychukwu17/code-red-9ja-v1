package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"

	"free9ja/api/internal/config"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	electionrollupsservice "free9ja/api/internal/service/election_rollups"
	inecgrabber "free9ja/api/internal/service/inec_grabber"
	r2service "free9ja/api/internal/service/r2"
)

// Task names
const (
	TaskCalculateFinalResult = "final_result:calculate"

	INECGrabberSyncLockKey = db.RedisCronLockINECGrabberSync
	INECGrabberSyncLockTTL = 14 * time.Minute
)

// TaskProcessor defines the interface for our Asynq workers.
type TaskProcessor interface {
	Start() error
	Shutdown()
	ProcessTaskCalculateFinalResult(ctx context.Context, task *asynq.Task) error
	ProcessTaskExtractPUResultAI(ctx context.Context, task *asynq.Task) error
	ProcessTaskExtractCollationResultAI(ctx context.Context, task *asynq.Task) error
	ProcessTaskDeleteAsset(ctx context.Context, task *asynq.Task) error
	ProcessTaskEnrollAgentInCampaignGroup(ctx context.Context, task *asynq.Task) error
	ProcessTaskRemoveAgentFromCampaignGroup(ctx context.Context, task *asynq.Task) error
	ProcessTaskCalculateAgentEarnings(ctx context.Context, task *asynq.Task) error
	ProcessTaskSendNotification(ctx context.Context, task *asynq.Task) error
	ProcessTaskSendPartyNotification(ctx context.Context, task *asynq.Task) error
	ProcessTaskRunSimulationDemo(ctx context.Context, task *asynq.Task) error
	ProcessTaskRunResultsSimulation(ctx context.Context, task *asynq.Task) error
	ProcessTaskRebuildElectionRollups(ctx context.Context, task *asynq.Task) error
	ProcessTaskSyncINECGrabber(ctx context.Context, task *asynq.Task) error
	ProcessTaskSeedApprovedPartyAgents(ctx context.Context, task *asynq.Task) error
	SetCampaignGroupsService(campaignGroupsService CampaignGroupsService)
	SetEarningsService(earningsService EarningsService)
	SetNotificationsService(notificationsService NotificationsService)
	SetSimulationService(simulationService SimulationService)
	SetINECGrabberService(inecGrabberService INECGrabberSyncService)
	SetSeedService(seedService SeedService)
	ProcessDailyMarketingCampaignDeductions()
	ProcessINECResultGrabberSync()
}

type RedisTaskProcessor struct {
	asynqServer           *asynq.Server
	cron                  *cron.Cron
	queries               *queries.Queries
	pool                  *pgxpool.Pool
	rdb                   *redis.Client
	taskDistributor       TaskDistributor
	cfg                   *config.Config
	r2Svc                 *r2service.R2Service
	campaignGroupsService CampaignGroupsService
	earningsService       EarningsService
	notificationsService  NotificationsService
	simulationService     SimulationService
	inecGrabberService    INECGrabberSyncService
	seedService           SeedService
}

func (redisTaskProcessor *RedisTaskProcessor) SetCampaignGroupsService(campaignGroupsService CampaignGroupsService) {
	redisTaskProcessor.campaignGroupsService = campaignGroupsService
}

func (redisTaskProcessor *RedisTaskProcessor) SetEarningsService(earningsService EarningsService) {
	redisTaskProcessor.earningsService = earningsService
}

func (redisTaskProcessor *RedisTaskProcessor) SetNotificationsService(notificationsService NotificationsService) {
	redisTaskProcessor.notificationsService = notificationsService
}

func (redisTaskProcessor *RedisTaskProcessor) SetSimulationService(simulationService SimulationService) {
	redisTaskProcessor.simulationService = simulationService
}

func (redisTaskProcessor *RedisTaskProcessor) SetINECGrabberService(inecGrabberService INECGrabberSyncService) {
	redisTaskProcessor.inecGrabberService = inecGrabberService
}

func (redisTaskProcessor *RedisTaskProcessor) SetSeedService(seedService SeedService) {
	redisTaskProcessor.seedService = seedService
}

func NewRedisTaskProcessor(redisOpt asynq.RedisClientOpt, q *queries.Queries, pool *pgxpool.Pool, rdb *redis.Client, distributor TaskDistributor, cfg *config.Config, r2Svc *r2service.R2Service) TaskProcessor {
	concurrency := 10
	if cfg != nil && cfg.WorkerConcurrency > 0 {
		concurrency = cfg.WorkerConcurrency
	}

	asynqServer := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: concurrency,
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				slog.Error("process task failed", "type", task.Type(), "err", err)
			}),
		},
	)

	return &RedisTaskProcessor{
		asynqServer:     asynqServer,
		cron:            cron.New(),
		queries:         q,
		pool:            pool,
		rdb:             rdb,
		taskDistributor: distributor,
		cfg:             cfg,
		r2Svc:           r2Svc,
	}
}

func (redisTaskProcessor *RedisTaskProcessor) Start() error {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskCalculateFinalResult, redisTaskProcessor.ProcessTaskCalculateFinalResult)
	mux.HandleFunc(TaskExtractPUResultAI, redisTaskProcessor.ProcessTaskExtractPUResultAI)
	mux.HandleFunc(TaskExtractCollationResultAI, redisTaskProcessor.ProcessTaskExtractCollationResultAI)
	mux.HandleFunc(TaskDeleteAsset, redisTaskProcessor.ProcessTaskDeleteAsset)
	mux.HandleFunc(TaskCheckOrphanFile, redisTaskProcessor.ProcessTaskCheckOrphanFile)
	mux.HandleFunc(TaskEnrollAgentInCampaignGroup, redisTaskProcessor.ProcessTaskEnrollAgentInCampaignGroup)
	mux.HandleFunc(TaskRemoveAgentFromCampaignGroup, redisTaskProcessor.ProcessTaskRemoveAgentFromCampaignGroup)
	mux.HandleFunc(TaskCalculateAgentEarnings, redisTaskProcessor.ProcessTaskCalculateAgentEarnings)
	mux.HandleFunc(TaskSendNotification, redisTaskProcessor.ProcessTaskSendNotification)
	mux.HandleFunc(TaskSendPartyNotification, redisTaskProcessor.ProcessTaskSendPartyNotification)
	mux.HandleFunc(TaskRunSimulationDemo, redisTaskProcessor.ProcessTaskRunSimulationDemo)
	mux.HandleFunc(TaskRunResultsSimulation, redisTaskProcessor.ProcessTaskRunResultsSimulation)
	mux.HandleFunc(TaskResetResultsSimulation, redisTaskProcessor.ProcessTaskResetResultsSimulation)
	mux.HandleFunc(TaskRebuildElectionRollups, redisTaskProcessor.ProcessTaskRebuildElectionRollups)
	mux.HandleFunc(TaskSyncINECGrabber, redisTaskProcessor.ProcessTaskSyncINECGrabber)
	mux.HandleFunc(TaskSeedApprovedPartyAgents, redisTaskProcessor.ProcessTaskSeedApprovedPartyAgents)

	// Daily Marketing Campaign Deductions & Auto-Completion Worker (runs every day at 00:05 AM)
	// Recommended schedule: "5 0 * * *" (5 minutes past midnight) to process previous day's campaign allocations cleanly.
	redisTaskProcessor.cron.AddFunc("5 0 * * *", redisTaskProcessor.ProcessDailyMarketingCampaignDeductions)

	// Live election-day rollup flush worker (runs every 2 minutes; zero-cost no-op when queue is empty)
	redisTaskProcessor.cron.AddFunc("*/2 * * * *", redisTaskProcessor.ProcessFlushDirtyElectionRollups)

	// INEC Result Grabber sync cron job (runs every 15 minutes when INEC_CRON_ENABLED is true)
	if config.Load().INECCronEnabled {
		_, _ = redisTaskProcessor.cron.AddFunc("*/15 * * * *", redisTaskProcessor.ProcessINECResultGrabberSync)
		slog.Info("INEC grabber cron job registered", "schedule", "*/15 * * * *")
	} else {
		slog.Info("INEC grabber cron job disabled", "INEC_CRON_ENABLED", false)
	}

	// Start the cron scheduler in its own background Goroutine to evaluate scheduled triggers
	redisTaskProcessor.cron.Start()
	slog.Info("cron scheduler started")

	// Immediate startup catch-up:
	// If an ECS rollout or task restart occurred around midnight and missed the 00:05 cron tick,
	// execute today's campaign deductions immediately. If already executed, the Redis NX lock
	// and DB-level last_deducted_date idempotency ensure this is a zero-cost no-op.
	go redisTaskProcessor.ProcessDailyMarketingCampaignDeductions()

	// Start the Asynq server worker loop: polls Redis queues and executes matched handlers in mux
	return redisTaskProcessor.asynqServer.Start(mux)
}

// ProcessINECResultGrabberSync runs periodically (every 15 mins) to poll INEC IReV
// for newly uploaded polling unit result sheets (EC8A) across all active election grabbers.
func (redisTaskProcessor *RedisTaskProcessor) ProcessINECResultGrabberSync() {
	ctx := context.Background()

	// 1. Acquire distributed lock in Redis to ensure only ONE instance/container executes this sync
	// In multi-container ECS deployments, all containers trigger the cron at the same time;
	// Mode: "NX" with a 14-minute TTL ensures the winner runs the sync while others safely skip.
	err := redisTaskProcessor.rdb.SetArgs(ctx, INECGrabberSyncLockKey, "locked", redis.SetArgs{
		Mode: "NX",
		TTL:  INECGrabberSyncLockTTL,
	}).Err()
	if errors.Is(err, redis.Nil) {
		// Lock is already held by another container/replica for this 15-minute window
		slog.Debug("cron INEC grabber: sync already running or executed on another instance, skipping")
		return
	}
	if err != nil {
		slog.Error("cron INEC grabber: failed to acquire distributed lock", "error", err)
		return
	}

	slog.Info("cron INEC grabber: triggered")

	// Keep extending the Redis lock every 5 minutes while a long sync is still in progress
	lockDone := make(chan struct{})
	defer close(lockDone)
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_ = redisTaskProcessor.rdb.Expire(ctx, INECGrabberSyncLockKey, INECGrabberSyncLockTTL).Err()
			case <-lockDone:
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	// 2. Retrieve Gemini API key for multi-modal AI OCR extraction of EC8A result sheets
	geminiKey := redisTaskProcessor.cfg.GeminiAPIKey

	// 3. Define callback: when a result sheet is processed, enqueue an asynchronous rollup task to
	// update the polling unit result and recalculate the election final result for the polling unit
	var notifier inecgrabber.ResultNotifierFunc
	notifier = func(ctx context.Context, electionID int32, puID int32) {
		_ = redisTaskProcessor.taskDistributor.DistributeTaskCalculateFinalResult(ctx, &CalculateFinalResultPayload{
			ElectionID:    electionID,
			PollingUnitID: puID,
		})
	}

	// 4. Instantiate the INEC Grabber service with DB pool, queries, Redis, R2 storage, and OCR credentials
	// (elections/PU cached lookups are only used by the admin HTTP endpoint, so nil here)
	grabberSvc := inecgrabber.NewINECGrabberService(redisTaskProcessor.queries, redisTaskProcessor.pool, redisTaskProcessor.rdb, redisTaskProcessor.r2Svc, nil, nil, geminiKey, notifier)

	// 5. Fetch system configuration (e.g., active sync days limit)
	cfg, err := grabberSvc.GetINECAPIConfig(ctx)
	if err != nil {
		slog.Error("cron INEC grabber: failed to load config", "err", err)
		return
	}

	// 6. Query all active election grabber configs within the active window (e.g. elections within last 7 days)
	activeElectionsToGrab, err := redisTaskProcessor.queries.ListActiveINECResultGrabbers(ctx, int32(cfg.ActiveSyncDaysLimit))
	if err != nil {
		slog.Error("cron INEC grabber: failed to list active election grabbers", "err", err)
		return
	}

	// If no election grabbers are currently active, exit early to save compute
	if len(activeElectionsToGrab) == 0 {
		return
	}

	// 7. Iterate through each active election grabber and sync newly available results from INEC IReV
	slog.Info("cron INEC grabber: starting sync for active election grabbers", "count", len(activeElectionsToGrab))
	for _, electionGrabber := range activeElectionsToGrab {
		// Skip elections that weren't found on IReV recently (1-hour Redis cooldown)
		if grabberSvc.IsInNotFoundCooldown(ctx, electionGrabber.ID) {
			slog.Debug("cron INEC grabber: election in 1h not-found cooldown, skipping", "grabber_id", electionGrabber.ID)
			continue
		}

		opts := inecgrabber.SyncOptions{}
		_, err := grabberSvc.SyncGrabber(ctx, electionGrabber.ID, opts)
		if err != nil {
			slog.Error("cron INEC grabber: sync error for election grabber", "grabber_id", electionGrabber.ID, "err", err)
		}
	}
}

// ProcessFlushDirtyElectionRollups runs every 2 minutes to drain election_rollup_dirty_queue
// and refresh rollups only for elections/parties that received new live results.
func (redisTaskProcessor *RedisTaskProcessor) ProcessFlushDirtyElectionRollups() {
	const (
		lockKey = "cron:lock:flush_dirty_rollups"
		// Just under the 2-minute cron interval so a crashed instance's lock expires before the next tick
		lockTTL = 110 * time.Second
	)

	ctx := context.Background()
	err := redisTaskProcessor.rdb.SetArgs(ctx, lockKey, "locked", redis.SetArgs{
		Mode: "NX",
		TTL:  lockTTL,
	}).Err()
	if errors.Is(err, redis.Nil) {
		// Another instance already holds the lock for this 2-minute tick
		return
	}

	if err != nil {
		slog.Error("cron flush dirty rollups: failed acquiring redis lock", "err", err)
		return
	}

	// Signal channel to stop the lock-extension goroutine
	lockDone := make(chan struct{})

	// Stop the heartbeat goroutine and release the Redis lock when this flush exits
	defer func() {
		close(lockDone)
		_ = redisTaskProcessor.rdb.Del(ctx, lockKey).Err()
	}()

	// Periodically refresh the lock TTL until lockDone is closed
	go func() {
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Reset the lock's TTL countdown back to 110s from now
				_ = redisTaskProcessor.rdb.Expire(ctx, lockKey, lockTTL).Err()
			case <-lockDone:
				return
			}
		}
	}()

	// Rebuild only the dirty (election_id, source, party_id) slices and ack them after success
	svc := electionrollupsservice.NewService(redisTaskProcessor.pool)
	rebuilt, err := svc.FlushDirtyRollups(ctx)
	if err != nil {
		slog.Error("cron flush dirty rollups failed", "err", err)
		return
	}
	if rebuilt > 0 {
		slog.Info("cron flush dirty rollups complete", "slices_rebuilt", rebuilt)
	}
}

// Shutdown gracefully stops the background scheduler and Asynq worker server
func (redisTaskProcessor *RedisTaskProcessor) Shutdown() {
	// Stop cron scheduler so no new scheduled jobs are launched
	redisTaskProcessor.cron.Stop()

	// Gracefully shutdown Asynq server, allowing currently executing jobs to finish
	redisTaskProcessor.asynqServer.Shutdown()
}
