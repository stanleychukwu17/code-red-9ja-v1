package router

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "free9ja/api/docs"
	"free9ja/api/internal/config"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/handler"
	"free9ja/api/internal/logger"
	"free9ja/api/internal/service/audit"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"

	adminagentpaymentshandler "free9ja/api/internal/handler/admin_agent_payments"
	agentearningshandler "free9ja/api/internal/handler/agent_earnings"
	agentperformancehandler "free9ja/api/internal/handler/agent_performance"
	authhandler "free9ja/api/internal/handler/auth"
	bodieshandler "free9ja/api/internal/handler/bodies"
	campaigngroupshandler "free9ja/api/internal/handler/campaign_groups"
	controlcenterhandler "free9ja/api/internal/handler/control_center"
	electiongroupshandler "free9ja/api/internal/handler/election_groups"
	electionresultshandler "free9ja/api/internal/handler/election_results"
	electionstatshandler "free9ja/api/internal/handler/election_stats"
	electionshandler "free9ja/api/internal/handler/elections"
	federalconstituencieshandler "free9ja/api/internal/handler/federal_constituencies"
	fileshandler "free9ja/api/internal/handler/files"
	inecgrabberhandler "free9ja/api/internal/handler/inec_grabber"
	mediaassetshandler "free9ja/api/internal/handler/media_assets"
	notificationshandler "free9ja/api/internal/handler/notifications"
	officeshandler "free9ja/api/internal/handler/offices"
	pageverificationshandler "free9ja/api/internal/handler/page_verifications"
	partieshandler "free9ja/api/internal/handler/parties"
	partieswallethandler "free9ja/api/internal/handler/parties_wallet"
	partyapplicationshandler "free9ja/api/internal/handler/party_applications"
	puassignmentshandler "free9ja/api/internal/handler/polling_unit_assignments"
	puresultshandler "free9ja/api/internal/handler/polling_unit_results"
	puupdateshandler "free9ja/api/internal/handler/polling_unit_updates"
	pollingunitshandler "free9ja/api/internal/handler/polling_units"
	referralshandler "free9ja/api/internal/handler/referrals"
	seedhandler "free9ja/api/internal/handler/seed"
	senatorialdistrictshandler "free9ja/api/internal/handler/senatorial_districts"
	simulationhandler "free9ja/api/internal/handler/simulation"
	stateassemblyconstituencieshandler "free9ja/api/internal/handler/state_constituencies"
	stateshandler "free9ja/api/internal/handler/states"
	supervisorassignmentshandler "free9ja/api/internal/handler/supervisor_assignments"
	systemsettingshandler "free9ja/api/internal/handler/system_settings"
	teamhandler "free9ja/api/internal/handler/team"
	usershandler "free9ja/api/internal/handler/users"
	wardshandler "free9ja/api/internal/handler/wards"
	apimiddleware "free9ja/api/internal/middleware"
	authservice "free9ja/api/internal/service/auth"
	blocksservice "free9ja/api/internal/service/blocks"
	bodiesservice "free9ja/api/internal/service/bodies"
	campaigngroupsservice "free9ja/api/internal/service/campaign_groups"
	collationresults "free9ja/api/internal/service/collation_results"
	controlcenterservice "free9ja/api/internal/service/control_center"
	earningsservice "free9ja/api/internal/service/earnings"
	electiongroupsservice "free9ja/api/internal/service/election_groups"
	electionstats "free9ja/api/internal/service/election_stats"
	electionsservice "free9ja/api/internal/service/elections"
	federalconstituenciesservice "free9ja/api/internal/service/federal_constituencies"
	filesservice "free9ja/api/internal/service/files"
	followsservice "free9ja/api/internal/service/follows"
	inecgrabberservice "free9ja/api/internal/service/inec_grabber"
	mediaassetsservice "free9ja/api/internal/service/media_assets"
	messagingservice "free9ja/api/internal/service/messaging"
	notificationsservice "free9ja/api/internal/service/notifications"
	officesservice "free9ja/api/internal/service/offices"
	pageverificationsservice "free9ja/api/internal/service/page_verifications"
	partiesservice "free9ja/api/internal/service/parties"
	partyapplications "free9ja/api/internal/service/party_applications"
	permissionsservice "free9ja/api/internal/service/permissions"
	puassignments "free9ja/api/internal/service/polling_unit_assignments"
	puresults "free9ja/api/internal/service/polling_unit_results"
	puupdates "free9ja/api/internal/service/polling_unit_updates"
	pollingunitsservice "free9ja/api/internal/service/polling_units"
	r2service "free9ja/api/internal/service/r2"
	realtimeservice "free9ja/api/internal/service/realtime"
	referralsservice "free9ja/api/internal/service/referrals"
	seedservice "free9ja/api/internal/service/seed"
	senatorialdistrictsservice "free9ja/api/internal/service/senatorial_districts"
	simulationservice "free9ja/api/internal/service/simulation"
	stateassemblyconstituenciesservice "free9ja/api/internal/service/state_constituencies"
	statesservice "free9ja/api/internal/service/states"
	supervisorassignmentsservice "free9ja/api/internal/service/supervisor_assignments"
	teamservice "free9ja/api/internal/service/team"
	usersservice "free9ja/api/internal/service/users"
	wardsservice "free9ja/api/internal/service/wards"
)

// New creates and returns a configured Chi router.
func New(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client, distributor worker.TaskDistributor, processor worker.TaskProcessor) http.Handler {
	mainRouter := chi.NewRouter()

	// Initialize dependencies
	q := queries.New(pool)
	messagingService, err := messagingservice.NewMessagingService()
	if err != nil {
		slog.Error("failed to initialize messaging service", "err", err)
	}
	var jwtSecret string
	var accessExp, refreshExp time.Duration
	if cfg != nil {
		jwtSecret = cfg.JWTSecret
		accessExp = cfg.JWTAccessExpiration
		refreshExp = cfg.JWTRefreshExpiration
	}
	// Initialize the R2 service for general site uploads
	var r2Svc *r2service.R2Service
	// Initialize dedicated R2 service for media assets
	var r2AssetsSvc *r2service.R2Service
	var r2Err error
	if cfg != nil {
		r2Svc, r2Err = r2service.New(r2service.Config{
			AccountID:       cfg.R2.AccountID,
			AccessKeyID:     cfg.R2.AccessKeyID,
			SecretAccessKey: cfg.R2.SecretAccessKey,
			BucketName:      cfg.R2.BucketName,
			PublicURL:       cfg.R2.PublicURL,
			ZoneID:          cfg.R2.ZoneID,
			APIToken:        cfg.R2.APIToken,
		})

		var r2AssetsErr error
		r2AssetsSvc, r2AssetsErr = r2service.New(r2service.Config{
			AccountID:       cfg.R2.AccountID,
			AccessKeyID:     cfg.R2.AccessKeyID,
			SecretAccessKey: cfg.R2.SecretAccessKey,
			BucketName:      cfg.R2.AssetsBucketName,
			PublicURL:       cfg.R2.AssetsPublicURL,
			ZoneID:          cfg.R2.ZoneID,
			APIToken:        cfg.R2.APIToken,
		})
		if r2AssetsErr != nil {
			slog.Warn("R2 assets service not configured", "reason", r2AssetsErr)
		}
	} else {
		r2Err = errors.New("no config provided")
	}
	if r2Err != nil {
		slog.Warn("R2 service not configured", "reason", r2Err)
	}

	// Initialize real-time broadcaster (Redis pub/sub)
	broadcaster := realtimeservice.NewBroadcasterFromEnv()

	utilsInstance := utils.NewUtils(pool)
	auditService := audit.NewAuditService(q)
	earningsService := earningsservice.NewService(q, pool, rdb)
	wardsService := wardsservice.NewWardsService(q, rdb)
	bodiesService := bodiesservice.NewBodiesService(q, pool, rdb)
	statesService := statesservice.NewStatesService(q, rdb)
	officesService := officesservice.NewOfficesService(q, rdb)
	permissionsService := permissionsservice.NewPermissionsService()
	blocksService := blocksservice.NewBlocksService(q, pool, rdb)
	electionStatsService := electionstats.NewElectionStatsService(q)
	notificationsService := notificationsservice.NewService(q, rdb, broadcaster, distributor)
	electionsService := electionsservice.NewElectionsService(q, pool, rdb, distributor, earningsService, officesService, bodiesService, notificationsService)
	usersService := usersservice.NewUsersService(q, rdb, bodiesService, electionsService)
	pollingUnitUpdatesService := puupdates.NewService(q, pool, rdb, distributor, usersService)
	pollingUnitsService := pollingunitsservice.NewPollingUnitsService(q, rdb)
	partiesService := partiesservice.NewPartiesService(q, pool, rdb, utilsInstance, notificationsService, blocksService, auditService, bodiesService, usersService)
	partyApplicationsService := partyapplications.NewService(q, pool, rdb, usersService, pollingUnitsService, partiesService)
	pollingUnitResultsService := puresults.NewService(q, pool, rdb, distributor, earningsService)
	collationResultsService := collationresults.NewService(q, pool, distributor)
	supervisorAssignmentsService := supervisorassignmentsservice.NewService(q, rdb)
	pollingUnitAssignmentsService := puassignments.NewService(q, rdb, distributor, partyApplicationsService)
	partiesWalletService := partiesservice.NewPartiesWalletService(q, pool, rdb, utilsInstance, partiesService)
	followsService := followsservice.NewFollowsService(q, rdb, partiesService, notificationsService)
	electionGroupsService := electiongroupsservice.NewElectionGroupsService(q, rdb, distributor)
	senatorialDistrictsService := senatorialdistrictsservice.NewSenatorialDistrictsService(q, rdb)
	federalConstituenciesService := federalconstituenciesservice.NewFederalConstituenciesService(q, rdb)
	stateAssemblyConstituenciesService := stateassemblyconstituenciesservice.NewStateConstituenciesService(q, rdb)
	referralsService := referralsservice.NewReferralsService(q)
	authService := authservice.NewAuthService(q, pool, rdb, messagingService, usersService, partiesService, bodiesService, jwtSecret, accessExp, refreshExp)
	seedService := seedservice.NewSeedService(q, pool, rdb, distributor, authService, bodiesService, usersService, partiesService, electionsService)
	pageVerificationsService := pageverificationsservice.NewPageVerificationsService(q, rdb, usersService, partiesService, auditService)
	filesService := filesservice.NewFilesService(q, r2Svc, distributor)
	campaignGroupsService := campaigngroupsservice.NewCampaignGroupsService(q, pool, rdb, partiesService)
	teamService := teamservice.NewService(q, rdb)
	controlCenterService := controlcenterservice.NewService(q, rdb, senatorialDistrictsService, federalConstituenciesService, stateAssemblyConstituenciesService, bodiesService, wardsService, pollingUnitsService, electionsService, teamService)

	// Wire services needed for background task processing
	if processor != nil {
		processor.SetCampaignGroupsService(campaignGroupsService)
		processor.SetEarningsService(earningsService)
		processor.SetNotificationsService(notificationsService)
	}

	usersService.SetPageVerificationsService(pageVerificationsService)
	usersService.SetPartyService(partiesService)
	usersService.SetFollowsService(followsService)
	partiesService.SetPageVerificationsService(pageVerificationsService)
	partiesService.SetFollowsService(followsService)
	partiesService.SetWalletService(partiesWalletService)
	partiesService.SetCampaignGroupsService(campaignGroupsService)
	bodiesService.SetPartiesService(partiesService)
	earningsService.SetPartiesService(partiesService)
	earningsService.SetUsersService(usersService)
	electionsService.SetPageVerificationsService(pageVerificationsService)
	electionsService.SetCampaignGroupsService(campaignGroupsService)

	notificationsHandler := notificationshandler.NewHandler(notificationsService, utilsInstance)
	authHandler := authhandler.NewHandler(authService, usersService, filesService, utilsInstance)
	bodiesHandler := bodieshandler.NewHandler(bodiesService, q, utilsInstance, rdb)
	partiesHandler := partieshandler.NewHandler(partiesService, bodiesService, auditService, permissionsService, filesService, utilsInstance, r2Svc, followsService, notificationsService)
	partiesWalletHandler := partieswallethandler.NewHandler(partiesWalletService, partiesService, notificationsService, auditService, utilsInstance)
	statesHandler := stateshandler.NewHandler(statesService, utilsInstance)
	senatorialDistrictsHandler := senatorialdistrictshandler.NewHandler(senatorialDistrictsService, bodiesService, q, utilsInstance)
	stateAssemblyConstituenciesHandler := stateassemblyconstituencieshandler.NewHandler(stateAssemblyConstituenciesService, bodiesService, q, utilsInstance)
	federalConstituenciesHandler := federalconstituencieshandler.NewHandler(federalConstituenciesService, bodiesService, q, utilsInstance)
	wardsHandler := wardshandler.NewHandler(wardsService, bodiesService, q, utilsInstance)
	pollingUnitsHandler := pollingunitshandler.NewHandler(pollingUnitsService, bodiesService, q, utilsInstance)
	officesHandler := officeshandler.NewHandler(officesService, auditService, utilsInstance)
	campaignGroupsHandler := campaigngroupshandler.NewHandler(campaignGroupsService, utilsInstance)
	controlCenterHandler := controlcenterhandler.NewHandler(controlCenterService, utilsInstance)
	electionGroupsHandler := electiongroupshandler.NewHandler(electionGroupsService, auditService, utilsInstance)
	electionStatsHandler := electionstatshandler.NewHandler(electionStatsService, electionGroupsService, statesService, bodiesService, wardsService, partiesService, permissionsService, pool, utilsInstance)
	electionsHandler := electionshandler.NewHandler(electionsService, usersService, auditService, utilsInstance, partiesService, electionGroupsService)
	usersHandler := usershandler.NewHandler(usersService, auditService, bodiesService, permissionsService, partiesService, filesService, utilsInstance)
	pageVerificationsHandler := pageverificationshandler.NewHandler(pageVerificationsService, utilsInstance)
	pollingUnitAssignmentsHandler := puassignmentshandler.NewHandler(pollingUnitAssignmentsService, usersService, pollingUnitUpdatesService, utilsInstance, earningsService, supervisorAssignmentsService, pollingUnitsService, electionsService)
	partyApplicationsHandler := partyapplicationshandler.NewHandler(partyApplicationsService, usersService, partiesService, permissionsService, campaignGroupsService, distributor, notificationsService, auditService, utilsInstance, electionGroupsService)
	pollingUnitUpdatesHandler := puupdateshandler.NewHandler(pollingUnitUpdatesService, utilsInstance, pollingUnitAssignmentsService, supervisorAssignmentsService, pollingUnitsService)
	pollingUnitResultsHandler := puresultshandler.NewHandler(pollingUnitResultsService, collationResultsService, utilsInstance, pollingUnitAssignmentsService, supervisorAssignmentsService, pollingUnitsService, electionsService, electionGroupsService, bodiesService, wardsService)
	supervisorAssignmentsHandler := supervisorassignmentshandler.NewHandler(supervisorAssignmentsService, utilsInstance)
	electionResultsHandler := electionresultshandler.NewHandler(pool, utilsInstance)
	seedHandler := seedhandler.NewHandler(seedService, distributor, utilsInstance)
	systemSettingsHandler := systemsettingshandler.NewHandler(q, rdb, utilsInstance)
	agentEarningsHandler := agentearningshandler.NewHandler(q, earningsService, utilsInstance)
	agentPerformanceHandler := agentperformancehandler.NewHandler(q, pool, usersService, utilsInstance)
	teamHandler := teamhandler.NewHandler(utilsInstance, pollingUnitAssignmentsService, supervisorAssignmentsService, teamService)
	referralsHandler := referralshandler.NewHandler(referralsService, utilsInstance)
	adminAgentPaymentsHandler := adminagentpaymentshandler.NewHandler(pool, utilsInstance)

	filesHandler := fileshandler.NewHandler(filesService, r2Svc, rdb, utilsInstance, usersService, partiesService, auditService)
	mediaAssetsSvc := mediaassetsservice.NewMediaAssetsService(q, r2AssetsSvc)
	mediaAssetsHandler := mediaassetshandler.NewHandler(mediaAssetsSvc, utilsInstance)
	simulationSvc := simulationservice.NewService(pool, rdb)
	processor.SetSimulationService(simulationSvc)
	processor.SetSeedService(seedService)
	simulationHandler := simulationhandler.NewHandler(simulationSvc, distributor, utilsInstance)

	// Callback triggered when an INEC result is scraped to enqueue background final result consensus calculation
	notifier := func(ctx context.Context, electionID int32, puID int32) {
		_ = distributor.DistributeTaskCalculateFinalResult(ctx, &worker.CalculateFinalResultPayload{
			ElectionID:    electionID,
			PollingUnitID: puID,
		})
	}

	// Initialize INEC Result Grabber service (with Gemini OCR and final result notifier) and its admin handler
	geminiKey := cfg.GeminiAPIKey
	inecGrabberService := inecgrabberservice.NewINECGrabberService(q, pool, rdb, r2Svc, electionsService, pollingUnitsService, geminiKey, notifier)
	processor.SetINECGrabberService(inecGrabberService)
	inecGrabberHandler := inecgrabberhandler.NewINECGrabberHandler(inecGrabberService, distributor, utilsInstance)

	// Core middleware
	mainRouter.Use(corsMiddleware)                     // Handles Cross-Origin Resource Sharing
	mainRouter.Use(middleware.RequestID)               // Injects a unique request ID into the context
	mainRouter.Use(middleware.RealIP)                  // Sets the real IP address from proxy headers (e.g. X-Forwarded-For)
	mainRouter.Use(requestLoggerMiddleware)            // Logs the start and end time of each HTTP request
	mainRouter.Use(apimiddleware.PrometheusMiddleware) // Tracks metrics for Prometheus (request duration, counts)
	mainRouter.Use(middleware.Recoverer)               // Recovers from panics without crashing the entire server
	mainRouter.Use(middleware.Compress(5))             // Compresses responses with gzip (level 5)

	// Swagger documentation (Dev only)
	if os.Getenv("ENV") != "production" {
		mainRouter.Get("/api/v1/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/api/v1/swagger/doc.json"),
		))
	}

	// API v1 routes
	mainRouter.Get(utils.ApiUrls.Root, handler.Root)         // Root endpoint
	mainRouter.Get(utils.ApiUrls.Health, handler.Health)     // Health check
	mainRouter.Get("/metrics", promhttp.Handler().ServeHTTP) // Prometheus metrics

	// for auths
	authChecksLimiter := apimiddleware.RateLimit(rdb, 30, time.Minute, "rate_limit:auth_checks")

	mainRouter.Post("/api/v1/auth/signup", authHandler.Signup)                                                   // Basic signup endpoint
	mainRouter.Post(utils.ApiUrls.Auth.SendSignupEmailOTP, authHandler.SendSignupEmailOTP)                       // Send email OTP
	mainRouter.Post(utils.ApiUrls.Auth.VerifySignupEmailOTP, authHandler.VerifySignupEmailOTP)                   // Verify email OTP
	mainRouter.Post("/api/v1/auth/forgot-password/email-otp", authHandler.SendForgotPasswordEmailOTP)            // Send forgot-password OTP
	mainRouter.With(authChecksLimiter).Post(utils.ApiUrls.Auth.CheckNin, authHandler.CheckNin)                   // Check NIN endpoint
	mainRouter.With(authChecksLimiter).Post(utils.ApiUrls.Auth.CheckUsername, authHandler.CheckUsername)         // Check Username endpoint
	mainRouter.With(authChecksLimiter).Post(utils.ApiUrls.Auth.CheckReferralCode, authHandler.CheckReferralCode) // Check Referral Code endpoint
	mainRouter.Post(utils.ApiUrls.Auth.Login, authHandler.Login)                                                 // Login endpoint
	mainRouter.Post(utils.ApiUrls.Auth.Logout, authHandler.Logout)                                               // Logout endpoint
	mainRouter.Post(utils.ApiUrls.Auth.Refresh, authHandler.Refresh)                                             // Refresh token endpoint
	mainRouter.Post(utils.ApiUrls.Auth.ChangePasswordByEmail, authHandler.ChangePasswordByEmail)                 // Change password by email endpoint
	mainRouter.Post(utils.ApiUrls.Auth.AdminLogin, authHandler.AdminLogin)                                       // Admin login endpoint
	mainRouter.Post(utils.ApiUrls.Auth.PartyLogin, authHandler.PartyLogin)                                       // Party login endpoint
	mainRouter.Post(utils.ApiUrls.Auth.SuperAdmin, usersHandler.MakeUserSuperAdmin)                              // Make superAdmin endpoint

	// for seeds
	mainRouter.Post("/api/v1/seed/users", seedHandler.SeedUsers)                                       // Seed users endpoint
	mainRouter.Post("/api/v1/seed/admins", seedHandler.SeedAdmins)                                     // Seed admins endpoint
	mainRouter.Post("/api/v1/seed/election-groups", seedHandler.SeedElectionGroups)                    // Seed election groups endpoint
	mainRouter.Post("/api/v1/seed/election-groups/set-today", seedHandler.SetElectionGroupDateToToday) // Set election group date to today endpoint
	mainRouter.Post("/api/v1/seed/election-instances", seedHandler.SeedElectionInstances)              // Seed election instances endpoint
	mainRouter.Post("/api/v1/seed/candidates/presidential", seedHandler.SeedPresidentialCandidates)    // Seed presidential candidate tickets
	mainRouter.Post("/api/v1/seed/candidates/governorship", seedHandler.SeedGovernorshipCandidates)    // Seed governorship candidate tickets
	mainRouter.Post("/api/v1/seed/candidates/senate", seedHandler.SeedSenateCandidates)                // Seed senatorial candidates
	mainRouter.Post("/api/v1/seed/candidates/house-of-reps", seedHandler.SeedHouseOfRepsCandidates)    // Seed house of reps candidates
	mainRouter.Post("/api/v1/seed/candidates/state-assembly", seedHandler.SeedStateAssemblyCandidates) // Seed state assembly candidates
	mainRouter.Post("/api/v1/seed/parties/leadership", seedHandler.SeedPartyLeadership)                // Seed party leadership endpoint
	mainRouter.Post("/api/v1/seed/campaign-groups/sync", seedHandler.SyncCampaignGroups)               // Sync campaign groups endpoint
	mainRouter.Post("/api/v1/seed/party-agent-applications", seedHandler.SeedPartyAgentApplications)   // Seed party agent applications endpoint
	mainRouter.Post("/api/v1/seed/flush-redis", seedHandler.FlushRedis)                                // Flush Redis cache endpoint

	// Banks
	mainRouter.Get("/api/v1/banks", usersHandler.GetBanks)

	// political & geographic bodies
	mainRouter.Get("/api/v1/getOccupations", bodiesHandler.GetOccupations)
	mainRouter.Get(utils.ApiUrls.Bodies.GetAll, bodiesHandler.GetCountries)
	mainRouter.Get(utils.ApiUrls.Bodies.GetStates, bodiesHandler.GetStates)
	mainRouter.Get(utils.ApiUrls.Bodies.GetCities, bodiesHandler.GetCities)
	mainRouter.Get(utils.ApiUrls.Bodies.GetSenatorialDistricts, senatorialDistrictsHandler.GetSenatorialDistricts)
	mainRouter.Get(utils.ApiUrls.Bodies.GetFederalConstituencies, federalConstituenciesHandler.GetFederalConstituencies)
	mainRouter.Get(utils.ApiUrls.Bodies.GetStateConstituencies, stateAssemblyConstituenciesHandler.GetStateConstituencies)
	mainRouter.Get(utils.ApiUrls.Bodies.GetLGAs, bodiesHandler.GetLGAs)
	mainRouter.Get(utils.ApiUrls.Bodies.GetWards, wardsHandler.GetWards)
	mainRouter.Get(utils.ApiUrls.Bodies.GetWardsPaginated, wardsHandler.GetWardsPaginated)
	mainRouter.Get(utils.ApiUrls.Bodies.GetPollingUnits, pollingUnitsHandler.GetPollingUnits)
	mainRouter.Get(utils.ApiUrls.Bodies.GetPollingUnitsPaginated, pollingUnitsHandler.GetPollingUnitsPaginated)
	mainRouter.Get(utils.ApiUrls.Bodies.GetPollingUnitsWithCapacity, pollingUnitsHandler.GetPollingUnitsWithCapacity)

	// election geo-results endpoints (geography joined with final results)
	mainRouter.Get("/api/v1/elections/results/states", electionResultsHandler.GetStatesWithResults)
	mainRouter.Get("/api/v1/elections/results/senatorial-districts", electionResultsHandler.GetSenatorialDistrictsWithResults)
	mainRouter.Get("/api/v1/elections/results/federal-constituencies", electionResultsHandler.GetFederalConstituenciesWithResults)
	mainRouter.Get("/api/v1/elections/results/state-constituencies", electionResultsHandler.GetStateConstituenciesWithResults)
	mainRouter.Get("/api/v1/elections/results/lgas", electionResultsHandler.GetLGAsWithResults)
	mainRouter.Get("/api/v1/elections/results/wards", electionResultsHandler.GetWardsWithResults)
	mainRouter.Get("/api/v1/elections/results/polling-units", electionResultsHandler.GetPollingUnitsWithResults)
	mainRouter.Get("/api/v1/elections/results/breakdown", electionResultsHandler.GetElectoralUnitsBreakdown)
	mainRouter.Get("/api/v1/elections/results/electoral-units", electionResultsHandler.GetElectoralUnitsBreakdown)

	// political parties public routes
	mainRouter.With(apimiddleware.OptionalAuthMiddleware(jwtSecret)).Get("/api/v1/parties/cards", partiesHandler.ListPartyCards)
	mainRouter.Get("/api/v1/parties/public", partiesHandler.ListPartiesPublic)
	mainRouter.Get("/api/v1/parties", partiesHandler.ListParties)
	mainRouter.Get("/api/v1/parties/{id}", partiesHandler.GetParty)
	mainRouter.Get("/api/v1/parties/{id}/accepting-applications", partiesHandler.GetPartyAcceptingStatus)
	mainRouter.With(apimiddleware.OptionalAuthMiddleware(jwtSecret)).Get("/api/v1/parties/{party_id}/{short_name}/profile", partiesHandler.GetPartyProfile)
	mainRouter.With(apimiddleware.OptionalAuthMiddleware(jwtSecret)).Get(utils.ApiUrls.Users.GetUserProfile, usersHandler.GetPublicProfile)
	mainRouter.Get("/api/v1/parties/{party_id}/home", partiesHandler.GetPartyHome)
	mainRouter.Get("/api/v1/parties/{party_id}/events", partiesHandler.ListPartyEvents)
	mainRouter.Get("/api/v1/parties/{party_id}/events/{event_id}", partiesHandler.GetPartyEvent)
	mainRouter.Get("/api/v1/parties/{id}/wallet", partiesWalletHandler.GetPartyWallet)
	mainRouter.Get("/api/v1/parties/{id}/positions", partiesHandler.ListPartyPositions)
	mainRouter.Get("/api/v1/parties/{id}/officials", partiesHandler.ListPartyOfficials)
	mainRouter.Get("/api/v1/parties/{id}/members", partiesHandler.ListPartyMembers)
	mainRouter.Get("/api/v1/parties/{id}/members/{user_id}/positions", partiesHandler.ListMemberPositions)

	// marketing plans (public — anyone can browse available plans)
	mainRouter.Get("/api/v1/plans", partiesHandler.GetPlans)

	// page verifications public routes
	mainRouter.Get("/api/v1/verifications/types", pageVerificationsHandler.ListVerificationTypes)
	mainRouter.Get("/api/v1/verifications/{pageType}/{pageID}", pageVerificationsHandler.GetPageVerifications)

	// Testing & recovery wallet provisioning (public/unauthenticated)
	mainRouter.Post("/api/v1/parties/wallets/provision-missing", partiesWalletHandler.ProvisionMissingPartyWallets)
	mainRouter.Post("/api/v1/users/wallets/provision-missing", usersHandler.ProvisionMissingUserWallets)

	// bodies national metrics (public)
	mainRouter.Get("/api/v1/bodies/metrics", bodiesHandler.GetNationalMetrics)

	// states public routes
	mainRouter.Get("/api/v1/states/{id}", statesHandler.GetState)

	// senatorial districts public routes
	mainRouter.Get("/api/v1/senatorial-districts/{id}", senatorialDistrictsHandler.GetSenatorialDistrict)

	// state assembly constituencies public routes
	mainRouter.Get("/api/v1/state-assembly-constituencies/{id}", stateAssemblyConstituenciesHandler.GetStateConstituency)

	// federal constituencies public routes
	mainRouter.Get("/api/v1/federal-constituencies/{id}", federalConstituenciesHandler.GetFederalConstituency)

	// wards public routes
	mainRouter.Get("/api/v1/wards/{id}", wardsHandler.GetWard)

	// polling units public routes
	mainRouter.Get("/api/v1/polling-units/{id}", pollingUnitsHandler.GetPollingUnit)

	// offices public routes
	mainRouter.Get("/api/v1/offices", officesHandler.ListOffices)
	mainRouter.Get("/api/v1/offices/{id}", officesHandler.GetOffice)

	// election groups public routes
	mainRouter.Get("/api/v1/election-groups", electionGroupsHandler.ListElectionGroups)
	mainRouter.Get("/api/v1/election-groups/{id}", electionGroupsHandler.GetElectionGroup)
	mainRouter.Get("/api/v1/election-groups/{id}/elections", electionGroupsHandler.ListGroupElections)

	// elections public routes (with optional auth to identify party_id for candidates)
	mainRouter.With(apimiddleware.OptionalAuthMiddleware(jwtSecret)).Get("/api/v1/elections", electionsHandler.ListElections)
	mainRouter.Get("/api/v1/elections/by-fake-id/{fake_id}", electionsHandler.GetElectionByFakeID)

	// file metadata — public reads (nil-safe: returns 503 when R2 is not configured)
	mainRouter.Get("/api/v1/files", fileRoute(utilsInstance, filesHandler, func(h *fileshandler.Handler) http.HandlerFunc { return h.ListFiles }))
	mainRouter.Get("/api/v1/files/{id}", fileRoute(utilsInstance, filesHandler, func(h *fileshandler.Handler) http.HandlerFunc { return h.GetFile }))

	// Admin protected routes
	mainRouter.Group(func(r chi.Router) {
		jwtSecret := ""
		if cfg != nil {
			jwtSecret = cfg.JWTSecret
		}
		r.Use(apimiddleware.AuthMiddleware(jwtSecret))
		r.Use(apimiddleware.RequireRole("admin", "super_admin"))

		r.Get("/api/v1/admin/dashboard", func(w http.ResponseWriter, r *http.Request) {
			utilsInstance.RespondSuccess(w, http.StatusOK, "Welcome to the Admin Dashboard!", nil)
		})

		r.Post("/api/v1/auth/roles/update", usersHandler.UpdateUserRoles)
		r.Post("/api/v1/bodies/recalculate", bodiesHandler.RecalculateBodyMetrics)
		r.Post("/api/v1/bodies/sync-electoral-units", bodiesHandler.SyncElectoralUnits)
		r.Post("/api/v1/bodies/sync-electoral-units-state-flow", bodiesHandler.SyncElectoralUnitsStateFlow)
		r.Get("/api/v1/bodies/sync-status", bodiesHandler.GetSyncStatus)

		// political parties admin mutations
		r.Post("/api/v1/parties", partiesHandler.CreateParty)
		r.Put("/api/v1/parties/{id}", partiesHandler.UpdateParty)
		r.Delete("/api/v1/parties/{id}", partiesHandler.DeleteParty)
		r.Put("/api/v1/admin/parties/{id}/verify", partiesHandler.TogglePartyVerification)
		// manual wallet creation for a party (in case auto-create failed)
		r.Post("/api/v1/parties/{id}/wallet", partiesWalletHandler.CreatePartyWalletHandler)
		// slot pricing settings
		r.Get("/api/v1/admin/settings/slot-price", partiesWalletHandler.GetGlobalSlotPrice)
		r.Put("/api/v1/admin/settings/slot-price", partiesWalletHandler.UpdateGlobalSlotPrice)

		// generic system settings
		r.Get("/api/v1/admin/settings/{key}", systemSettingsHandler.GetSystemSetting)
		r.Put("/api/v1/admin/settings/{key}", systemSettingsHandler.UpdateSystemSetting)

		// marketing plan admin mutations (plan data management is admin-only)
		r.Get("/api/v1/admin/agent-marketing-campaigns", partiesHandler.ListAllPartyMarketingCampaigns)
		r.Patch("/api/v1/admin/agent-marketing-campaigns/{id}/status", partiesHandler.UpdatePartyMarketingCampaignStatus)
		r.Delete("/api/v1/admin/agent-marketing-campaigns/{id}", partiesHandler.DeletePartyMarketingCampaign)
		r.Post("/api/v1/plans", partiesHandler.CreatePlan)
		r.Put("/api/v1/plans/{id}", partiesHandler.UpdatePlan)
		r.Delete("/api/v1/plans/{id}", partiesHandler.DeletePlan)

		// page verifications admin mutations
		r.Post("/api/v1/admin/verifications", pageVerificationsHandler.AssignVerification)
		r.Delete("/api/v1/admin/verifications", pageVerificationsHandler.RemoveVerification)

		// states admin mutations
		r.Post("/api/v1/states", statesHandler.CreateState)
		r.Put("/api/v1/states/{id}", statesHandler.UpdateState)
		r.Delete("/api/v1/states/{id}", statesHandler.DeleteState)

		// lgas admin mutations
		r.Post("/api/v1/lgas", bodiesHandler.CreateLGA)
		r.Put("/api/v1/lgas/{id}", bodiesHandler.UpdateLGA)
		r.Delete("/api/v1/lgas/{id}", bodiesHandler.DeleteLGA)

		// senatorial districts admin mutations
		r.Post("/api/v1/senatorial-districts", senatorialDistrictsHandler.CreateSenatorialDistrict)
		r.Put("/api/v1/senatorial-districts/{id}", senatorialDistrictsHandler.UpdateSenatorialDistrict)
		r.Delete("/api/v1/senatorial-districts/{id}", senatorialDistrictsHandler.DeleteSenatorialDistrict)

		// state assembly constituencies admin mutations
		r.Post("/api/v1/state-assembly-constituencies", stateAssemblyConstituenciesHandler.CreateStateConstituency)
		r.Put("/api/v1/state-assembly-constituencies/{id}", stateAssemblyConstituenciesHandler.UpdateStateConstituency)
		r.Delete("/api/v1/state-assembly-constituencies/{id}", stateAssemblyConstituenciesHandler.DeleteStateConstituency)

		// federal constituencies admin mutations
		r.Post("/api/v1/federal-constituencies", federalConstituenciesHandler.CreateFederalConstituency)
		r.Put("/api/v1/federal-constituencies/{id}", federalConstituenciesHandler.UpdateFederalConstituency)
		r.Delete("/api/v1/federal-constituencies/{id}", federalConstituenciesHandler.DeleteFederalConstituency)

		// wards admin mutations
		r.Post("/api/v1/wards", wardsHandler.CreateWard)
		r.Put("/api/v1/wards/{id}", wardsHandler.UpdateWard)
		r.Delete("/api/v1/wards/{id}", wardsHandler.DeleteWard)

		// polling units admin mutations
		r.Post("/api/v1/polling-units", pollingUnitsHandler.CreatePollingUnit)
		r.Put("/api/v1/polling-units/{id}", pollingUnitsHandler.UpdatePollingUnit)
		r.Delete("/api/v1/polling-units/{id}", pollingUnitsHandler.DeletePollingUnit)

		// offices admin mutations
		r.Post("/api/v1/offices", officesHandler.CreateOffice)
		r.Put("/api/v1/offices/{id}", officesHandler.UpdateOffice)
		r.Delete("/api/v1/offices/{id}", officesHandler.DeleteOffice)

		// election groups admin mutations
		r.Post("/api/v1/election-groups", electionGroupsHandler.CreateElectionGroup)
		r.Put("/api/v1/election-groups/{id}", electionGroupsHandler.UpdateElectionGroup)
		r.Delete("/api/v1/election-groups/{id}", electionGroupsHandler.DeleteElectionGroup)

		// elections admin mutations
		r.Post("/api/v1/elections/nationwide", electionsHandler.CreateNationwideElection)
		r.Post("/api/v1/elections/state", electionsHandler.CreateStateElection)
		r.Post("/api/v1/elections/senatorial-district", electionsHandler.CreateSenatorialDistrictElection)
		r.Post("/api/v1/elections/federal-constituency", electionsHandler.CreateFederalConstituencyElection)
		r.Post("/api/v1/elections/state-constituency", electionsHandler.CreateStateConstituencyElection)
		r.Post("/api/v1/elections/lga", electionsHandler.CreateLgaElection)
		r.Post("/api/v1/elections/ward", electionsHandler.CreateWardElection)
		r.Put("/api/v1/elections/bulk-group", electionsHandler.BulkUpdateElectionGroup)
		r.Delete("/api/v1/elections/bulk", electionsHandler.BulkDeleteElections)
		r.Put("/api/v1/elections/{id}", electionsHandler.UpdateElection)
		r.Delete("/api/v1/elections/{id}", electionsHandler.DeleteElection)

		// referrals admin mutations
		r.Post("/api/v1/admin/referrals", referralsHandler.CreateReferral)
		r.Get("/api/v1/admin/referrals", referralsHandler.ListReferrals)
		r.Get("/api/v1/admin/referrals/{id}", referralsHandler.GetReferral)
		r.Put("/api/v1/admin/referrals/{id}", referralsHandler.UpdateReferral)

		// INEC result grabber admin endpoints
		r.Get("/api/v1/admin/inec-result-grabbers", inecGrabberHandler.ListGrabbers)
		r.Get("/api/v1/admin/inec-result-grabbers/discover-elections", inecGrabberHandler.DiscoverElections)
		r.Post("/api/v1/admin/inec-result-grabbers/sync-lga-ward-ids", inecGrabberHandler.SyncLGAWardMongoIDs)
		r.Get("/api/v1/admin/inec-result-grabbers/{id}/preview-elections", inecGrabberHandler.PreviewElections)
		r.Post("/api/v1/admin/inec-result-grabbers/{id}/sync", inecGrabberHandler.SyncGrabber)
		r.Post("/api/v1/admin/inec-result-grabbers/{id}/toggle-pause", inecGrabberHandler.TogglePause)
		r.Get("/api/v1/admin/inec-result-grabber-logs", inecGrabberHandler.ListAllLogs)
		r.Get("/api/v1/admin/inec-result-grabbers/{id}/logs", inecGrabberHandler.ListLogs)
		r.Get("/api/v1/admin/unmatched-polling-unit-results", inecGrabberHandler.ListUnmatchedResults)
		r.Post("/api/v1/admin/unmatched-polling-unit-results/{id}/resolve", inecGrabberHandler.ResolveUnmatchedResult)
		r.Post("/api/v1/admin/inec-e-ec8a", inecGrabberHandler.SubmitMockEEc8a)

		// media assets & folders (admin only)
		r.Get("/api/v1/admin/assets/folders", mediaAssetsHandler.ListFolders)
		r.Post("/api/v1/admin/assets/folders", mediaAssetsHandler.CreateFolder)
		r.Get("/api/v1/admin/assets/folders/{id}", mediaAssetsHandler.GetFolder)
		r.Delete("/api/v1/admin/assets/folders/{id}", mediaAssetsHandler.DeleteFolder)

		r.Get("/api/v1/admin/assets", mediaAssetsHandler.ListAssets)
		r.Get("/api/v1/admin/assets/{id}", mediaAssetsHandler.GetAsset)
		r.Post("/api/v1/admin/assets/upload-url", mediaAssetsHandler.GetUploadPresignedURL)
		r.Post("/api/v1/admin/assets/confirm", mediaAssetsHandler.ConfirmUpload)
		r.Delete("/api/v1/admin/assets/{id}", mediaAssetsHandler.DeleteAsset)
		r.Post("/api/v1/admin/assets/sync", mediaAssetsHandler.SyncR2)

		// election simulation (admin only)
		r.Post("/api/v1/admin/simulation/updates/stats", simulationHandler.GetStats)
		r.Post("/api/v1/admin/simulation/updates/run", simulationHandler.RunFullDayDemo)
		r.Get("/api/v1/admin/simulation/updates/status", simulationHandler.GetJobStatus)
		r.Post("/api/v1/admin/simulation/updates/reset", simulationHandler.ResetUpdates)
		r.Post("/api/v1/admin/simulation/agents/reset", simulationHandler.ResetAgentsAndSupervisors)
		r.Post("/api/v1/admin/simulation/results/stats", simulationHandler.GetResultsStats)
		r.Post("/api/v1/admin/simulation/results/run", simulationHandler.RunResultsSimulation)
		r.Post("/api/v1/admin/simulation/results/reset", simulationHandler.ResetResultsSimulation)
		r.Post("/api/v1/admin/simulation/results/truncate-all", simulationHandler.TruncateAllResults)
		r.Post("/api/v1/admin/simulation/results/rebuild-rollups", simulationHandler.RebuildElectionRollups)
		r.Post("/api/v1/admin/seed/approved-party-agents", seedHandler.SeedApprovedPartyAgents)
	})

	// Auth-only routes (any authenticated user, regardless of role)
	mainRouter.Group(func(r chi.Router) {
		jwtSecret := ""
		if cfg != nil {
			jwtSecret = cfg.JWTSecret
		}
		r.Use(apimiddleware.AuthMiddleware(jwtSecret))

		// any logged-in user can request an upload URL and confirm their upload
		r.Post("/api/v1/files/upload-url", fileRoute(utilsInstance, filesHandler, func(h *fileshandler.Handler) http.HandlerFunc { return h.GenerateUploadURL }))
		r.Post("/api/v1/files/{id}/confirm", fileRoute(utilsInstance, filesHandler, func(h *fileshandler.Handler) http.HandlerFunc { return h.ConfirmUpload }))
		r.Delete("/api/v1/files/{id}", fileRoute(utilsInstance, filesHandler, func(h *fileshandler.Handler) http.HandlerFunc { return h.DeleteFile }))

		// users routes
		r.Get(utils.ApiUrls.Users.GetMe, usersHandler.GetMe)
		r.Put(utils.ApiUrls.Users.UpdateProfile, usersHandler.UpdateProfile)
		r.Get("/api/v1/user_preferences", usersHandler.GetUserPreferences)
		r.Put("/api/v1/user_preferences", usersHandler.UpdateUserPreferences)
		r.Patch("/api/v1/auth/onboarding", authHandler.CompleteOnboarding) // Complete onboarding step
		r.Get(utils.ApiUrls.Users.ListUsers, usersHandler.ListUsers)
		r.Get(utils.ApiUrls.Users.SearchUsers, usersHandler.SearchUsers)
		r.Put("/api/v1/admin/users/{id}", usersHandler.AdminUpdateUser)
		r.Get("/api/v1/admin/users/{id}/more-info", usersHandler.AdminGetUserMoreInfo)
		r.Put("/api/v1/admin/users/{id}/more-info", usersHandler.AdminUpdateUserMoreInfo)
		r.Delete("/api/v1/admin/users/{id}", usersHandler.DeleteUserAccount)
		r.Get("/api/v1/admin/users/{id}/phones", usersHandler.GetUserPhoneNumbers)
		r.Put("/api/v1/admin/users/{id}/phones", usersHandler.UpdateUserPhoneNumbers)
		r.Delete("/api/v1/admin/users/phones", usersHandler.DeleteUserPhoneNumber)
		r.Delete("/api/v1/admin/users/phones/{id}", usersHandler.DeleteUserPhoneNumber)
		r.Get("/api/v1/users/me/wallet", usersHandler.GetMyWallet)
		r.Get("/api/v1/users/me/wallet/transactions", usersHandler.ListMyWalletTransactions)
		r.Post("/api/v1/users/me/wallet/withdraw", usersHandler.WithdrawFromUserWallet)
		r.Post("/api/v1/users/me/referral-code", usersHandler.GenerateReferralCode)
		r.Get("/api/v1/users/me/referrals", referralsHandler.ListMyReferrals)
		r.Get("/api/v1/referrals/stats", referralsHandler.GetReferralStats)
		r.Get("/api/v1/referrals", referralsHandler.ListReferredUsers)
		r.Post("/api/v1/users/{id}/wallet", usersHandler.CreateUserWalletHandler)
		r.Post("/api/v1/auth/register-candidate", authHandler.RegisterCandidatePlaceholder)

		r.Post("/api/v1/parties/{id}/join-hierarchy", partiesHandler.JoinPartyHierarchy)
		r.Post("/api/v1/parties/{id}/leave", partiesHandler.LeaveParty)
		r.Post("/api/v1/parties/{id}/follow", partiesHandler.FollowParty)
		r.Post("/api/v1/parties/{id}/unfollow", partiesHandler.UnfollowParty)
		r.Get("/api/v1/parties/{id}/agent-targets", partiesHandler.GetAgentAcquisitionTargets)
		r.Get("/api/v1/parties/{id}/agent-marketing-campaigns", partiesHandler.GetPartyMarketingCampaigns)

		// polling unit assignments routes
		r.Get("/api/v1/polling-unit-assignments", pollingUnitAssignmentsHandler.ListAssignments)
		r.Get("/api/v1/polling-unit-assignments/my-assignment", pollingUnitAssignmentsHandler.GetMyAssignment)
		r.Get("/api/v1/polling-unit-assignments/{id}", pollingUnitAssignmentsHandler.GetAssignment)
		r.Delete("/api/v1/polling-unit-assignments/{id}", pollingUnitAssignmentsHandler.DeleteAssignment)

		// supervisor assignments
		r.Get("/api/v1/supervisor-assignments", supervisorAssignmentsHandler.GetSupervisorAssignments)

		// party applications routes
		r.Post("/api/v1/party-applications", partyApplicationsHandler.SubmitApplication)
		r.Post("/api/v1/party-applications/supervisor", partyApplicationsHandler.SubmitSupervisorApplication)
		r.Get("/api/v1/party-applications", partyApplicationsHandler.ListApplications)
		r.Post("/api/v1/party-applications/batch-approve", partyApplicationsHandler.BatchApproveApplications)
		r.Get("/api/v1/party-applications/{id}", partyApplicationsHandler.GetApplication)
		r.Post("/api/v1/party-applications/{id}/approve", partyApplicationsHandler.ApproveApplication)
		r.Post("/api/v1/party-applications/{id}/reject", partyApplicationsHandler.RejectApplication)
		r.Post("/api/v1/party-applications/{id}/cancel", partyApplicationsHandler.CancelApplication)
		r.Post("/api/v1/party-applications/change-role", partyApplicationsHandler.ChangeAgentRole)
		r.Delete("/api/v1/party-applications/agents/{id}", partyApplicationsHandler.RevokeAgent)

		// campaign groups routes
		r.Get("/api/v1/campaign-groups/my-groups", campaignGroupsHandler.GetMyCampaignGroups)
		r.Post("/api/v1/campaign-groups/find", campaignGroupsHandler.FindCampaignGroup)

		// campaign groups routes (authorized operatives & party/global admins only)
		campaignGroupAccess := apimiddleware.RequireCampaignGroupAccess(campaignGroupsService, utilsInstance)
		r.Group(func(campaignGroupRouter chi.Router) {
			campaignGroupRouter.Use(campaignGroupAccess)
			campaignGroupRouter.Get("/api/v1/campaign-groups/{id}", campaignGroupsHandler.GetCampaignGroup)
			campaignGroupRouter.Get("/api/v1/campaign-groups/{id}/members", campaignGroupsHandler.GetGroupMembers)
			campaignGroupRouter.Post("/api/v1/campaign-groups/{id}/sync-officials", campaignGroupsHandler.SyncGroupOfficials)
		})

		// polling unit updates routes
		r.Post("/api/v1/polling-unit-updates", pollingUnitUpdatesHandler.CreateUpdate)
		r.Get("/api/v1/polling-unit-updates", pollingUnitUpdatesHandler.ListUpdates)
		r.Get("/api/v1/polling-unit-updates/latest", pollingUnitUpdatesHandler.GetMyLatestUpdate)
		r.Get("/api/v1/polling-unit-updates/issues", pollingUnitUpdatesHandler.ListActiveIssues)

		// control center routes (super_admin & paid control_center_access members only)
		controlCenterAccess := apimiddleware.RequireControlCenterAccess(partiesService, controlCenterService, utilsInstance)
		r.Group(func(controlCenterRouter chi.Router) {
			controlCenterRouter.Use(controlCenterAccess)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/polling-unit-updates/news-lead", controlCenterHandler.GetNewsLead)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/polling-unit-updates/feed", controlCenterHandler.GetPollingUnitUpdatesFeed)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/incidents", controlCenterHandler.GetIncidents)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded", controlCenterHandler.GetFinalUploadedResults)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/summary", controlCenterHandler.GetResultsUploadedSummary)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/flagged-summary", controlCenterHandler.GetFlaggedSummary)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results/summary", controlCenterHandler.GetCollationResultsSummary)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results/state-breakdown", controlCenterHandler.GetCollationStateBreakdown)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results/rollup-comparison", controlCenterHandler.GetCollationRollupComparison)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results/not-uploaded", controlCenterHandler.GetCollationAreasNotUploaded)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results/supervisors", controlCenterHandler.GetCollationSupervisors)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/collation-results", controlCenterHandler.GetCollationResults)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/party-totals", controlCenterHandler.GetResultsUploadedPartyTotals)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/result-figures/overview", controlCenterHandler.GetResultFiguresOverview)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/inec", controlCenterHandler.GetInecUploadedResults)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/inec-not-uploaded", controlCenterHandler.GetInecNotUploadedPollingUnits)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/agents-not-uploaded", controlCenterHandler.GetAgentsNotUploaded)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/results-uploaded/pu-details", controlCenterHandler.GetPollingUnitResultDetails)
			controlCenterRouter.Get("/api/v1/control-center/parties/{party_id}/polling-units/agents", controlCenterHandler.GetPollingUnitAgents)
		})

		// polling unit results routes
		r.Post("/api/v1/polling-unit-results", pollingUnitResultsHandler.SubmitResult)
		r.Patch("/api/v1/polling-unit-results/{id}/video", pollingUnitResultsHandler.AttachResultVideo)
		r.Get("/api/v1/polling-unit-results", pollingUnitResultsHandler.ListResults)
		r.Get("/api/v1/polling-unit-final-results", pollingUnitResultsHandler.ListFinalResults)
		r.Get("/api/v1/collation-results/mine", pollingUnitResultsHandler.ListMyCollationResults)
		r.Get("/api/v1/result-figures", pollingUnitResultsHandler.GetResultFigures)

		// Notifications routes (User)
		r.Get("/api/v1/notifications", notificationsHandler.ListUserNotifications)
		r.Get("/api/v1/notifications/unread-count", notificationsHandler.GetUnreadCount)
		r.Patch("/api/v1/notifications/{id}/read", notificationsHandler.MarkAsRead)
		r.Patch("/api/v1/notifications/mark-all-read", notificationsHandler.MarkAllAsRead)
		r.Delete("/api/v1/notifications/{id}", notificationsHandler.DeleteNotification)

		// Notification Preferences
		r.Get("/api/v1/users/me/notification-preferences", notificationsHandler.GetPreferences)
		r.Put("/api/v1/users/me/notification-preferences", notificationsHandler.UpdatePreferences)

		// Party Notifications (for party members & officials)
		r.Get("/api/v1/parties/{id}/notifications", notificationsHandler.ListPartyNotifications)
		r.Get("/api/v1/parties/{id}/notifications/unread-count", notificationsHandler.GetPartyUnreadCount)
		r.Patch("/api/v1/parties/{id}/notifications/{notification_id}/read", notificationsHandler.MarkPartyNotificationAsRead)

		// Party Admins (protected: platform admins, party admins, and members with position)
		r.Get("/api/v1/parties/{id}/admins", partiesHandler.ListPartyAdmins)
	})

	// Party-admin routes: authenticated users with role=party_admin AND roleLevel=admin
	mainRouter.Group(func(r chi.Router) {
		jwtSecret := ""
		if cfg != nil {
			jwtSecret = cfg.JWTSecret
		}
		r.Use(apimiddleware.AuthMiddleware(jwtSecret))
		r.Use(apimiddleware.RequireRole("party_admin", "super_party_admin", "admin", "super_admin"))

		// party candidate nomination
		r.Post("/api/v1/elections/{id}/field-candidate", electionsHandler.FieldPartyCandidate)
		r.Post("/api/v1/elections/{id}/unfield-candidate", electionsHandler.UnfieldPartyCandidate)

		// party readiness overview (party admins only)
		r.Get("/api/v1/parties/{id}/readiness", partiesHandler.GetPartyReadiness)

		// party agent coverage breakdown (party admins only)
		r.Get("/api/v1/elections/agent-coverage/breakdown", electionStatsHandler.GetAgentCoverageBreakdown)

		// party treasury, slots & allowance management (party admins only)
		r.Post("/api/v1/parties/{id}/wallet/withdraw", partiesWalletHandler.WithdrawFromPartyWallet)
		r.Post("/api/v1/parties/{id}/wallet/deposit-test", partiesWalletHandler.Deposit)
		r.Post("/api/v1/parties/{id}/slots/buy", partiesWalletHandler.BuySlots)
		r.Post("/api/v1/parties/{id}/agent-payment-deposits", partiesHandler.DepositAllowance)
		r.Put("/api/v1/parties/{id}/agent-payment-allocations", partiesHandler.UpdateAgentPaymentAllocationKobo)
		r.Patch("/api/v1/parties/{id}/agent-targets", partiesHandler.UpdateAgentAcquisitionTargets)

		// party marketing campaigns creation (party admins only)
		r.Post("/api/v1/parties/{id}/agent-marketing-campaigns", partiesHandler.CreatePartyMarketingCampaign)

		// party admins can view their own party's wallet transaction ledger
		r.Get("/api/v1/parties/{id}/wallet/transactions", partiesWalletHandler.ListPartyWalletTransactions)

		// party positions and officials mutations
		r.Post("/api/v1/parties/{id}/positions", partiesHandler.CreatePartyCustomPosition)
		r.Put("/api/v1/parties/{id}/positions/{position_id}", partiesHandler.UpdatePartyCustomPosition)
		r.Delete("/api/v1/parties/{id}/positions/{position_id}", partiesHandler.DeletePartyCustomPosition)
		r.Post("/api/v1/parties/{id}/officials", partiesHandler.AssignPartyOfficial)
		r.Patch("/api/v1/parties/{id}/officials/{assignment_id}/vacate", partiesHandler.VacatePositionAssignment)

		// party member suspension & reactivation
		r.Get("/api/v1/parties/{id}/members/suspended", partiesHandler.ListSuspendedPartyMembers)
		r.Post("/api/v1/parties/{id}/members/{user_id}/suspend", partiesHandler.SuspendPartyMember)
		r.Post("/api/v1/parties/{id}/members/{user_id}/unsuspend", partiesHandler.UnsuspendPartyMember)

		// party member block & unblock
		r.Get("/api/v1/parties/{id}/members/blocked", partiesHandler.ListBlockedPartyMembers)
		r.Post("/api/v1/parties/{id}/members/{user_id}/block", partiesHandler.BlockPartyUser)
		r.Post("/api/v1/parties/{id}/members/{user_id}/unblock", partiesHandler.UnblockPartyUser)

		// party applications recommendations (party admins only)
		r.Get("/api/v1/party-applications/recommendations", partyApplicationsHandler.GetPollingUnitRecommendations)
	})

	// Agent earnings routes (authenticated users)
	mainRouter.Group(func(r chi.Router) {
		jwtSecret := ""
		if cfg != nil {
			jwtSecret = cfg.JWTSecret
		}
		r.Use(apimiddleware.AuthMiddleware(jwtSecret))

		// Admins/party_admins: trigger calculation, list, approve, mark paid
		r.Get("/api/v1/agent-performance", agentPerformanceHandler.GetAgentPerformance)
		r.Get("/api/v1/team/members", teamHandler.GetTeamMembers)
		r.Post("/api/v1/agents/change-role", partyApplicationsHandler.ChangeAgentRole)
		r.Delete("/api/v1/agents/{id}", partyApplicationsHandler.RevokeAgent)
		r.Post("/api/v1/agent-earnings/calculate/{assignment_id}", agentEarningsHandler.CalculateEarnings)
		r.Post("/api/v1/agent-earnings/request-payout", agentEarningsHandler.RequestPayout)
		r.Post("/api/v1/agent-earnings/assignments/{id}/request-payout", agentEarningsHandler.RequestPayout)
		r.Get("/api/v1/agent-earnings/potential-payout", agentEarningsHandler.GetPotentialPayout)
		r.Get("/api/v1/agent-earnings/estimate-payout", agentEarningsHandler.EstimatePotentialPayout)
		r.Get("/api/v1/agent-earnings", agentEarningsHandler.ListEarnings)
		r.Get("/api/v1/agent-earnings/{id}", agentEarningsHandler.GetEarnings)
		r.Get("/api/v1/agent-earnings/assignment/{assignment_id}", agentEarningsHandler.GetEarningsByAssignment)
		r.Patch("/api/v1/agent-earnings/{id}/approve", agentEarningsHandler.ApproveEarnings)
		r.Patch("/api/v1/agent-earnings/{id}/mark-paid", agentEarningsHandler.MarkPaid)

		// Admin Agent Payments routes
		r.Get("/api/v1/admin/agent-payments/overview", adminAgentPaymentsHandler.GetOverview)
		r.Get("/api/v1/admin/agent-payments/election-pay", adminAgentPaymentsHandler.ListElectionPay)
		r.Post("/api/v1/admin/agent-payments/election-pay/{id}/pay", adminAgentPaymentsHandler.PayElectionEarnings)
		r.Get("/api/v1/admin/agent-payments/referral-pay", adminAgentPaymentsHandler.ListReferralPay)
		r.Post("/api/v1/admin/agent-payments/referral-pay/{id}/pay", adminAgentPaymentsHandler.PayReferralEarnings)
		r.Post("/api/v1/admin/agent-payments/pay-all", adminAgentPaymentsHandler.PayAll)
	})

	// Also register on mainRouter for flexibility
	mainRouter.Get("/api/v1/admin/agent-payments/overview", adminAgentPaymentsHandler.GetOverview)
	mainRouter.Get("/api/v1/admin/agent-payments/election-pay", adminAgentPaymentsHandler.ListElectionPay)
	mainRouter.Post("/api/v1/admin/agent-payments/election-pay/{id}/pay", adminAgentPaymentsHandler.PayElectionEarnings)
	mainRouter.Get("/api/v1/admin/agent-payments/referral-pay", adminAgentPaymentsHandler.ListReferralPay)
	mainRouter.Post("/api/v1/admin/agent-payments/referral-pay/{id}/pay", adminAgentPaymentsHandler.PayReferralEarnings)
	mainRouter.Post("/api/v1/admin/agent-payments/pay-all", adminAgentPaymentsHandler.PayAll)

	return mainRouter
}

// fileRoute returns an http.HandlerFunc that is nil-safe: when the files handler
// is not initialized (i.e. R2 credentials are absent) it responds with 503.
func fileRoute(
	u *utils.Utils,
	h *fileshandler.Handler,
	picker func(*fileshandler.Handler) http.HandlerFunc,
) http.HandlerFunc {
	if h == nil {
		return func(w http.ResponseWriter, r *http.Request) {
			u.RespondError(w, http.StatusServiceUnavailable, "File storage is not configured")
		}
	}

	return picker(h)
}

// corsMiddleware handles Cross-Origin Resource Sharing with credentials support
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Configure allowed origins (add more as needed)
		// allowedOrigins := map[string]bool{
		// 	"https://free9ja.com":       true,
		// 	"https://www.free9ja.com":   true,
		// 	"https://admin.free9ja.com": true,
		// 	"http://localhost:3001":     true,
		// }

		// Set dynamic allowed origin based on request origin
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		// Always include Vary: Origin header when using a dynamic origin
		// This prevents caching and ensures the correct origin is used
		w.Header().Set("Vary", "Origin")

		// set access control allow credentials
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Set allowed methods
		w.Header().Set(
			"Access-Control-Allow-Methods",
			strings.Join([]string{http.MethodOptions, http.MethodPost, http.MethodGet, http.MethodPut, http.MethodDelete}, ", "),
		)

		// Set allowed headers
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Cookie, X-Frontend-App")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}

// requestLoggerMiddleware injects a request-scoped logger into the context
// and logs the start and end of HTTP requests.
func requestLoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := middleware.GetReqID(r.Context())
		if reqID == "" {
			reqID = "unknown"
		}

		frontendApp := r.Header.Get("X-Frontend-App")
		if frontendApp == "" {
			frontendApp = "unknown"
		}

		// Create a child logger with the request_id, component, and frontend app
		log := slog.Default().With(
			"request_id", reqID,
			"component", logger.ComponentRouter,
			"app", frontendApp,
		)

		// Inject into context
		ctx := logger.WithContext(r.Context(), log)

		// Injects the http remote ip address and user agent to the context
		// these metadata will be used for auditing purposes
		ctx = audit.WithRequestMetadata(ctx, r.RemoteAddr, r.UserAgent())

		// updates the request to use the currently updated context with all the information attached
		// we attached the logger and the audit metadata to the context
		r = r.WithContext(ctx)

		// We need to wrap the response writer to get the status code
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		start := time.Now()

		defer func() {
			log.Info(logger.EventHTTPRequest,
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration", time.Since(start).String(),
				"ip", r.RemoteAddr,
			)
		}()

		next.ServeHTTP(ww, r)
	})
}
