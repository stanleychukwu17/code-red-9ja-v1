package inecgrabber

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	r2service "free9ja/api/internal/service/r2"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func cleanStr(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'\`)
	return strings.TrimSpace(s)
}

func isDevEnv() bool {
	return config.Load().Env == "development"
}

type ResultNotifierFunc func(ctx context.Context, electionID int32, pollingUnitID int32)

type ElectionLookup interface {
	GetElectionByID(ctx context.Context, id int32) (queries.ElectionDetails, error)
}

type PollingUnitLookup interface {
	GetPollingUnitByID(ctx context.Context, id int32) (queries.PollingUnit, error)
}

type INECGrabberService struct {
	queries             *queries.Queries
	pool                *pgxpool.Pool
	rdb                 *redis.Client
	r2Svc               *r2service.R2Service
	electionsService    ElectionLookup
	pollingUnitsService PollingUnitLookup
	client              *http.Client
	geminiAPIKey        string
	resultNotifier      ResultNotifierFunc
}

func NewINECGrabberService(
	q *queries.Queries,
	pool *pgxpool.Pool,
	rdb *redis.Client,
	r2Svc *r2service.R2Service,
	electionsSvc ElectionLookup,
	pollingUnitsSvc PollingUnitLookup,
	geminiAPIKey string,
	notifier ResultNotifierFunc,
) *INECGrabberService {
	return &INECGrabberService{
		queries:             q,
		pool:                pool,
		rdb:                 rdb,
		r2Svc:               r2Svc,
		electionsService:    electionsSvc,
		pollingUnitsService: pollingUnitsSvc,
		geminiAPIKey:        geminiAPIKey,
		resultNotifier:      notifier,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type SyncOptions struct {
	UploadToR2 *bool `json:"upload_to_r2"`
	AIExtract  *bool `json:"ai_extract"`
	Force      *bool `json:"force"`
}

type INECAPIConfig struct {
	BaseURL             string        `json:"base_url"`
	SyncIntervalMinutes int           `json:"sync_interval_minutes"`
	ActiveSyncDaysLimit int           `json:"active_sync_days_limit"`
	UploadToR2Default   bool          `json:"upload_to_r2_default"`
	AIExtractDefault    bool          `json:"ai_extract_default"`
	SaveToLocalDefault  bool          `json:"save_to_local_default"`
	Endpoints           INECEndpoints `json:"endpoints"`
}

type INECEndpoints struct {
	Elections    string `json:"elections"`
	LGAs         string `json:"lgas"`
	StateLGAs    string `json:"state_lgas"`
	PollingUnits string `json:"polling_units"`
}

type INECElectionsResponse struct {
	Success bool           `json:"success"`
	Data    []INECElection `json:"data"`
}

type INECElection struct {
	ID           string     `json:"_id"`
	FullName     string     `json:"full_name"`
	ElectionDate string     `json:"election_date"`
	DomainID     int        `json:"domain_id"`
	DomainType   string     `json:"domain_type"`
	Domain       INECDomain `json:"domain"`
	State        *INECState `json:"state"`
}

type INECDomain struct {
	ID   string `json:"_id"`
	Name string `json:"name"`
}

type INECState struct {
	ID   int64  `json:"state_id"`
	Name string `json:"name"`
}

type INECLGAsResponse struct {
	Success bool      `json:"success"`
	Data    []INECLGA `json:"data"`
}

type INECNestedLGA struct {
	ID    string `json:"_id"`
	Name  string `json:"name"`
	Code  string `json:"code"`
	LGAID int32  `json:"lga_id"`
}

type INECLGA struct {
	ID    string         `json:"_id"`
	Name  string         `json:"name"`
	LGA   *INECNestedLGA `json:"lga"`
	Wards []INECWard     `json:"wards"`
}

type INECWard struct {
	ID     string `json:"_id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	WardID int32  `json:"ward_id"`
}

type INECPUsResponse struct {
	Success bool     `json:"success"`
	Data    []INECPU `json:"data"`
}

type INECPU struct {
	ID          string        `json:"_id"`
	Name        string        `json:"name"`
	Code        string        `json:"code"`
	PUCode      string        `json:"pu_code"`
	Ward        *INECWard     `json:"ward"`
	Document    *INECDocument `json:"document"`
	PollingUnit *INECPUNested `json:"polling_unit"`
}

type INECPUNested struct {
	ID     string    `json:"_id"`
	Name   string    `json:"name"`
	PUCode string    `json:"pu_code"`
	Ward   *INECWard `json:"ward"`
}

type INECDocument struct {
	URL string `json:"url"`
}

// GetINECAPIConfig returns the INEC IReV base URL, sync schedule settings, feature flags, and endpoint templates.
func (s *INECGrabberService) GetINECAPIConfig(ctx context.Context) (INECAPIConfig, error) {
	// Load app settings (R2 upload, local save, and AI extraction)
	appCfg := config.Load()
	return INECAPIConfig{
		BaseURL:             strings.TrimRight(cleanStr(appCfg.INECAPIBaseURL), "/"),
		SyncIntervalMinutes: 15, // How often the background cron checks for new INEC uploads
		ActiveSyncDaysLimit: 14, // Keep syncing an election for up to 14 days after election_date
		UploadToR2Default:   appCfg.INECUploadToR2,
		AIExtractDefault:    appCfg.INECAIExtract,
		SaveToLocalDefault:  appCfg.INECSaveToLocal && isDevEnv(), // Local disk caching is dev-only
		Endpoints: INECEndpoints{
			Elections:    "/elections?election_type={inec_election_type_id}",
			LGAs:         "/elections/{election_id}/lga",
			StateLGAs:    "/elections/{election_id}/lga/state/{state_id}",
			PollingUnits: "/elections/{election_id}/pus?ward={ward_id}",
		},
	}, nil
}

// Stop if the grabber is paused or already done, unless force is true.
func validateGrabberSync(ElectionG queries.GetINECResultGrabberByIDRow, opts SyncOptions) error {
	if ElectionG.SyncStatus == "paused" && (opts.Force == nil || !*opts.Force) {
		return fmt.Errorf("This INEC result grabber is currently paused. Resume it to allow syncing.")
	}

	if ElectionG.SyncStatus == "completed" && (opts.Force == nil || !*opts.Force) {
		return fmt.Errorf("This INEC result grabber has already completed all polling unit results for this election.")
	}

	return nil
}

// ValidateSync checks whether a grabber exists and is eligible to start a sync run.
func (s *INECGrabberService) ValidateSync(ctx context.Context, grabberID int64, opts SyncOptions) error {
	ElectionG, err := s.queries.GetINECResultGrabberByID(ctx, grabberID)
	if err != nil {
		return fmt.Errorf("grabber not found: %w", err)
	}
	return validateGrabberSync(ElectionG, opts)
}

// SyncGrabber runs an INEC result sync for the given grabber ID: it validates status/options,
// executes the upstream scrape via executeSync, updates grabber metrics/status, and records a run log.
func (s *INECGrabberService) SyncGrabber(ctx context.Context, grabberID int64, opts SyncOptions) (*queries.InecResultGrabberLog, error) {
	// Track execution start time for the sync run audit log
	startTime := time.Now()

	// Load the grabber config along with its linked election metadata
	ElectionG, err := s.queries.GetINECResultGrabberByID(ctx, grabberID)
	if err != nil {
		slog.Error("INEC grabber not found", "grabber_id", grabberID, "err", err)
		return nil, fmt.Errorf("grabber not found: %w", err)
	}

	slog.Info("INEC SyncGrabber service starting run", "grabber_id", grabberID, "election_id", ElectionG.ElectionID, "election_group_id", ElectionG.ElectionGroupID, "scope", ElectionG.Scope, "sync_status", ElectionG.SyncStatus, "upload_to_r2", opts.UploadToR2, "ai_extract", opts.AIExtract, "force", opts.Force)

	// Check if paused or completed and force is not requested (do NOT insert log records)
	if err := validateGrabberSync(ElectionG, opts); err != nil {
		slog.Warn("INEC SyncGrabber skipped", "grabber_id", grabberID, "sync_status", ElectionG.SyncStatus, "reason", err.Error())
		return nil, err
	}

	// Load the INEC API link and default sync settings.
	config, err := s.GetINECAPIConfig(ctx)
	if err != nil {
		slog.Error("INEC grabber failed to load API config", "err", err)
		return nil, fmt.Errorf("failed to load inec api config: %w", err)
	}

	// Acquire per-grabber heartbeat lock so two workers never run the same grabber concurrently.
	runningKey := db.RedisINECGrabberRunning + strconv.FormatInt(grabberID, 10)
	lockErr := s.rdb.SetArgs(ctx, runningKey, "1", redis.SetArgs{
		Mode: "NX",
		TTL:  5 * time.Minute,
	}).Err()
	if errors.Is(lockErr, redis.Nil) {
		slog.Info("INEC SyncGrabber: sync already actively running on another worker, skipping", "grabber_id", grabberID, "election_id", ElectionG.ElectionID)
		return nil, fmt.Errorf("sync is already actively running for this grabber")
	}

	heartbeatCtx, stopHeartbeat := context.WithCancel(context.Background())
	defer func() {
		stopHeartbeat()
		_ = s.rdb.Del(context.Background(), runningKey).Err()
	}()
	if lockErr == nil {
		go func() {
			ticker := time.NewTicker(1 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-heartbeatCtx.Done():
					return
				case <-ticker.C:
					_ = s.rdb.Expire(heartbeatCtx, runningKey, 5*time.Minute).Err()
				}
			}
		}()
	}

	// Mark status as syncing
	_, _ = s.queries.UpdateINECResultGrabberSyncStatus(ctx, queries.UpdateINECResultGrabberSyncStatusParams{
		ID:               ElectionG.ID,
		SyncStatus:       "syncing",
		SyncErrorMessage: pgtype.Text{},
	})

	// Crawl upstream IReV: resolves matching election, traverses scoped LGAs/wards, and ingests new PU results
	newResultsCount, syncErr := s.executeSync(ctx, ElectionG, config, opts)

	// Use a detached context when recording final status/logs so even a cancelled run never stays stuck in "syncing"
	finalCtx, finalCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
	defer finalCancel()

	// Check if all LGAs have complete results
	metrics, calcErr := s.queries.CalculateElectionMetrics(finalCtx, queries.CalculateElectionMetricsParams{
		ElectionID:            ElectionG.ElectionID,
		StateID:               pgtype.Int4{Int32: int32(ElectionG.StateID.Int16), Valid: ElectionG.StateID.Valid},
		SenatorialDistrictID:  ElectionG.SenatorialDistrictID,
		FederalConstituencyID: ElectionG.FederalConstituencyID,
		StateConstituencyID:   ElectionG.StateConstituencyID,
		LgaID:                 ElectionG.LgaID,
		WardID:                ElectionG.WardID,
	})
	isFullyComplete := calcErr == nil && metrics.TotalLgasCount > 0 && metrics.LgasWithCompleteResultsCount >= metrics.TotalLgasCount

	// Record execution end time and resolve final status based on errors or full LGA completion
	endedTime := time.Now()
	var statusStr string
	var errMsg pgtype.Text
	if syncErr != nil {
		statusStr = "failed"
		errMsg = pgtype.Text{String: syncErr.Error(), Valid: true}
		slog.Error("INEC grabber sync failed", "grabber_id", grabberID, "err", syncErr)
	} else if isFullyComplete {
		statusStr = "completed"
	} else {
		statusStr = "pending"
	}

	// Update grabber sync status
	_, _ = s.queries.UpdateINECResultGrabberSyncStatus(finalCtx, queries.UpdateINECResultGrabberSyncStatusParams{
		ID:               ElectionG.ID,
		SyncStatus:       statusStr,
		SyncErrorMessage: errMsg,
	})

	// Create execution log
	logRecord, logErr := s.queries.CreateINECResultGrabberLog(finalCtx, queries.CreateINECResultGrabberLogParams{
		InecResultGrabberID:   ElectionG.ID,
		ElectionGroupID:       ElectionG.ElectionGroupID,
		ElectionID:            ElectionG.ElectionID,
		ResultsCollectedCount: int32(newResultsCount),
		Status:                statusStr,
		ErrorMessage:          errMsg,
		StartedAt:             pgtype.Timestamptz{Time: startTime, Valid: true},
		EndedAt:               pgtype.Timestamptz{Time: endedTime, Valid: true},
	})
	if logErr != nil {
		slog.Error("failed to create inec result grabber log", "err", logErr)
	}

	return &logRecord, syncErr
}

// fetchINECElections grabs the list of elections from INEC for an election type (and state, if provided).
func (s *INECGrabberService) fetchINECElections(ctx context.Context, baseURL string, inecTypeID string, stateID pgtype.Int2) ([]INECElection, error) {
	stateKey := int16(0)
	if stateID.Valid && stateID.Int16 > 0 {
		stateKey = stateID.Int16
	}
	cacheKey := fmt.Sprintf("%s%s:%d", db.RedisINECGrabberElectionsList, inecTypeID, stateKey)

	// Return cached INEC elections list if available to avoid re-querying INEC for every constituency in the same state
	if cached, ok := utils.GetCachedJSON[[]INECElection](ctx, s.rdb, cacheKey); ok {
		return cached, nil
	}

	// Build IReV elections URL with optional state_id filter for non-nationwide elections
	electionsURL := fmt.Sprintf("%s/elections?election_type=%s", baseURL, url.QueryEscape(inecTypeID))
	if stateID.Valid && stateID.Int16 > 0 {
		electionsURL = fmt.Sprintf("%s&state_id=%d", electionsURL, stateID.Int16)
	}
	slog.Info("INEC SyncGrabber: querying INEC elections API", "url", electionsURL, "inec_type_id", inecTypeID, "state_id", stateID.Int16)

	// Execute GET request against upstream INEC API
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, electionsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create inec elections request: %w", err)
	}

	// Send HTTP request using the service's configured timeout client
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call inec elections endpoint: %w", err)
	}
	defer resp.Body.Close()

	// Read and decode the JSON response envelope
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read inec elections response: %w", err)
	}

	var electionsResp INECElectionsResponse
	if err := json.Unmarshal(bodyBytes, &electionsResp); err != nil {
		return nil, fmt.Errorf("failed to parse inec elections JSON: %w", err)
	}

	// Cache empty list for 5 mins if IReV fails
	if !electionsResp.Success {
		_ = utils.SetCachedJSON(ctx, s.rdb, cacheKey, []INECElection{}, db.RedisFiveMinutesTTL)
		return nil, nil
	}

	// Normalize nil slice to empty slice so JSON marshals as [] instead of null
	data := electionsResp.Data
	if data == nil {
		data = []INECElection{}
	}
	// Cache elections list in Redis for 24 hours
	_ = utils.SetCachedJSON(ctx, s.rdb, cacheKey, data, db.RedisOneDayTTL)

	return data, nil
}

// DiscoverINECElections queries INEC elections directly by local office ID, optional state ID, and optional year.
func (s *INECGrabberService) DiscoverINECElections(ctx context.Context, officeID int16, stateID *int16, year *int) ([]INECElection, error) {
	// Resolve the local office to its upstream INEC election_type ID
	office, err := s.queries.GetOfficeByID(ctx, officeID)
	if err != nil {
		return nil, fmt.Errorf("office not found: %w", err)
	}

	inecTypeID := cleanStr(office.InecElectionTypeID.String)
	if !office.InecElectionTypeID.Valid || inecTypeID == "" {
		return nil, fmt.Errorf("office %q has no inec_election_type_id configured", office.Name)
	}

	// Convert optional state pointer into pgtype.Int2 for the shared election query helper
	var statePgID pgtype.Int2
	if stateID != nil && *stateID > 0 {
		statePgID = pgtype.Int2{Int16: *stateID, Valid: true}
	}

	return s.filterINECElections(ctx, inecTypeID, statePgID, year)
}

// filterINECElections fetches INEC elections for an office type + optional state and filters by year.
func (s *INECGrabberService) filterINECElections(ctx context.Context, inecTypeID string, stateID pgtype.Int2, year *int) ([]INECElection, error) {
	// Load base URL and INEC API settings from config
	cfg, err := s.GetINECAPIConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load inec api config: %w", err)
	}

	// Fetch all upstream INEC elections for the given election type (and optional state)
	allElections, err := s.fetchINECElections(ctx, cfg.BaseURL, inecTypeID, stateID)
	if err != nil {
		return nil, err
	}

	// Skip year filtering if no target year was specified
	if year == nil || *year <= 0 {
		return allElections, nil
	}

	// Keep only elections whose parsed election_date year matches the target year
	filtered := make([]INECElection, 0, len(allElections))
	for _, el := range allElections {
		elDate, parseErr := time.Parse(time.RFC3339, el.ElectionDate)
		if parseErr != nil {
			elDate, _ = time.Parse("2006-01-02", el.ElectionDate)
		}
		if elDate.Year() == *year {
			filtered = append(filtered, el)
		}
	}

	return filtered, nil
}

// PreviewINECElections fetches candidate INEC elections for a grabber, optionally filtered by year.
func (s *INECGrabberService) PreviewINECElections(ctx context.Context, grabberID int64, year *int) ([]INECElection, error) {
	ElectionG, err := s.queries.GetINECResultGrabberByID(ctx, grabberID)
	if err != nil {
		return nil, fmt.Errorf("grabber not found: %w", err)
	}
	inecTypeID := cleanStr(ElectionG.InecElectionTypeID.String)
	if !ElectionG.InecElectionTypeID.Valid || inecTypeID == "" {
		return nil, fmt.Errorf("office for this election has no inec_election_type_id configured")
	}

	return s.filterINECElections(ctx, inecTypeID, ElectionG.StateID, year)
}

// syncLGAsAndWardsMongoIDs batch-backfills lgas.mongo_id and wards.mongo_id directly by local primary key (lga_id / ward_id).
func (s *INECGrabberService) syncLGAsAndWardsMongoIDs(ctx context.Context, lgas []INECLGA) (int, int) {
	// Pre-allocate parallel slices for batch SQL updates
	lgaIDs := make([]int32, 0, len(lgas))
	lgaMongoIDs := make([]string, 0, len(lgas))
	wardIDs := make([]int32, 0, len(lgas)*10)
	wardMongoIDs := make([]string, 0, len(lgas)*10)

	for i := range lgas {
		// Use the nested lga object's _id and lga_id (matching local lgas.id) when available
		var lgaMongoID string
		var localLGAID int32
		if lgas[i].LGA != nil {
			lgaMongoID = cleanStr(lgas[i].LGA.ID)
			localLGAID = lgas[i].LGA.LGAID
		}
		// Fallback to outer wrapper _id if nested lga._id is missing
		if lgaMongoID == "" {
			lgaMongoID = cleanStr(lgas[i].ID)
		}
		if lgaMongoID != "" && localLGAID > 0 {
			lgaIDs = append(lgaIDs, localLGAID)
			lgaMongoIDs = append(lgaMongoIDs, lgaMongoID)
		}

		// Collect valid ward_id -> mongo_id pairs
		for _, ward := range lgas[i].Wards {
			wardMongoID := cleanStr(ward.ID)
			if wardMongoID != "" && ward.WardID > 0 {
				wardIDs = append(wardIDs, ward.WardID)
				wardMongoIDs = append(wardMongoIDs, wardMongoID)
			}
		}
	}

	// Persist LGA and ward mongo_ids in two batch queries
	var lgasSynced, wardsSynced int
	if len(lgaIDs) > 0 {
		if n, err := s.queries.BatchUpdateLGAMongoIDs(ctx, queries.BatchUpdateLGAMongoIDsParams{
			Ids:      lgaIDs,
			MongoIds: lgaMongoIDs,
		}); err == nil {
			lgasSynced = int(n)
		} else {
			slog.Warn("BatchUpdateLGAMongoIDs failed", "err", err)
		}
	}

	if len(wardIDs) > 0 {
		if n, err := s.queries.BatchUpdateWardMongoIDs(ctx, queries.BatchUpdateWardMongoIDsParams{
			Ids:      wardIDs,
			MongoIds: wardMongoIDs,
		}); err == nil {
			wardsSynced = int(n)
		} else {
			slog.Warn("BatchUpdateWardMongoIDs failed", "err", err)
		}
	}

	return lgasSynced, wardsSynced
}

// SyncAllStatesMongoIDs loops through all states (1..37) with bounded concurrency (5 workers)
// for a nationwide INEC election and batch-backfills lgas.mongo_id and wards.mongo_id.
func (s *INECGrabberService) SyncAllStatesMongoIDs(ctx context.Context, inecElectionID string) (int, int, error) {
	// Load INEC base URL from config
	cfg, err := s.GetINECAPIConfig(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to load inec api config: %w", err)
	}

	// Fetch only Nigerian states (country_id = 161, 37 states including FCT)
	states, err := s.queries.GetStatesByCountryID(ctx, constants.NigeriaCountryID)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to list Nigerian states: %w", err)
	}

	// Fetch and batch-update up to 3 states concurrently to avoid rate-limiting IReV
	var totalLGAs, totalWards atomic.Int64
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)

	for _, st := range states {
		wg.Add(1)

		go func(stateID int16) {
			defer wg.Done()
			// Acquire a semaphore slot (max 5 concurrent IReV requests) and release on exit
			sem <- struct{}{}
			defer func() { <-sem }()

			// Fetch this state's LGA/ward tree from INEC IReV
			lgasURL := fmt.Sprintf("%s/elections/%s/lga/state/%d", cfg.BaseURL, cleanStr(inecElectionID), stateID)
			lgas, err := s.fetchLGAsWithWards(ctx, lgasURL)
			if err != nil {
				slog.Warn("SyncAllStatesMongoIDs: failed fetching state LGAs", "state_id", stateID, "err", err)
				return
			}

			// Batch-update lgas.mongo_id and wards.mongo_id and accumulate counts atomically
			lCount, wCount := s.syncLGAsAndWardsMongoIDs(ctx, lgas)
			totalLGAs.Add(int64(lCount))
			totalWards.Add(int64(wCount))
		}(st.ID)
	}

	wg.Wait()
	return int(totalLGAs.Load()), int(totalWards.Load()), nil
}

// IsInNotFoundCooldown reports whether a grabber is temporarily paused for 1 hour because no matching INEC election was found.
func (s *INECGrabberService) IsInNotFoundCooldown(ctx context.Context, grabberID int64) bool {
	key := db.RedisINECGrabberNotFound + strconv.FormatInt(grabberID, 10)
	exists, err := s.rdb.Exists(ctx, key).Result()
	return err == nil && exists > 0
}

// Pause this grabber for 1 hour when INEC doesn't have the election yet.
func (s *INECGrabberService) setNotFoundCooldown(ctx context.Context, grabberID int64) {
	key := db.RedisINECGrabberNotFound + strconv.FormatInt(grabberID, 10)
	_ = s.rdb.Set(ctx, key, "1", db.RedisOneHourTTL).Err()
}

// Remove the 1-hour pause once we find the election on INEC.
func (s *INECGrabberService) clearNotFoundCooldown(ctx context.Context, grabberID int64) {
	key := db.RedisINECGrabberNotFound + strconv.FormatInt(grabberID, 10)
	_ = s.rdb.Del(ctx, key).Err()
}

// Redis key that tracks which wards are already 100% done for this election.
func (s *INECGrabberService) completedWardsRedisKey(electionID int32) string {
	return db.RedisINECGrabberCompletedWards + strconv.FormatInt(int64(electionID), 10)
}

// Redis key that tracks which polling units we've already saved for this election.
func (s *INECGrabberService) extractedPUsRedisKey(electionID int32) string {
	return db.RedisINECGrabberExtractedPUs + strconv.FormatInt(int64(electionID), 10)
}

// Get all ward IDs we've already finished scraping for this election.
func (s *INECGrabberService) getCompletedWardIDs(ctx context.Context, electionID int32) map[string]bool {
	return s.readRedisStringSet(ctx, s.completedWardsRedisKey(electionID))
}

// Check which of this ward's polling unit codes are already saved in Redis.
func (s *INECGrabberService) getExtractedPUCodes(ctx context.Context, electionID int32, wardPUs []INECPU) map[string]bool {
	extracted := make(map[string]bool)
	if len(wardPUs) == 0 {
		return extracted
	}

	// Collect all non-empty polling unit codes
	puCodes := make([]string, 0, len(wardPUs))
	args := make([]any, 0, len(wardPUs))
	for _, pu := range wardPUs {
		if pu.PUCode != "" {
			puCodes = append(puCodes, pu.PUCode)
			args = append(args, pu.PUCode)
		}
	}
	if len(args) == 0 {
		return extracted
	}

	// Ask Redis which of these codes are already saved
	alreadySavedPUs, err := s.rdb.SMIsMember(ctx, s.extractedPUsRedisKey(electionID), args...).Result()
	if err != nil {
		return extracted
	}

	// Mark the ones Redis already has as true
	for i, exists := range alreadySavedPUs {
		if exists && i < len(puCodes) {
			extracted[puCodes[i]] = true
		}
	}

	return extracted
}

// Read a Redis list/set into a map so we can check if an ID exists quickly.
func (s *INECGrabberService) readRedisStringSet(ctx context.Context, key string) map[string]bool {
	memberSet := make(map[string]bool)

	members, err := s.rdb.SMembers(ctx, key).Result()
	if err != nil {
		return memberSet
	}

	for _, member := range members {
		if member != "" {
			memberSet[member] = true
		}
	}

	return memberSet
}

// executeSync orchestrates scraping an INEC election: resolves the upstream election ID,
// traverses scoped LGAs and wards, and ingests EC8A result sheets within specified limits.
func (s *INECGrabberService) executeSync(ctx context.Context, ElectionG queries.GetINECResultGrabberByIDRow, config INECAPIConfig, opts SyncOptions) (int, error) {
	// be sure the linked office has an upstream INEC election type configured
	inecTypeID := cleanStr(ElectionG.InecElectionTypeID.String)
	if !ElectionG.InecElectionTypeID.Valid || inecTypeID == "" {
		return 0, fmt.Errorf("office for this election has no inec_election_type_id configured")
	}

	// Base URL for the upstream INEC IReV API
	baseURL := config.BaseURL

	var matchedINECElection *INECElection
	savedINECElectionID := cleanStr(ElectionG.InecElectionIDForThatYear.String)

	// Reuse stored INEC election ID for that year when already known; otherwise query INEC and save it on match.
	if ElectionG.InecElectionIDForThatYear.Valid && savedINECElectionID != "" {
		matchedINECElection = &INECElection{ID: savedINECElectionID}
		slog.Info("INEC SyncGrabber: reusing saved inec_election_id_for_that_year", "grabber_id", ElectionG.ID, "inec_election_id_for_that_year", savedINECElectionID)
	} else {
		inecElectionData, err := s.fetchINECElections(ctx, baseURL, inecTypeID, ElectionG.StateID)
		if err != nil {
			slog.Error("INEC SyncGrabber: failed fetching elections list", "grabber_id", ElectionG.ID, "err", err)
			return 0, err
		}

		// Exit early with 0 results if IReV returned no candidate elections (1h cooldown for cron retries)
		if len(inecElectionData) == 0 {
			s.setNotFoundCooldown(ctx, ElectionG.ID)
			slog.Info("INEC SyncGrabber: no elections returned from INEC API, cooling down 1h", "grabber_id", ElectionG.ID, "election_id", ElectionG.ElectionID)
			return 0, nil
		}

		// Log the number of elections received from IReV
		slog.Info("INEC SyncGrabber: received elections list from INEC API", "grabber_id", ElectionG.ID, "count", len(inecElectionData))

		// Use the linked election's calendar date for exact matching (handles run-offs, re-runs, and mocks)
		rawAppDate := ElectionG.ElectionDate.Time
		appDate := time.Date(rawAppDate.Year(), rawAppDate.Month(), rawAppDate.Day(), 0, 0, 0, 0, time.UTC)

		// Pick the boundary ID that matches this election's scope
		expectedDomainID := 0
		switch ElectionG.Scope {
		case "state":
			if ElectionG.StateID.Valid && ElectionG.StateID.Int16 > 0 {
				expectedDomainID = int(ElectionG.StateID.Int16)
			}
		case "senatorial-district":
			if ElectionG.SenatorialDistrictID.Valid && ElectionG.SenatorialDistrictID.Int32 > 0 {
				expectedDomainID = int(ElectionG.SenatorialDistrictID.Int32)
			}
		case "federal-constituency":
			if ElectionG.FederalConstituencyID.Valid && ElectionG.FederalConstituencyID.Int32 > 0 {
				expectedDomainID = int(ElectionG.FederalConstituencyID.Int32)
			}
		case "state-constituency":
			if ElectionG.StateConstituencyID.Valid && ElectionG.StateConstituencyID.Int32 > 0 {
				expectedDomainID = int(ElectionG.StateConstituencyID.Int32)
			}
		case "lga":
			if ElectionG.LgaID.Valid && ElectionG.LgaID.Int32 > 0 {
				expectedDomainID = int(ElectionG.LgaID.Int32)
			}
		case "ward":
			if ElectionG.WardID.Valid && ElectionG.WardID.Int32 > 0 {
				expectedDomainID = int(ElectionG.WardID.Int32)
			}
		}

		// Loop through the electionData received from INEC:
		// prefer an exact calendar-date match, and keep the first same-month match as a fallback
		var monthFallbackMatch *INECElection
		for i := range inecElectionData {
			returnedInecElection := &inecElectionData[i]

			// Never match upstream IReV mock elections
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(returnedInecElection.FullName)), "MOCK-") {
				continue
			}

			// Parse the upstream election date (in Lagos time for RFC3339 timestamps)
			elDate, err := time.Parse(time.RFC3339, returnedInecElection.ElectionDate)
			if err == nil {
				elDate = utils.LagosDate(elDate)
			} else {
				elDate, err = time.Parse("2006-01-02", returnedInecElection.ElectionDate)
				if err != nil {
					continue
				}
			}

			// Check scope first: nationwide matches any area; others must match expected domain_id
			scopeMatches := ElectionG.Scope == "nationwide" || (expectedDomainID > 0 && returnedInecElection.DomainID == expectedDomainID)
			if !scopeMatches {
				continue
			}

			// Exact date match — use this election and stop looking.
			if elDate.Equal(appDate) {
				matchedINECElection = returnedInecElection
				break
			}

			// Keep the first same-year, same-month match in case the date shifted (e.g. postponement)
			if monthFallbackMatch == nil && elDate.Year() == appDate.Year() && elDate.Month() == appDate.Month() {
				monthFallbackMatch = returnedInecElection
			}
		}

		if matchedINECElection == nil && monthFallbackMatch != nil {
			matchedINECElection = monthFallbackMatch
			slog.Warn("INEC SyncGrabber: no exact date match, falling back to same-month election", "grabber_id", ElectionG.ID, "target_date", appDate.Format("2006-01-02"), "inec_election_date", monthFallbackMatch.ElectionDate, "inec_election_id", monthFallbackMatch.ID)
		}

		// Stop here if we didn't find any matching election on INEC (1h cooldown for cron retries)
		if matchedINECElection == nil {
			s.setNotFoundCooldown(ctx, ElectionG.ID)
			slog.Warn("INEC SyncGrabber: no matching INEC election found, cooling down 1h", "grabber_id", ElectionG.ID, "target_date", appDate.Format("2006-01-02"), "scope", ElectionG.Scope, "grabber_name", ElectionG.Name.String)
			return 0, nil
		}

		slog.Info("INEC SyncGrabber: matched INEC election successfully", "grabber_id", ElectionG.ID, "inec_election_id", matchedINECElection.ID, "inec_full_name", matchedINECElection.FullName, "inec_domain", matchedINECElection.Domain.Name)

		// Persist the matched INEC election ID for that year on both inec_result_grabber and elections for future syncs
		if inecElectionID := cleanStr(matchedINECElection.ID); inecElectionID != "" {
			inecElectionText := utils.PgTextFromString(inecElectionID)
			if err := s.queries.UpdateINECGrabberINECElectionIDForThatYear(ctx, queries.UpdateINECGrabberINECElectionIDForThatYearParams{
				ID:                        ElectionG.ID,
				InecElectionIDForThatYear: inecElectionText,
			}); err != nil {
				slog.Warn("INEC SyncGrabber: failed saving inec_election_id_for_that_year on grabber", "grabber_id", ElectionG.ID, "err", err)
			}

			if err := s.queries.UpdateElectionINECElectionIDForThatYear(ctx, queries.UpdateElectionINECElectionIDForThatYearParams{
				ID:                        ElectionG.ElectionID,
				InecElectionIDForThatYear: inecElectionText,
			}); err != nil {
				slog.Warn("INEC SyncGrabber: failed saving inec_election_id_for_that_year on election", "election_id", ElectionG.ElectionID, "err", err)
			}
		}
	}

	// Remove the 1-hour wait flag since we found the election
	s.clearNotFoundCooldown(ctx, ElectionG.ID)

	// If the DB currently has 0 INEC results for this election (e.g., after a dev DB reset),
	// clear any stale Redis ward/PU tracking sets so every PU is re-ingested cleanly.
	if dbCount, countErr := s.queries.CountINECResultsByElectionID(ctx, ElectionG.ElectionID); countErr == nil && dbCount == 0 {
		_ = s.rdb.Del(ctx, s.completedWardsRedisKey(ElectionG.ElectionID), s.extractedPUsRedisKey(ElectionG.ElectionID)).Err()
	}

	inecElectionID := cleanStr(matchedINECElection.ID)
	var collected atomic.Int64

	// Nationwide election scoped to a single state: INEC needs the state ID in the URL
	if ElectionG.Scope == "nationwide" && ElectionG.StateID.Valid && ElectionG.StateID.Int16 > 0 {
		stID := ElectionG.StateID.Int16
		lgasURL := fmt.Sprintf("%s/elections/%s/lga/state/%d", baseURL, inecElectionID, stID)
		lgas, err := s.fetchLGAsWithWards(ctx, lgasURL)
		if err != nil {
			return 0, fmt.Errorf("failed to fetch LGAs for state %d: %w", stID, err)
		}

		// Scrape every ward and polling unit in these LGAs
		s.traverseLGAs(ctx, traverseLGAsParams{
			ElectionG:      ElectionG,
			inecElectionID: inecElectionID,
			lgas:           lgas,
			stateName:      ElectionG.StateName,
			collected:      &collected,
		})
	} else if ElectionG.Scope == "nationwide" {
		// Full nationwide election: INEC requires fetching LGAs one state at a time across all 37 states
		states, err := s.queries.GetStatesByCountryID(ctx, constants.NigeriaCountryID)
		if err != nil {
			return 0, fmt.Errorf("failed to fetch Nigerian states from DB: %w", err)
		}

		// Start 3 helpers that wait for states to arrive
		const stateWorkers = 3
		stateCh := make(chan queries.CState)
		var stateWaitGroup sync.WaitGroup
		for range stateWorkers {
			stateWaitGroup.Add(1)

			go func() {
				defer stateWaitGroup.Done()
				// Wait for the next state (loops until stateCh is closed)
				for st := range stateCh {
					if ctx.Err() != nil {
						continue
					}

					// Get all LGAs and wards for this state
					lgasURL := fmt.Sprintf("%s/elections/%s/lga/state/%d", baseURL, inecElectionID, st.ID)
					lgas, err := s.fetchLGAsWithWards(ctx, lgasURL)
					if err != nil {
						slog.Warn("failed to fetch LGAs for state", "state_id", st.ID, "err", err)
						continue
					}

					// Scrape every ward and polling unit in this state
					s.traverseLGAs(ctx, traverseLGAsParams{
						ElectionG:      ElectionG,
						inecElectionID: inecElectionID,
						lgas:           lgas,
						stateName:      st.Name,
						collected:      &collected,
					})
				}
			}()
		}

		// Send each state to a waiting helper (pauses if all 3 are busy)
		for _, st := range states {
			if ctx.Err() != nil {
				break
			}
			stateCh <- st
		}

		// Tell helpers no more states are coming, then wait for them to finish
		close(stateCh)
		stateWaitGroup.Wait()
	} else {
		// Non-nationwide election (state, senatorial, constituency, etc.): INEC returns all LGAs in one call
		lgasURL := fmt.Sprintf("%s/elections/%s/lga", baseURL, inecElectionID)
		lgas, err := s.fetchLGAsWithWards(ctx, lgasURL)
		if err != nil {
			return 0, fmt.Errorf("failed to fetch LGAs for inec election %s: %w", inecElectionID, err)
		}

		// Grab the state name from INEC response, falling back to our DB state name
		stateName := ElectionG.StateName
		if matchedINECElection.State != nil && matchedINECElection.State.Name != "" {
			stateName = matchedINECElection.State.Name
		}

		// Scrape every ward and polling unit in these LGAs
		s.traverseLGAs(ctx, traverseLGAsParams{
			ElectionG:      ElectionG,
			inecElectionID: inecElectionID,
			lgas:           lgas,
			stateName:      stateName,
			collected:      &collected,
		})
	}

	// If cancelled early, return how many we got so far plus the error
	if ctx.Err() != nil {
		return int(collected.Load()), ctx.Err()
	}

	// All done — return total polling units saved
	return int(collected.Load()), nil
}

type traverseLGAsParams struct {
	ElectionG      queries.GetINECResultGrabberByIDRow
	inecElectionID string
	lgas           []INECLGA
	stateName      string
	collected      *atomic.Int64
}

type processWardPUsParams struct {
	ElectionG      queries.GetINECResultGrabberByIDRow
	inecElectionID string
	wardID         string
	wardName       string
	lgaName        string
	stateName      string
	collected      *atomic.Int64
}

// traverseLGAs collects every incomplete ward across the given LGAs and scrapes their polling units using up to 5 concurrent workers.
func (s *INECGrabberService) traverseLGAs(ctx context.Context, params traverseLGAsParams) {
	type wardJob struct {
		lgaName string
		ward    INECWard
	}

	// Skip wards already marked 100% scraped for this election in Redis.
	completedWards := s.getCompletedWardIDs(ctx, params.ElectionG.ElectionID)

	// Flatten incomplete wards across every LGA into one list (keeping each ward's LGA name) so workers can process them concurrently
	var wardJobs []wardJob
	for _, lga := range params.lgas {
		for _, ward := range lga.Wards {
			// Skip wards we already finished
			if completedWards[cleanStr(ward.ID)] {
				continue
			}

			wardJobs = append(wardJobs, wardJob{lgaName: lga.Name, ward: ward})
		}
	}
	if len(wardJobs) == 0 {
		return
	}

	// Process wards concurrently using a bounded pool of up to 5 workers
	workerCount := 5
	if len(wardJobs) < workerCount {
		workerCount = len(wardJobs)
	}

	// Create a job queue (wardJobCh) and start up to 5 background workers waiting for wards
	wardJobCh := make(chan wardJob)
	var wg sync.WaitGroup
	for range workerCount {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Wait for the next ward from wardJobCh; loop exits automatically when wardJobCh is closed
			for job := range wardJobCh {
				if ctx.Err() != nil {
					continue
				}

				if _, err := s.processWardPUs(ctx, processWardPUsParams{
					ElectionG:      params.ElectionG,
					inecElectionID: params.inecElectionID,
					wardID:         job.ward.ID,
					wardName:       job.ward.Name,
					lgaName:        job.lgaName,
					stateName:      params.stateName,
					collected:      params.collected,
				}); err != nil {
					slog.Warn("error processing ward PUs", "ward_id", job.ward.ID, "err", err)
				}
			}
		}()
	}

	// Feed every ward into wardJobCh one by one (pauses if all 5 workers are busy)
	for _, job := range wardJobs {
		if ctx.Err() != nil {
			break
		}

		wardJobCh <- job
	}

	// Tell workers no more wards are coming, then wait for all in-flight scrapes to finish
	close(wardJobCh)
	wg.Wait()
}

// fetchLGAsWithWards retrieves LGAs and their nested wards from Redis cache (30d TTL) or the upstream INEC API.
func (s *INECGrabberService) fetchLGAsWithWards(ctx context.Context, url string) ([]INECLGA, error) {
	sum := sha256.Sum256([]byte(url))
	cacheKey := db.RedisINECGrabberLGAWards + hex.EncodeToString(sum[:16])

	if cached, err := s.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(cached) > 0 {
		var lgas []INECLGA
		if json.Unmarshal(cached, &lgas) == nil && len(lgas) > 0 {
			return lgas, nil
		}
	}

	// Build and execute GET request for the election's LGAs/wards
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	// Send HTTP request using the service's configured timeout client
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP %d from %s", resp.StatusCode, url)
	}

	// Decode the JSON envelope and return the LGA list
	var res INECLGAsResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	// Populate top-level Name from the nested lga object when IReV omits it at the root
	for i := range res.Data {
		if res.Data[i].Name == "" && res.Data[i].LGA != nil {
			res.Data[i].Name = cleanStr(res.Data[i].LGA.Name)
		}
	}

	if len(res.Data) > 0 {
		if encoded, err := json.Marshal(res.Data); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, encoded, db.RedisThirtyDaysTTL).Err()
		}
	}

	return res.Data, nil
}

// processWardPUs fetches polling unit results for a single ward from INEC, skips already-ingested PUs,
// optionally uploads/saves the sheet and runs Gemini OCR, and upserts the result.
func (s *INECGrabberService) processWardPUs(ctx context.Context, params processWardPUsParams) (int, error) {
	// Build the ward polling-unit results endpoint URL and prepare the GET request
	baseURL := strings.TrimRight(cleanStr(config.Load().INECAPIBaseURL), "/")
	pusURL := fmt.Sprintf("%s/elections/%s/pus?ward=%s", baseURL, cleanStr(params.inecElectionID), url.QueryEscape(cleanStr(params.wardID)))
	slog.Info("INEC SyncGrabber: fetching ward PUs from INEC API", "ward_id", params.wardID, "ward_name", params.wardName, "lga_name", params.lgaName, "url", pusURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pusURL, nil)
	if err != nil {
		slog.Error("INEC SyncGrabber: failed to create ward PUs request", "ward_id", params.wardID, "err", err)
		return 0, err
	}

	// Send HTTP request using the service's configured timeout client
	resp, err := s.client.Do(req)
	if err != nil {
		slog.Error("INEC SyncGrabber: failed to call ward PUs endpoint", "ward_id", params.wardID, "err", err)
		return 0, err
	}
	defer resp.Body.Close()

	// Decode the ward PUs JSON payload from IReV
	var wardPUsResponse INECPUsResponse
	if err := json.NewDecoder(resp.Body).Decode(&wardPUsResponse); err != nil {
		slog.Error("INEC SyncGrabber: failed to parse ward PUs JSON", "ward_id", params.wardID, "err", err)
		return 0, err
	}

	slog.Info("INEC SyncGrabber: received ward PUs from INEC API", "ward_name", params.wardName, "pu_count", len(wardPUsResponse.Data))

	if len(wardPUsResponse.Data) == 0 {
		return 0, nil
	}

	// Check which of this ward's PU codes are already saved in Redis to skip duplicate DB lookups.
	extractedPUs := s.getExtractedPUCodes(ctx, params.ElectionG.ElectionID, wardPUsResponse.Data)

	// Process polling units within the ward concurrently using a bounded worker pool
	workerCount := 8
	if len(wardPUsResponse.Data) < workerCount {
		workerCount = len(wardPUsResponse.Data)
	}

	puCh := make(chan INECPU)
	var newResults atomic.Int32
	var missingDocOrFailed atomic.Int32
	var mu sync.Mutex
	var newlyExtractedPUCodes []string
	var wg sync.WaitGroup
	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for inecPU := range puCh {
				if ctx.Err() != nil {
					missingDocOrFailed.Add(1)
					continue
				}

				// Process this polling unit and get its result
				outcome := s.processSingleWardPU(ctx, params, inecPU, extractedPUs)
				// Count it if we saved a new result
				if outcome.savedNew {
					newResults.Add(1)
				}

				// Save this PU code so we remember we already checked it
				if outcome.extractedPUCode != "" {
					mu.Lock()
					newlyExtractedPUCodes = append(newlyExtractedPUCodes, outcome.extractedPUCode)
					mu.Unlock()
				}

				// Count it if it still has no file or failed
				if !outcome.done {
					missingDocOrFailed.Add(1)
				}
			}
		}()
	}

	// Loop through every polling unit in this ward
	for _, inecPU := range wardPUsResponse.Data {
		if ctx.Err() != nil {
			missingDocOrFailed.Add(1)
			break
		}

		// Send this polling unit to a worker
		puCh <- inecPU
	}

	// Tell workers no more jobs are coming, then wait for all of them to finish
	close(puCh)
	wg.Wait()

	// Persist newly extracted PU codes and mark the ward completed when every PU has an ingested sheet.
	if len(newlyExtractedPUCodes) > 0 {
		puRedisKey := s.extractedPUsRedisKey(params.ElectionG.ElectionID)
		members := make([]any, len(newlyExtractedPUCodes))
		for i, code := range newlyExtractedPUCodes {
			members[i] = code
		}

		// Save these PU codes to Redis for 30 days
		_ = s.rdb.SAdd(ctx, puRedisKey, members...).Err()
		_ = s.rdb.Expire(ctx, puRedisKey, db.RedisThirtyDaysTTL).Err()
	}

	// If every PU in this ward is done, mark the ward as finished for 30 days
	if ctx.Err() == nil && missingDocOrFailed.Load() == 0 {
		wardRedisKey := s.completedWardsRedisKey(params.ElectionG.ElectionID)

		// Save this ward ID to Redis for 30 days
		_ = s.rdb.SAdd(ctx, wardRedisKey, cleanStr(params.wardID)).Err()
		_ = s.rdb.Expire(ctx, wardRedisKey, db.RedisThirtyDaysTTL).Err()
	}

	// Return how many new results we saved and any stop error
	return int(newResults.Load()), ctx.Err()
}

type puProcessOutcome struct {
	savedNew        bool
	done            bool
	extractedPUCode string
}

// processSingleWardPU ingests one polling unit's INEC result sheet (skip check, R2 upload, AI OCR, DB upsert).
func (s *INECGrabberService) processSingleWardPU(ctx context.Context, params processWardPUsParams, inecPU INECPU, extractedPUs map[string]bool) puProcessOutcome {
	// Skip polling units that haven't uploaded a result sheet yet
	docURL := ""
	if inecPU.Document != nil && inecPU.Document.URL != "" {
		docURL = cleanStr(inecPU.Document.URL)
	}
	if docURL == "" {
		return puProcessOutcome{}
	}
	// Skip bare root URLs (e.g. "https://inc-s3-cache.incportals.com/") that have no document path
	if parsedURL, err := url.Parse(docURL); err != nil || parsedURL.Host == "" || strings.Trim(parsedURL.Path, "/") == "" {
		return puProcessOutcome{}
	}

	// Skip if INEC didn't include a polling unit code
	rawPUCode := inecPU.PUCode
	if rawPUCode == "" {
		return puProcessOutcome{}
	}

	// Fast-path Redis skip for PUs already extracted for this election.
	if extractedPUs[rawPUCode] {
		return puProcessOutcome{done: true}
	}

	// Replace "/" with "-" so PU codes work safely as filenames in R2 and local storage
	formattedPUCode := strings.ReplaceAll(rawPUCode, "/", "-")
	puName := inecPU.Name

	// Look up this polling unit in our DB by its PU code
	pu, puErr := s.queries.GetPollingUnitByPUCode(ctx, utils.PgTextFromString(rawPUCode))
	if puErr == nil {
		// Skip if we already saved this exact sheet URL
		if existing, err := s.queries.GetINECPollingUnitResultByElectionAndPU(ctx, queries.GetINECPollingUnitResultByElectionAndPUParams{
			ElectionID:    params.ElectionG.ElectionID,
			PollingUnitID: pu.ID,
		}); err == nil && existing.IrevDocumentUrl.String == docURL {
			slog.Debug("INEC SyncGrabber: PU result already ingested, skipping", "pu_code", rawPUCode)
			return puProcessOutcome{done: true, extractedPUCode: rawPUCode}
		}
	} else {
		// Check if already queued in unmatched_polling_unit_results
		alreadyUnmatched, _ := s.queries.CheckUnmatchedPollingUnitResultExists(ctx, queries.CheckUnmatchedPollingUnitResultExistsParams{
			ElectionID:         params.ElectionG.ElectionID,
			RawPollingUnitCode: utils.PgTextFromString(rawPUCode),
		})
		if alreadyUnmatched {
			slog.Debug("INEC SyncGrabber: PU result already in unmatched queue, skipping", "raw_pu_code", rawPUCode)
			return puProcessOutcome{done: true, extractedPUCode: rawPUCode}
		}
	}

	// Load app settings (R2 upload, local save, and AI extraction)
	appCfg := config.Load()

	// Load dev cache once so DB resets reuse saved R2 URL, local image path, and Gemini OCR
	devCache, hasDevCache := loadDevGeminiCache(docURL)
	devCacheDirty := false
	var docMeta *utils.ExtractedMediaMetadata
	if hasDevCache && devCache.DocMetadata != nil {
		docMeta = devCache.DocMetadata
	}

	// Lazily download, extract EXIF metadata, and compress once so R2 upload and local save share the same bytes
	var (
		cachedBytes     []byte
		cachedMime      string
		cachedExt       string
		cachedMeta      *utils.ExtractedMediaMetadata
		sheetDownloaded bool
	)
	// Lazy loader: downloads and compresses the sheet once on first call, then becomes a no-op
	ensureSheetDownloaded := func() error {
		if sheetDownloaded {
			return nil
		}

		// Download the sheet, read its EXIF metadata, and compress it once for reuse by R2 upload and local save
		sheetBytes, mimeType, fileExt, extractedMeta, err := s.fetchAndCompressImage(ctx, docURL, formattedPUCode)
		if err != nil {
			return err
		}

		cachedBytes, cachedMime, cachedExt, cachedMeta = sheetBytes, mimeType, fileExt, extractedMeta
		sheetDownloaded = true
		return nil
	}

	// Final Result Image URL
	finalImageURL := docURL
	if appCfg.INECUploadToR2 {
		// Skip R2 upload if we already cached its R2 link
		if hasDevCache && devCache.R2URL != "" {
			finalImageURL = devCache.R2URL
			slog.Info("INEC SyncGrabber: using cached dev R2 URL", "pu_code", rawPUCode)
		} else {
			slog.Info("INEC SyncGrabber: uploading result sheet image to Cloudflare R2", "pu_code", rawPUCode)

			if downloadErr := ensureSheetDownloaded(); downloadErr != nil {
				slog.Warn("INEC SyncGrabber: failed downloading result sheet for R2 upload", "pu_code", rawPUCode, "err", downloadErr)
			} else if r2URL, uploadErr := s.uploadImageBytesToR2(ctx, cachedBytes, cachedMime, cachedExt, formattedPUCode); uploadErr == nil && r2URL != "" {
				finalImageURL = r2URL    // Use the new R2 link
				devCache.DocURL = docURL // Remember which INEC link this came from
				devCache.R2URL = r2URL   // Save R2 link so dev runs don't re-upload
				if cachedMeta != nil {
					docMeta = cachedMeta
					devCache.DocMetadata = cachedMeta
				}
				devCacheDirty = true // Tell the end of this function to save to disk
			} else if uploadErr != nil {
				slog.Warn("INEC SyncGrabber: R2 upload failed, falling back to CDN URL", "pu_code", rawPUCode, "err", uploadErr)
			}
		}
	}

	// Save a copy of the sheet image on disk in dev mode (reusing already-downloaded compressed bytes when available)
	if appCfg.INECSaveToLocal && isDevEnv() {
		// Skip saving if the cached file is still on disk
		if hasDevCache && devCache.LocalPath != "" {
			if _, statErr := os.Stat(devCache.LocalPath); statErr == nil {
				slog.Info("INEC SyncGrabber: using cached local result sheet image", "pu_code", rawPUCode, "path", devCache.LocalPath)
			} else {
				hasDevCache = false
			}
		}

		// Save locally if we don't have it yet
		if !hasDevCache || devCache.LocalPath == "" {
			if downloadErr := ensureSheetDownloaded(); downloadErr != nil {
				slog.Warn("INEC SyncGrabber: failed downloading result sheet for local save", "pu_code", rawPUCode, "err", downloadErr)
			} else if localPath, saveErr := s.saveImageBytesLocally(cachedBytes, cachedExt, params.ElectionG.ElectionDate.Time.Year(), params.ElectionG.OfficeName, params.stateName, params.lgaName, params.wardName, formattedPUCode); saveErr == nil {
				slog.Info("INEC SyncGrabber: saved result sheet image locally", "pu_code", rawPUCode, "path", localPath)
				devCache.DocURL = docURL       // Remember which INEC link this came from
				devCache.LocalPath = localPath // Save disk path so dev runs don't re-save
				if docMeta == nil && cachedMeta != nil {
					docMeta = cachedMeta
					devCache.DocMetadata = cachedMeta
				}

				devCacheDirty = true // Tell the end of this function to save to disk
			} else {
				slog.Warn("INEC SyncGrabber: failed saving result sheet locally", "pu_code", rawPUCode, "err", saveErr)
			}
		}
	}

	// AI extraction via Gemini if enabled
	var registeredVoters, accreditedVoters, ballotPapersIssued, unusedBallotPapers, spoiledBallotPapers, usedBallotPapers, votesCast, validVotes, rejectedVotes int32
	var serialNumber, presidingOfficerName pgtype.Text
	var sheetDate pgtype.Date
	var hasPresidingOfficerSignature bool
	candidateResultsBytes := []byte("[]")
	var extractedParties []utils.GeminiExtractedPartyScore
	statusStr := constants.ResultStatusSubmitted
	var rawJSONBytes []byte
	var isValidResultSheet, isAIGenerated pgtype.Bool
	var confidenceScore pgtype.Numeric
	var disputeCodes []string
	var disputedReason pgtype.Text

	// if Ai Extraction is enabled, attempt to extract result sheet counts via Gemini AI Vision API
	if appCfg.INECAIExtract && s.geminiAPIKey != "" {
		var extractedData *utils.GeminiExtractedResult
		var rawJSON []byte

		// In dev mode, reuse previously extracted Gemini JSON from .data/inec-gemini-cache so DB resets don't re-call Gemini
		if devCache.Data != nil {
			extractedData = devCache.Data
			rawJSON = []byte(devCache.RawJSON)
			slog.Info("INEC SyncGrabber: using cached dev Gemini extraction", "pu_code", rawPUCode)
		} else {
			// Pass 1: run fast, low-thinking OCR with the primary model
			var aiErr error
			extractedData, rawJSON, aiErr = utils.ExtractPollingUnitResultFromImage(ctx, s.geminiAPIKey, appCfg.GeminiModel, finalImageURL, true)
			if aiErr != nil {
				slog.Warn("AI result extraction failed for INEC PU sheet", "pu_code", rawPUCode, "err", aiErr)
			} else if extractedData != nil {
				// Pass 2: if it's a real EC8A sheet with math mismatches or low confidence, retry with the stronger fallback model
				if extractedData.IsValidEC8AForm && !extractedData.IsAIGenerated && utils.NeedsFallbackEscalation(extractedData) {
					slog.Warn("INEC SyncGrabber: escalating ambiguous sheet to fallback Gemini model", "pu_code", rawPUCode, "fallback_model", appCfg.GeminiFallbackModel, "confidence", extractedData.ConfidenceScore)

					if fbData, fbRawJSON, fbErr := utils.ExtractPollingUnitResultFromImage(ctx, s.geminiAPIKey, appCfg.GeminiFallbackModel, finalImageURL, false); fbErr != nil {
						slog.Warn("INEC SyncGrabber: fallback Gemini extraction failed, keeping primary result", "pu_code", rawPUCode, "err", fbErr)
					} else {
						extractedData = fbData
						rawJSON = fbRawJSON
					}
				}

				devCache.DocURL = docURL                    // Remember which INEC link this came from
				devCache.Data = extractedData               // Save AI numbers so dev runs skip Gemini
				devCache.RawJSON = json.RawMessage(rawJSON) // Save raw AI JSON too
				devCacheDirty = true                        // Tell the end of this function to save to disk
			}
		}

		// Map extracted fields (from either dev cache or Gemini) into DB-ready values
		if extractedData != nil {
			// extract some of the detailed items we need from the extraction
			registeredVoters = int32(max(0, extractedData.RegisteredVoters))
			accreditedVoters = int32(max(0, extractedData.AccreditedVoters))
			ballotPapersIssued = int32(max(0, extractedData.BallotPapersIssued))
			unusedBallotPapers = int32(max(0, extractedData.UnusedBallotPapers))
			spoiledBallotPapers = int32(max(0, extractedData.SpoiledBallotPapers))
			usedBallotPapers = int32(max(0, extractedData.UsedBallotPapers))
			votesCast = int32(max(0, extractedData.VotesCast))
			validVotes = int32(max(0, extractedData.ValidVotes))
			rejectedVotes = int32(max(0, extractedData.RejectedVotes))
			serialNumber = utils.PgTextFromString(strings.TrimSpace(extractedData.SerialNumber))
			sheetDate = utils.PgDateFromString(strings.TrimSpace(extractedData.SheetDate))
			presidingOfficerName = utils.PgTextFromString(strings.TrimSpace(extractedData.PresidingOfficerName))
			hasPresidingOfficerSignature = extractedData.HasPresidingOfficerSignature
			rawJSONBytes = rawJSON
			isValidResultSheet = utils.PgBool(extractedData.IsValidEC8AForm)
			isAIGenerated = utils.PgBool(extractedData.IsAIGenerated)

			// Check math, turnout, and form validity; flag as disputed if anything looks off
			validation := utils.ValidateEC8AExtraction(extractedData)
			statusStr = validation.Status
			disputeCodes = validation.DisputeCodes
			disputedReason = utils.PgTextFromString(validation.DisputedReason)
			_ = confidenceScore.Scan(validation.ConfidenceScore)

			// Save party vote counts and convert them to JSON for JSONB columns
			if len(extractedData.Parties) > 0 {
				extractedParties = extractedData.Parties
				if cBytes, err := json.Marshal(extractedData.Parties); err == nil {
					candidateResultsBytes = cBytes
				}
			}

			slog.Info("INEC SyncGrabber: AI extraction successful", "pu_code", rawPUCode, "status", statusStr, "valid_votes", validVotes)
		}
	}

	// Persist updated R2 URL, local path, and/or Gemini extraction in dev cache
	if devCacheDirty {
		saveDevGeminiCache(devCache)
	}

	// we did not find the polling unit in our polling units database
	if puErr != nil {
		// UNMATCHED: Queue in unmatched_polling_unit_results
		slog.Warn("INEC SyncGrabber: Polling unit code not matched in database, queuing as unmatched result", "raw_pu_code", rawPUCode, "pu_name", puName, "ward_name", params.wardName)
		_ = s.createUnmatchedRecord(ctx, params.ElectionG, rawPUCode, puName, params.wardName, params.lgaName, params.stateName, finalImageURL, accreditedVoters, votesCast, validVotes, rejectedVotes, candidateResultsBytes)
		params.collected.Add(1)
		return puProcessOutcome{savedNew: true, done: true, extractedPUCode: rawPUCode}
	}

	docCapturedAt, docDeviceModel, docMetadataBytes := docMeta.ToDBMetadata()

	// Insert or update in inec_polling_unit_results
	submittedRes, err := s.queries.UpsertINECPollingUnitResult(ctx, queries.UpsertINECPollingUnitResultParams{
		ElectionID:                   params.ElectionG.ElectionID,
		ElectionGroupID:              params.ElectionG.ElectionGroupID,
		PollingUnitID:                pu.ID,
		StateID:                      utils.PgInt2FromPositive(pu.StateID),
		SenatorialDistrictID:         pu.SenatorialDistrictID,
		FederalConstituencyID:        pu.FederalConstituencyID,
		StateConstituencyID:          pu.StateConstituencyID,
		LgaID:                        utils.PgInt4FromInt32(pu.LgaID),
		WardID:                       utils.PgInt4FromInt32(pu.WardID),
		RegisteredVoters:             registeredVoters,
		AccreditedVoters:             accreditedVoters,
		BallotPapersIssued:           ballotPapersIssued,
		UnusedBallotPapers:           unusedBallotPapers,
		SpoiledBallotPapers:          spoiledBallotPapers,
		RejectedVotes:                rejectedVotes,
		ValidVotes:                   validVotes,
		UsedBallotPapers:             usedBallotPapers,
		VotesCast:                    votesCast,
		ResultSheetImageUrl:          utils.PgTextFromString(finalImageURL),
		IrevDocumentUrl:              utils.PgTextFromString(docURL),
		SerialNumber:                 serialNumber,
		SheetDate:                    sheetDate,
		PresidingOfficerName:         presidingOfficerName,
		HasPresidingOfficerSignature: hasPresidingOfficerSignature,
		Status:                       utils.PgTextFromString(statusStr),
		AiExtractedData:              rawJSONBytes,
		IsValidResultSheet:           isValidResultSheet,
		ResultIsAiGenerated:          isAIGenerated,
		AiConfidenceScore:            confidenceScore,
		DocumentCapturedAt:           docCapturedAt,
		DocumentDeviceModel:          docDeviceModel,
		DocumentMetadata:             docMetadataBytes,
		DisputeCodes:                 disputeCodes,
		DisputedReason:               disputedReason,
	})

	if err != nil {
		slog.Error("failed to submit INEC polling unit result", "pu_code", rawPUCode, "err", err)
		return puProcessOutcome{}
	}

	// Save each party's vote count for this polling unit
	s.saveINECResultScores(ctx, submittedRes.ID, params.ElectionG.ElectionGroupID, params.ElectionG.ElectionID, pu.ID, extractedParties)
	slog.Info("INEC SyncGrabber: successfully ingested matched PU result", "pu_code", rawPUCode, "pu_id", pu.ID, "pu_name", pu.Name, "result_id", submittedRes.ID, "election_id", params.ElectionG.ElectionID, "status", statusStr)

	// Mark this ward dirty so the 2-minute live rollup worker refreshes shared INEC rollups (party_id = 0)
	if err := s.queries.MarkRollupWardDirty(ctx, queries.MarkRollupWardDirtyParams{
		ElectionID:            params.ElectionG.ElectionID,
		Source:                "inec",
		PartyID:               0,
		WardID:                pu.WardID,
		LgaID:                 pu.LgaID,
		StateConstituencyID:   pu.StateConstituencyID,
		FederalConstituencyID: pu.FederalConstituencyID,
		SenatorialDistrictID:  pu.SenatorialDistrictID,
		StateID:               int16(pu.StateID),
	}); err != nil {
		slog.Warn("failed to mark INEC rollup ward dirty", "election_id", params.ElectionG.ElectionID, "ward_id", pu.WardID, "err", err)
	}

	// Enqueue TaskCalculateFinalResult so agent final results for this PU are recalculated
	// and re-compared against the newly saved INEC sheet (mismatch flags + consensus).
	if s.resultNotifier != nil {
		s.resultNotifier(ctx, params.ElectionG.ElectionID, pu.ID)
	}

	// Add 1 to the total polling units saved
	params.collected.Add(1)
	return puProcessOutcome{savedNew: true, done: true, extractedPUCode: rawPUCode}
}

// createUnmatchedRecord queues an INEC result for admin review when its PU code isn't found in our DB.
func (s *INECGrabberService) createUnmatchedRecord(
	ctx context.Context,
	ElectionG queries.GetINECResultGrabberByIDRow,
	rawPUCode, rawPUName, rawWardName, rawLGAName, rawStateName, imageURL string,
	accreditedVoters, votesCast, validVotes, rejectedVotes int32,
	candidateResults []byte,
) error {
	_, err := s.queries.CreateUnmatchedPollingUnitResult(ctx, queries.CreateUnmatchedPollingUnitResultParams{
		ElectionID:            ElectionG.ElectionID,
		ElectionGroupID:       ElectionG.ElectionGroupID,
		SubmittedBy:           pgtype.Int8{}, // NULL - ingested by INEC system, not a user
		PartyID:               pgtype.Int2{},
		RawPollingUnitCode:    pgtype.Text{String: rawPUCode, Valid: rawPUCode != ""},
		RawPollingUnitName:    pgtype.Text{String: rawPUName, Valid: rawPUName != ""},
		RawWardName:           pgtype.Text{String: rawWardName, Valid: rawWardName != ""},
		RawLgaName:            pgtype.Text{String: rawLGAName, Valid: rawLGAName != ""},
		RawStateName:          pgtype.Text{String: rawStateName, Valid: rawStateName != ""},
		StateID:               pgtype.Int2{},
		SenatorialDistrictID:  pgtype.Int4{},
		FederalConstituencyID: pgtype.Int4{},
		StateConstituencyID:   pgtype.Int4{},
		LgaID:                 pgtype.Int4{},
		WardID:                pgtype.Int4{},
		AccreditedVoters:      accreditedVoters,
		VotesCast:             votesCast,
		ValidVotes:            validVotes,
		RejectedVotes:         rejectedVotes,
		CandidateResults:      candidateResults,
		ResultSheetImageUrl:   pgtype.Text{String: imageURL, Valid: imageURL != ""},
		ResultSheetVideoUrl:   pgtype.Text{},
		ResolutionStatus:      "pending",
	})
	return err
}

// fetchAndCompressImage downloads a result sheet from INEC, extracts metadata from the raw bytes, leaves PDFs as-is, and compresses images to JPEG.
func (s *INECGrabberService) fetchAndCompressImage(ctx context.Context, imageURL, puCode string) ([]byte, string, string, *utils.ExtractedMediaMetadata, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, "", "", nil, err
	}

	// Send HTTP request using the service's configured timeout client
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", "", nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", nil, fmt.Errorf("unexpected HTTP status %d fetching image", resp.StatusCode)
	}

	imgData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", "", nil, err
	}

	// Return real PDFs as-is without trying to decode/re-encode them as JPEG
	detectedType := http.DetectContentType(imgData)
	if bytes.HasPrefix(bytes.TrimSpace(imgData), []byte("%PDF-")) || detectedType == "application/pdf" {
		docMeta := utils.ExtractDocumentMetadata(imgData, "application/pdf")
		return imgData, "application/pdf", "pdf", docMeta, nil
	}
	// Reject HTML error/domain-parking pages or other non-image payloads even if the URL ends in .pdf/.jpg
	if !strings.HasPrefix(detectedType, "image/") {
		return nil, "", "", nil, fmt.Errorf("unexpected non-image/non-PDF response (%s, %d bytes)", detectedType, len(imgData))
	}

	// Preserve the real image type as fallback if decoding or compression is skipped
	uploadBytes := imgData
	contentType, extension := "image/jpeg", "jpg"
	switch detectedType {
	case "image/webp":
		contentType, extension = "image/webp", "webp"
	case "image/png":
		contentType, extension = "image/png", "png"
	}

	// Extract EXIF and dimensions from the raw downloaded bytes BEFORE JPEG re-encoding strips EXIF.
	docMeta := utils.ExtractDocumentMetadata(imgData, contentType)

	// Re-encode to JPEG (Quality 80) only when it actually shrinks the file
	if img, _, decodeErr := image.Decode(bytes.NewReader(imgData)); decodeErr == nil {
		var buf bytes.Buffer
		if encodeErr := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); encodeErr == nil && buf.Len() > 0 && buf.Len() < len(imgData) {
			uploadBytes = buf.Bytes()
			contentType = "image/jpeg"
			extension = "jpg"
			slog.Info("Successfully compressed INEC result sheet image", "pu_code", puCode, "original_size_kb", len(imgData)/1024, "compressed_size_kb", buf.Len()/1024, "savings_pct", 100-(buf.Len()*100/len(imgData)))
		}
	}

	return uploadBytes, contentType, extension, docMeta, nil
}

// uploadImageBytesToR2 uploads already-fetched/compressed result sheet bytes to Cloudflare R2.
func (s *INECGrabberService) uploadImageBytesToR2(ctx context.Context, uploadBytes []byte, contentType, extension, puCode string) (string, error) {
	filename := fmt.Sprintf("inec-results/%s-%d.%s", puCode, time.Now().Unix(), extension)
	return s.r2Svc.UploadFile(ctx, filename, bytes.NewReader(uploadBytes), int64(len(uploadBytes)), contentType)
}

// saveImageBytesLocally writes already-fetched/compressed result sheet bytes to a gitignored local folder (year/office/state/lga/ward) in development only.
func (s *INECGrabberService) saveImageBytesLocally(imgBytes []byte, extension string, year int, officeName, stateName, lgaName, wardName, puCode string) (string, error) {
	// Never write scraped files to local disk in staging or production
	if !isDevEnv() {
		return "", fmt.Errorf("local saving is only allowed in development environment")
	}

	// Clean folder names so slashes, colons, spaces, or empty values don't break local paths
	sanitizeSegment := func(val string) string {
		s := strings.NewReplacer("/", "-", "\\", "-", ":", "-", " ", "-").Replace(cleanStr(val))
		if s == "" || s == "." || s == ".." {
			return "unknown"
		}
		return filepath.Base(s)
	}

	// Build and create .data/inec-results/<year>/<office>/<state>/<lga>/<ward>
	dir := filepath.Join(
		".data",
		"inec-results",
		fmt.Sprintf("%d", year),
		sanitizeSegment(strings.ToLower(officeName)),
		sanitizeSegment(strings.ToLower(stateName)),
		sanitizeSegment(strings.ToLower(lgaName)),
		sanitizeSegment(strings.ToLower(wardName)),
	)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	// Save the file as <puCode>-<timestamp>.<ext>
	safePU := strings.ReplaceAll(filepath.Base(puCode), string(filepath.Separator), "_")
	filePathAndFileName := filepath.Join(dir, fmt.Sprintf("%s-%d.%s", safePU, time.Now().Unix(), extension))
	if err := os.WriteFile(filePathAndFileName, imgBytes, 0o644); err != nil {
		return "", err
	}

	return filePathAndFileName, nil
}

// ListLogs returns a page of sync run logs for a single grabber.
func (s *INECGrabberService) ListLogs(ctx context.Context, grabberID int64, limit, offset int32) ([]queries.InecResultGrabberLog, error) {
	return s.queries.ListINECResultGrabberLogs(ctx, queries.ListINECResultGrabberLogsParams{
		InecResultGrabberID: grabberID,
		Limit:               limit,
		Offset:              offset,
	})
}

// ListUnmatchedResults lists INEC polling unit results that couldn't be matched to a local PU, filtered by election and status.
func (s *INECGrabberService) ListUnmatchedResults(ctx context.Context, electionID *int32, status *string, limit, offset int32) ([]queries.UnmatchedPollingUnitResult, error) {
	var elID pgtype.Int4
	if electionID != nil {
		elID = pgtype.Int4{Int32: *electionID, Valid: true}
	}
	var stText pgtype.Text
	if status != nil {
		stText = pgtype.Text{String: *status, Valid: true}
	}

	return s.queries.ListUnmatchedPollingUnitResults(ctx, queries.ListUnmatchedPollingUnitResultsParams{
		ElectionID:       elID,
		ResolutionStatus: stText,
		Limit:            limit,
		Offset:           offset,
	})
}

func (s *INECGrabberService) ResolveUnmatchedResult(
	ctx context.Context,
	id int64,
	status string,
	notes string,
	pollingUnitID *int32,
	adminUserID int64,
) (queries.UnmatchedPollingUnitResult, error) {
	unmatched, err := s.queries.GetUnmatchedPollingUnitResultByID(ctx, id)
	if err != nil {
		return queries.UnmatchedPollingUnitResult{}, fmt.Errorf("unmatched record not found: %w", err)
	}

	var resolvedPU pgtype.Int4
	var resolvedResult pgtype.Int8

	if (status == "resolved_mapped" || status == "resolved_created_pu") && pollingUnitID != nil && *pollingUnitID > 0 {
		pu, err := s.queries.GetPollingUnitByID(ctx, *pollingUnitID)
		if err == nil {
			resolvedPU = pgtype.Int4{Int32: pu.ID, Valid: true}

			// Copy into inec_polling_unit_results
			imgURL := unmatched.ResultSheetImageUrl.String

			pur, err := s.queries.UpsertINECPollingUnitResult(ctx, queries.UpsertINECPollingUnitResultParams{
				ElectionID:                   unmatched.ElectionID,
				ElectionGroupID:              unmatched.ElectionGroupID,
				PollingUnitID:                pu.ID,
				StateID:                      pgtype.Int2{Int16: int16(pu.StateID), Valid: true},
				SenatorialDistrictID:         pgtype.Int4{},
				FederalConstituencyID:        pgtype.Int4{},
				StateConstituencyID:          pgtype.Int4{},
				LgaID:                        pgtype.Int4{Int32: pu.LgaID, Valid: true},
				WardID:                       pgtype.Int4{Int32: pu.WardID, Valid: true},
				RegisteredVoters:             pgtype.Int4{Int32: unmatched.RegisteredVoters, Valid: true},
				AccreditedVoters:             unmatched.AccreditedVoters,
				BallotPapersIssued:           pgtype.Int4{Int32: unmatched.BallotPapersIssued, Valid: true},
				UnusedBallotPapers:           pgtype.Int4{Int32: unmatched.UnusedBallotPapers, Valid: true},
				SpoiledBallotPapers:          pgtype.Int4{Int32: unmatched.SpoiledBallotPapers, Valid: true},
				RejectedVotes:                unmatched.RejectedVotes,
				ValidVotes:                   unmatched.ValidVotes,
				UsedBallotPapers:             pgtype.Int4{Int32: unmatched.UsedBallotPapers, Valid: true},
				VotesCast:                    unmatched.VotesCast,
				ResultSheetImageUrl:          pgtype.Text{String: imgURL, Valid: imgURL != ""},
				SerialNumber:                 unmatched.SerialNumber,
				SheetDate:                    unmatched.SheetDate,
				PresidingOfficerName:         unmatched.PresidingOfficerName,
				HasPresidingOfficerSignature: pgtype.Bool{Bool: unmatched.HasPresidingOfficerSignature, Valid: true},
			})
			if err == nil {
				resolvedResult = pgtype.Int8{Int64: pur.ID, Valid: true}

				var unmatchedCandidates []utils.GeminiExtractedPartyScore
				if len(unmatched.CandidateResults) > 0 {
					_ = json.Unmarshal(unmatched.CandidateResults, &unmatchedCandidates)
				}
				s.saveINECResultScores(ctx, pur.ID, unmatched.ElectionGroupID, unmatched.ElectionID, pu.ID, unmatchedCandidates)
				if err := s.queries.MarkRollupWardDirty(ctx, queries.MarkRollupWardDirtyParams{
					ElectionID: unmatched.ElectionID,
					Source:     "inec",
					PartyID:    0,
					WardID:     pu.WardID,
					LgaID:      pu.LgaID,
					StateID:    int16(pu.StateID),
				}); err != nil {
					slog.Warn("failed to mark INEC rollup ward dirty", "election_id", unmatched.ElectionID, "ward_id", pu.WardID, "err", err)
				}

				// Notify background worker to trigger geographic rollups
				if s.resultNotifier != nil {
					s.resultNotifier(ctx, unmatched.ElectionID, pu.ID)
				}
			}
		}
	}

	return s.queries.UpdateUnmatchedPollingUnitResultStatus(ctx, queries.UpdateUnmatchedPollingUnitResultStatusParams{
		ID:                    id,
		ResolutionStatus:      status,
		ResolutionNotes:       pgtype.Text{String: notes, Valid: notes != ""},
		ResolvedPollingUnitID: resolvedPU,
		ResolvedResultID:      resolvedResult,
		ResolvedBy:            pgtype.Int8{Int64: adminUserID, Valid: true},
	})
}

// ListGrabbersFilter defines filtering and pagination options for listing INEC result grabbers.
type ListGrabbersFilter struct {
	Cursor           *int64
	Limit            int32
	ElectionGroupIDs []int32
	Scopes           []string
	Statuses         []string
	StateIDs         []int16
	OfficeIDs        []int16
	DateFrom         string
	DateTo           string
}

// ListGrabbersPaginated returns cursor-paginated INEC result grabbers for the admin table.
func (s *INECGrabberService) ListGrabbersPaginated(ctx context.Context, filter ListGrabbersFilter) ([]queries.ListINECResultGrabbersPaginatedRow, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	cur := utils.PgInt8FromPtr(filter.Cursor)
	rows, err := s.queries.ListINECResultGrabbersPaginated(ctx, queries.ListINECResultGrabbersPaginatedParams{
		Cursor:           cur,
		Limit:            limit,
		ElectionGroupIds: filter.ElectionGroupIDs,
		Scopes:           filter.Scopes,
		Statuses:         filter.Statuses,
		Today:            pgtype.Date{Time: utils.LagosDate(time.Now()), Valid: true},
		StateIds:         filter.StateIDs,
		OfficeIds:        filter.OfficeIDs,
		DateFrom:         utils.PgDateFromString(filter.DateFrom),
		DateTo:           utils.PgDateFromString(filter.DateTo),
	})
	if err != nil {
		return nil, err
	}

	// Lazily compute and persist total_polling_units once when a grabber still has 0.
	for i := range rows {
		if rows[i].TotalPollingUnits == 0 {
			if total, countErr := s.queries.CountAndSaveGrabberTotalPollingUnits(ctx, rows[i].ID); countErr == nil {
				rows[i].TotalPollingUnits = total
			}
		}
	}
	return rows, nil
}

// ListLogsPaginated returns cursor-paginated sync run logs, optionally filtered by grabber ID.
func (s *INECGrabberService) ListLogsPaginated(ctx context.Context, grabberID *int64, cursor *int64, limit int32) ([]queries.ListINECResultGrabberLogsPaginatedRow, error) {
	if limit <= 0 {
		limit = 20
	}
	gID := utils.PgInt8FromPtr(grabberID)
	cur := utils.PgInt8FromPtr(cursor)
	return s.queries.ListINECResultGrabberLogsPaginated(ctx, queries.ListINECResultGrabberLogsPaginatedParams{
		GrabberID: gID,
		Cursor:    cur,
		Limit:     limit,
	})
}

// TogglePause flips a grabber between "paused" and "pending" so admins can pause or resume syncing.
func (s *INECGrabberService) TogglePause(ctx context.Context, id int64) (queries.InecResultGrabber, error) {
	return s.queries.ToggleINECResultGrabberPause(ctx, id)
}

// saveINECResultScores replaces the normalized per-party scores for an INEC polling unit result.
func (s *INECGrabberService) saveINECResultScores(ctx context.Context, inecResultID int64, electionGroupID, electionID, pollingUnitID int32, candidates []utils.GeminiExtractedPartyScore) {
	if err := s.queries.DeleteINECPollingUnitResultScoresByResultID(ctx, inecResultID); err != nil {
		slog.Warn("failed to clear old INEC result scores", "inec_result_id", inecResultID, "err", err)
		return
	}
	outcomes := utils.ComputePartyScoreOutcomes(candidates)
	for _, c := range candidates {
		shortName := strings.ToUpper(strings.TrimSpace(c.PartyShortName))
		if shortName == "" {
			continue
		}
		if _, err := s.queries.UpsertINECPollingUnitResultScore(ctx, queries.UpsertINECPollingUnitResultScoreParams{
			InecResultID:    inecResultID,
			ElectionGroupID: electionGroupID,
			ElectionID:      electionID,
			PollingUnitID:   pollingUnitID,
			PartyShortName:  shortName,
			VoteCount:       int32(c.VoteCount),
			Outcome:         outcomes[shortName],
			AgentName:       utils.PgTextFromString(strings.TrimSpace(c.AgentName)),
			HasSignature:    c.HasSignature,
		}); err != nil {
			slog.Warn("failed to upsert INEC result score", "inec_result_id", inecResultID, "party", shortName, "err", err)
		}
	}
}

// devGeminiCachePath hashes docURL with SHA-256 into a safe local JSON filename under .data/inec-gemini-cache.
func devGeminiCachePath(docURL string) string {
	// Hash the URL so slashes, query params, and long URLs become a fixed-length filename
	sum := sha256.Sum256([]byte(docURL))

	// Convert the 32-byte hash to hex and place it inside .data/inec-gemini-cache/
	return filepath.Join(".data", "inec-gemini-cache", hex.EncodeToString(sum[:])+".json")
}

// devGeminiCacheEntry is the JSON structure saved to disk for each cached INEC sheet.
type devGeminiCacheEntry struct {
	DocURL      string                        `json:"doc_url"`
	R2URL       string                        `json:"r2_url,omitempty"`
	LocalPath   string                        `json:"local_path,omitempty"`
	DocMetadata *utils.ExtractedMediaMetadata `json:"document_metadata,omitempty"`
	Data        *utils.GeminiExtractedResult  `json:"data,omitempty"`
	RawJSON     json.RawMessage               `json:"raw_json,omitempty"`
}

// loadDevGeminiCache returns a previously cached INEC sheet entry from .data/inec-gemini-cache in dev mode.
func loadDevGeminiCache(docURL string) (devGeminiCacheEntry, bool) {
	if !isDevEnv() || docURL == "" {
		return devGeminiCacheEntry{}, false
	}

	// Look up the cached JSON file for this docURL; cache miss if not found
	b, err := os.ReadFile(devGeminiCachePath(docURL))
	if err != nil {
		return devGeminiCacheEntry{}, false
	}

	// Parse the cached JSON back into the cache entry struct
	var entry devGeminiCacheEntry
	if err := json.Unmarshal(b, &entry); err != nil {
		return devGeminiCacheEntry{}, false
	}

	return entry, true
}

// saveDevGeminiCache persists the R2 URL, local file path, and/or Gemini extraction to .data/inec-gemini-cache in dev mode.
func saveDevGeminiCache(entry devGeminiCacheEntry) {
	if !isDevEnv() || entry.DocURL == "" || (entry.R2URL == "" && entry.LocalPath == "" && entry.Data == nil) {
		return
	}

	// Ensure the local cache directory exists
	dir := filepath.Join(".data", "inec-gemini-cache")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}

	// Format the cache entry as readable indented JSON
	payload, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return
	}

	// Write the cached entry to disk (best-effort; ignore write errors in dev)
	_ = os.WriteFile(devGeminiCachePath(entry.DocURL), payload, 0o644)
}
