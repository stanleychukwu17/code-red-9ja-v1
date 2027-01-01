package polling_unit_results

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"free9ja/api/internal/constants"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	earningsservice "free9ja/api/internal/service/earnings"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	queries     *queries.Queries
	pool        *pgxpool.Pool
	rdb         *redis.Client
	distributor worker.TaskDistributor
	earningsSvc earningsService
}

type earningsService interface {
	ProcessTaskEarnings(ctx context.Context, params earningsservice.ProcessTaskEarningsParams) (int64, error)
	GetExpectedResultsCountForPU(ctx context.Context, electionGroupID int32, pollingUnitID int32) (int32, error)
}

func NewService(q *queries.Queries, pool *pgxpool.Pool, rdb *redis.Client, distributor worker.TaskDistributor, earningsSvc earningsService) *Service {
	return &Service{queries: q, pool: pool, rdb: rdb, distributor: distributor, earningsSvc: earningsSvc}
}

func submittedResultCacheKey(electionID int32, partyID int16, pollingUnitID int32, userID int64) string {
	return fmt.Sprintf("%s%d:%d:%d:%d", db.RedisPUResultSubmitted, electionID, partyID, pollingUnitID, userID)
}

// HasSubmittedResult checks Redis first, then Postgres, to see if the user already submitted a result for this election, party, and PU.
func (s *Service) HasSubmittedResult(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32, userID int64) (bool, error) {
	key := submittedResultCacheKey(electionID, partyID, pollingUnitID, userID)
	if _, err := s.rdb.Get(ctx, key).Result(); err == nil {
		return true, nil
	}

	existing, err := s.queries.GetPollingUnitResultByUserAndElection(ctx, queries.GetPollingUnitResultByUserAndElectionParams{
		ElectionID:    electionID,
		PartyID:       partyID,
		PollingUnitID: pollingUnitID,
		SubmittedBy:   pgtype.Int8{Int64: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if existing.ID > 0 {
		_ = s.rdb.Set(ctx, key, "1", db.RedisSevenDaysTTL).Err()
		return true, nil
	}

	return false, nil
}

// CandidateResult is the per-candidate entry stored in the JSONB column.
type CandidateResult struct {
	PartyShortName string `json:"party_short_name"`
	VoteCount      int32  `json:"vote_count"`
	AgentName      string `json:"agent_name,omitempty"`
	HasSignature   bool   `json:"has_signature"`
}

// SubmitResultInput carries everything needed to submit a polling unit result.
type SubmitResultInput struct {
	UserID                 int64
	AssignmentID           int64
	ElectionID             int32
	ElectionGroupID        int32
	PollingUnitID          int32
	PartyID                int16
	StateID                int32
	LgaID                  int32
	WardID                 int32
	SenatorialDistrictID   pgtype.Int4
	FederalConstituencyID  pgtype.Int4
	StateConstituencyID    pgtype.Int4
	ResultSheetImageURL    string
	ResultSheetVideoURL    string
	ResultSheetImageFileID *int64
	ResultSheetVideoFileID *int64
	ImageMetadata          json.RawMessage
	VideoMetadata          json.RawMessage
	PUOutcome              string
	DisruptionCode         string
	DisruptionReason       string
}

// AIVerificationInput is used internally to apply Gemini findings.
type AIVerificationInput struct {
	ResultID        int64
	Status          string // "ai_verified" or "disputed"
	ExtractedData   interface{}
	ConfidenceScore float64
	DisputedReason  string
	IsAIGenerated   bool
}

// SubmitResult inserts a new polling unit result record rapidly (<20ms) and queues an asynchronous AI extraction task
// (or directly triggers final-result reconciliation when the polling unit is reported as disrupted).
func (s *Service) SubmitResult(ctx context.Context, input SubmitResultInput) (queries.PollingUnitResult, error) {
	puOutcome := input.PUOutcome
	if puOutcome == "" {
		puOutcome = constants.PUOutcomeConcluded
	}
	if puOutcome != constants.PUOutcomeConcluded && puOutcome != constants.PUOutcomeDisrupted {
		return queries.PollingUnitResult{}, errors.New("invalid pu_outcome: must be 'concluded' or 'disrupted'")
	}

	if puOutcome == constants.PUOutcomeConcluded && input.ResultSheetImageURL == "" {
		return queries.PollingUnitResult{}, errors.New("result_sheet_image_url is required")
	}
	if input.PartyID <= 0 || input.UserID <= 0 || input.AssignmentID <= 0 {
		return queries.PollingUnitResult{}, errors.New("important value missing")
	}

	initialStatus := constants.ResultStatusSubmitted
	if puOutcome == constants.PUOutcomeDisrupted {
		// Disrupted submissions have no EC8A sheet to OCR, so mark ai_verified immediately.
		initialStatus = constants.ResultStatusAIVerified
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return queries.PollingUnitResult{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	imageCapturedAt, imageDeviceModel, imageMetadataBytes := utils.NormalizeAgentMediaMetadata(input.ImageMetadata)
	videoCapturedAt, videoDeviceModel, videoMetadataBytes := utils.NormalizeAgentMediaMetadata(input.VideoMetadata)

	// Insert raw submission record
	result, err := qtx.SubmitPollingUnitResult(ctx, queries.SubmitPollingUnitResultParams{
		AssignmentID:           utils.PgInt8FromInt64(input.AssignmentID),
		ElectionID:             input.ElectionID,
		ElectionGroupID:        input.ElectionGroupID,
		PollingUnitID:          input.PollingUnitID,
		SubmittedBy:            utils.PgInt8FromInt64(input.UserID),
		PartyID:                input.PartyID,
		StateID:                utils.PgInt2FromInt16(int16(input.StateID)),
		SenatorialDistrictID:   input.SenatorialDistrictID,
		FederalConstituencyID:  input.FederalConstituencyID,
		StateConstituencyID:    input.StateConstituencyID,
		LgaID:                  utils.PgInt4FromInt32(input.LgaID),
		WardID:                 utils.PgInt4FromInt32(input.WardID),
		ResultSheetImageUrl:    utils.PgTextFromString(input.ResultSheetImageURL),
		ResultSheetVideoUrl:    utils.PgTextFromString(input.ResultSheetVideoURL),
		ResultSheetImageFileID: utils.PgInt8FromPositivePtr(input.ResultSheetImageFileID),
		ResultSheetVideoFileID: utils.PgInt8FromPositivePtr(input.ResultSheetVideoFileID),
		ImageCapturedAt:        imageCapturedAt,
		ImageDeviceModel:       imageDeviceModel,
		ImageMetadata:          imageMetadataBytes,
		VideoCapturedAt:        videoCapturedAt,
		VideoDeviceModel:       videoDeviceModel,
		VideoMetadata:          videoMetadataBytes,
		Status:                 utils.PgTextFromString(initialStatus),
		PuOutcome:              utils.PgTextFromString(puOutcome),
		DisruptionCode:         utils.PgTextFromString(input.DisruptionCode),
		DisputedReason:         utils.PgTextFromString(input.DisruptionReason),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return queries.PollingUnitResult{}, errors.New("you have already submitted results for this election at your polling unit")
		}
		return queries.PollingUnitResult{}, err
	}

	// Check if this submission completes all expected elections for the PU and mark the assignment completed if so
	completed, err := s.syncAssignmentResultsProgress(ctx, qtx, input.AssignmentID, input.ElectionGroupID, input.PollingUnitID)
	if err != nil {
		return queries.PollingUnitResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return queries.PollingUnitResult{}, err
	}

	// Cache submission flag in Redis so subsequent retries/duplicates are rejected without hitting Postgres
	_ = s.rdb.Set(ctx, submittedResultCacheKey(input.ElectionID, input.PartyID, input.PollingUnitID, input.UserID), "1", db.RedisSevenDaysTTL).Err()

	// Invalidate cached user assignment so completed_at is reflected immediately
	if completed {
		_ = s.rdb.Del(ctx, fmt.Sprintf("%s%d:eg:%d", db.RedisUserPollingUnitAssignment, input.UserID, input.ElectionGroupID)).Err()
	}

	// Disrupted PUs have no EC8A sheet to OCR, so skip AI extraction and go straight to final-result reconciliation
	if puOutcome == constants.PUOutcomeDisrupted {
		// calls the task that will calculate the final result
		if err := s.distributor.DistributeTaskCalculateFinalResult(context.Background(), &worker.CalculateFinalResultPayload{
			ElectionID:    result.ElectionID,
			PartyID:       result.PartyID,
			PollingUnitID: result.PollingUnitID,
		}); err != nil {
			slog.Error("failed to enqueue final result task for disrupted PU", "result_id", result.ID, "err", err)
		}
	} else {
		// Calls the task that will  extract the result from the image
		if err := s.distributor.DistributeTaskExtractPUResultAI(context.Background(), &worker.ExtractPUResultAIPayload{
			ResultID:            result.ID,
			ElectionID:          result.ElectionID,
			PollingUnitID:       result.PollingUnitID,
			ResultSheetImageURL: input.ResultSheetImageURL,
		}); err != nil {
			slog.Error("failed to enqueue AI extraction task", "result_id", result.ID, "err", err)
		}
	}

	return result, nil
}

// ListResults returns a cursor-paginated slice of polling unit results.
func (s *Service) ListResults(ctx context.Context, params queries.ListPollingUnitResultsParams) ([]queries.PollingUnitResult, error) {
	return s.queries.ListPollingUnitResults(ctx, params)
}

// ListPollingUnitFinalResults returns a cursor-paginated slice of final polling unit results with details.
func (s *Service) ListPollingUnitFinalResults(ctx context.Context, params queries.ListPollingUnitFinalResultsParams) ([]queries.ListPollingUnitFinalResultsRow, error) {
	return s.queries.ListPollingUnitFinalResults(ctx, params)
}

// GetLatestResultForFigures fetches the latest EC8A result for an election, party, and polling unit.
func (s *Service) GetLatestResultForFigures(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32) (queries.PollingUnitResult, error) {
	return s.queries.GetLatestPollingUnitResultForFigures(ctx, queries.GetLatestPollingUnitResultForFiguresParams{
		ElectionID:    electionID,
		PartyID:       partyID,
		PollingUnitID: pollingUnitID,
	})
}

// GetResultScoresByResultIDs returns normalized per-party scores for the given polling unit result IDs.
func (s *Service) GetResultScoresByResultIDs(ctx context.Context, resultIDs []int64) ([]queries.PollingUnitResultScore, error) {
	return s.queries.GetPollingUnitResultScoresByResultIDs(ctx, resultIDs)
}

// AttachResultVideoInput carries video fields attached asynchronously after an EC8A submission succeeds.
type AttachResultVideoInput struct {
	ResultID               int64
	UserID                 int64
	ResultSheetVideoURL    string
	ResultSheetVideoFileID *int64
	VideoMetadata          json.RawMessage
}

// AttachResultVideo attaches a verification video to an existing EC8A submission owned by UserID.
// Returns pgx.ErrNoRows when the result does not exist or does not belong to UserID.
func (s *Service) AttachResultVideo(ctx context.Context, input AttachResultVideoInput) error {
	videoCapturedAt, videoDeviceModel, videoMetadataBytes := utils.NormalizeAgentMediaMetadata(input.VideoMetadata)
	rows, err := s.queries.AttachPollingUnitResultVideo(ctx, queries.AttachPollingUnitResultVideoParams{
		ID:                     input.ResultID,
		SubmittedBy:            utils.PgInt8FromInt64(input.UserID),
		ResultSheetVideoUrl:    pgtype.Text{String: input.ResultSheetVideoURL, Valid: true},
		ResultSheetVideoFileID: utils.PgInt8FromPositivePtr(input.ResultSheetVideoFileID),
		VideoCapturedAt:        videoCapturedAt,
		VideoDeviceModel:       videoDeviceModel,
		VideoMetadata:          videoMetadataBytes,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// GetINECResultForFigures fetches the INEC EC8A result for an election and polling unit.
func (s *Service) GetINECResultForFigures(ctx context.Context, electionID int32, pollingUnitID int32) (queries.InecPollingUnitResult, error) {
	return s.queries.GetINECPollingUnitResultByElectionAndPU(ctx, queries.GetINECPollingUnitResultByElectionAndPUParams{
		ElectionID:    electionID,
		PollingUnitID: pollingUnitID,
	})
}

// GetINECResultScoresByResultID returns normalized per-party scores for one INEC polling unit result.
func (s *Service) GetINECResultScoresByResultID(ctx context.Context, inecResultID int64) ([]queries.InecPollingUnitResultScore, error) {
	return s.queries.GetINECPollingUnitResultScoresByResultID(ctx, inecResultID)
}

// GetResultRollupForFigures reads the pre-aggregated PU result rollup for a single scope and source ("agent" or "inec").
func (s *Service) GetResultRollupForFigures(ctx context.Context, electionID int32, source string, partyID int16, scopeType string, scopeID int32) (queries.ElectionResultRollup, error) {
	// INEC totals are shared by all parties, so use party ID 0.
	if source == "inec" {
		partyID = 0
	}

	return s.queries.GetElectionResultRollup(ctx, queries.GetElectionResultRollupParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
		ScopeType:  scopeType,
		ScopeID:    scopeID,
	})
}

// ListPartyVoteRollupsForFigures reads ranked per-party vote rollups for a single scope and source ("agent" or "inec").
func (s *Service) ListPartyVoteRollupsForFigures(ctx context.Context, electionID int32, source string, partyID int16, scopeType string, scopeID int32) ([]queries.ElectionPartyVoteRollup, error) {
	if source == "inec" {
		partyID = 0
	}
	return s.queries.ListElectionPartyVoteRollups(ctx, queries.ListElectionPartyVoteRollupsParams{
		ElectionID: electionID,
		Source:     source,
		PartyID:    partyID,
		ScopeType:  scopeType,
		ScopeID:    scopeID,
		LimitVal:   50,
	})
}

// ApplyAIVerification is called by the async Gemini job after scanning the result sheet image.
func (s *Service) ApplyAIVerification(ctx context.Context, input AIVerificationInput) (queries.PollingUnitResult, error) {
	var extractedData []byte
	if input.ExtractedData != nil {
		var err error
		extractedData, err = json.Marshal(input.ExtractedData)
		if err != nil {
			return queries.PollingUnitResult{}, errors.New("failed to encode ai_extracted_data")
		}
	}

	score := pgtype.Numeric{}
	if err := score.Scan(input.ConfidenceScore); err != nil {
		return queries.PollingUnitResult{}, errors.New("failed to encode ai_confidence_score")
	}

	var disputedReason pgtype.Text
	if input.DisputedReason != "" {
		disputedReason = pgtype.Text{String: input.DisputedReason, Valid: true}
	}

	var isAIGenerated pgtype.Bool
	isAIGenerated = pgtype.Bool{Bool: input.IsAIGenerated, Valid: true}

	return s.queries.UpdateResultStatus(ctx, queries.UpdateResultStatusParams{
		ID:                  input.ResultID,
		Status:              input.Status,
		AiExtractedData:     extractedData,
		AiConfidenceScore:   score,
		DisputedReason:      disputedReason,
		ResultIsAiGenerated: isAIGenerated,
	})
}

// syncAssignmentResultsProgress recalculates the count of distinct results submitted for this assignment,
// checks if the agent has fulfilled all expected results for the polling unit, and marks completed_at if so.
func (s *Service) syncAssignmentResultsProgress(ctx context.Context, qtx *queries.Queries, assignmentID int64, electionGroupID int32, pollingUnitID int32) (bool, error) {
	// 1. Count actual results submitted for this assignment (uses idx_pu_results_assignment)
	submittedCount, err := qtx.CountDistinctSubmittedResultsForAssignment(ctx, assignmentID)
	if err != nil {
		return false, fmt.Errorf("count submitted results: %w", err)
	}

	// 2. Fetch expected elections for this polling unit via Redis-cached earnings service
	expectedCount, err := s.earningsSvc.GetExpectedResultsCountForPU(ctx, electionGroupID, pollingUnitID)
	if err != nil || expectedCount <= 0 {
		expectedCount = 1
	}

	// 3. Mark completed if all expected results have been submitted
	if submittedCount >= expectedCount {
		completedAt := pgtype.Timestamptz{Time: time.Now(), Valid: true}
		_, err = qtx.MarkAssignmentCompleted(ctx, queries.MarkAssignmentCompletedParams{
			ID:          assignmentID,
			CompletedAt: completedAt,
		})
		if err != nil {
			return false, fmt.Errorf("mark assignment completed: %w", err)
		}
		return true, nil
	}

	return false, nil
}
