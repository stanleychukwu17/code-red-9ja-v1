package collation_results

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrDuplicateCollationResult is returned when a supervisor already submitted this form for the election.
var ErrDuplicateCollationResult = errors.New("you have already submitted this collation result for this election")

type Service struct {
	queries     *queries.Queries
	pool        *pgxpool.Pool
	distributor worker.TaskDistributor
}

func NewService(q *queries.Queries, pool *pgxpool.Pool, distributor worker.TaskDistributor) *Service {
	return &Service{
		queries:     q,
		pool:        pool,
		distributor: distributor,
	}
}

// SubmitCollationResultInput carries all parameters needed to submit an EC8B, EC8C, or EC8D collation sheet.
type SubmitCollationResultInput struct {
	UserID                 int64
	ElectionID             int32
	ElectionGroupID        int32
	RoleType               string
	PartyID                int16
	StateID                int16
	SenatorialDistrictID   pgtype.Int4
	FederalConstituencyID  pgtype.Int4
	StateConstituencyID    pgtype.Int4
	LgaID                  *int32
	WardID                 *int32
	ResultSheetImageURL    string
	ResultSheetVideoURL    string
	ResultSheetImageFileID *int64
	ResultSheetVideoFileID *int64
	ImageMetadata          json.RawMessage
	VideoMetadata          json.RawMessage
}

// SubmitCollationResult verifies the election window, validates geographic scope according to supervisor role,
// and records the collation result sheet (EC8B / EC8C / EC8D).
func (s *Service) SubmitCollationResult(ctx context.Context, input SubmitCollationResultInput) (queries.CollationResult, error) {
	if input.ResultSheetImageURL == "" {
		return queries.CollationResult{}, errors.New("result_sheet_image_url is required")
	}
	if input.PartyID <= 0 {
		return queries.CollationResult{}, errors.New("party_id is required")
	}
	if input.UserID <= 0 {
		return queries.CollationResult{}, errors.New("user_id is required")
	}

	// 1. Determine form_type & validate geographic hierarchy matching DB check constraints
	var formType string
	var lgaID pgtype.Int4
	var wardID pgtype.Int4

	switch input.RoleType {
	case constants.RoleWardElectionSupervisor:
		formType = "EC8B"
		if input.WardID == nil || *input.WardID <= 0 || input.LgaID == nil || *input.LgaID <= 0 {
			return queries.CollationResult{}, errors.New("ward_id and lga_id are required for ward collation results (EC8B)")
		}
		wardID = utils.PgInt4FromPtr(input.WardID)
		lgaID = utils.PgInt4FromPtr(input.LgaID)

	case constants.RoleLgaElectionSupervisor:
		formType = "EC8C"
		if input.LgaID == nil || *input.LgaID <= 0 {
			return queries.CollationResult{}, errors.New("lga_id is required for LGA collation results (EC8C)")
		}
		lgaID = utils.PgInt4FromPtr(input.LgaID)
		wardID = utils.PgInt4Null() // must be NULL per DB constraint

	case constants.RoleStateElectionSupervisor:
		formType = "EC8D"
		lgaID = utils.PgInt4Null()  // must be NULL per DB constraint
		wardID = utils.PgInt4Null() // must be NULL per DB constraint

	default:
		return queries.CollationResult{}, fmt.Errorf("invalid supervisor role type: %s", input.RoleType)
	}

	// Reject duplicate submissions for the same (election_id, submitted_by, form_type)
	if _, err := s.queries.GetCollationResultBySupervisorSubmission(ctx, queries.GetCollationResultBySupervisorSubmissionParams{
		ElectionID:  input.ElectionID,
		SubmittedBy: pgtype.Int8{Int64: input.UserID, Valid: true},
		FormType:    formType,
	}); err == nil {
		return queries.CollationResult{}, ErrDuplicateCollationResult
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return queries.CollationResult{}, fmt.Errorf("check duplicate collation result: %w", err)
	}

	// 3. Prepare parameters
	var videoURL pgtype.Text
	if input.ResultSheetVideoURL != "" {
		videoURL = pgtype.Text{String: input.ResultSheetVideoURL, Valid: true}
	}
	imageCapturedAt, imageDeviceModel, imageMetadataBytes := utils.NormalizeAgentMediaMetadata(input.ImageMetadata)
	videoCapturedAt, videoDeviceModel, videoMetadataBytes := utils.NormalizeAgentMediaMetadata(input.VideoMetadata)

	params := queries.SubmitCollationResultParams{
		ElectionID:             input.ElectionID,
		ElectionGroupID:        input.ElectionGroupID,
		SubmittedBy:            pgtype.Int8{Int64: input.UserID, Valid: true},
		PartyID:                input.PartyID,
		FormType:               formType,
		RoleType:               input.RoleType,
		StateID:                input.StateID,
		SenatorialDistrictID:   input.SenatorialDistrictID,
		FederalConstituencyID:  input.FederalConstituencyID,
		StateConstituencyID:    input.StateConstituencyID,
		LgaID:                  lgaID,
		WardID:                 wardID,
		ResultSheetImageUrl:    input.ResultSheetImageURL,
		ResultSheetVideoUrl:    videoURL,
		ResultSheetImageFileID: utils.PgInt8FromPositivePtr(input.ResultSheetImageFileID),
		ResultSheetVideoFileID: utils.PgInt8FromPositivePtr(input.ResultSheetVideoFileID),
		ImageCapturedAt:        imageCapturedAt,
		ImageDeviceModel:       imageDeviceModel,
		ImageMetadata:          imageMetadataBytes,
		VideoCapturedAt:        videoCapturedAt,
		VideoDeviceModel:       videoDeviceModel,
		VideoMetadata:          videoMetadataBytes,
	}

	// Save the result to the database
	result, err := s.queries.SubmitCollationResult(ctx, params)
	if err != nil {
		return queries.CollationResult{}, err
	}

	// Enqueue Phase 1 Gemini AI extraction (header, footer, and TOTAL NO. OF VOTES row only)
	if err := s.distributor.DistributeTaskExtractCollationResultAI(context.Background(), &worker.ExtractCollationResultAIPayload{
		ResultID:            result.ID,
		ElectionID:          result.ElectionID,
		FormType:            result.FormType,
		StateID:             result.StateID,
		LgaID:               result.LgaID.Int32,
		WardID:              result.WardID.Int32,
		ResultSheetImageURL: input.ResultSheetImageURL,
	}); err != nil {
		slog.Error("failed to enqueue collation AI extraction task", "result_id", result.ID, "form_type", result.FormType, "err", err)
	}

	return result, nil
}

// GetCollationResultByID fetches a single collation result by ID.
func (s *Service) GetCollationResultByID(ctx context.Context, id int64) (queries.CollationResult, error) {
	return s.queries.GetCollationResultByID(ctx, id)
}

// ListMyCollationResults returns all collation results submitted by the given supervisor for an election group.
func (s *Service) ListMyCollationResults(ctx context.Context, userID int64, electionGroupID int32) ([]queries.CollationResult, error) {
	return s.queries.ListMyCollationResultsByElectionGroup(ctx, queries.ListMyCollationResultsByElectionGroupParams{
		ElectionGroupID: electionGroupID,
		SubmittedBy:     pgtype.Int8{Int64: userID, Valid: true},
	})
}

// GetLatestCollationResultForFigures fetches the latest EC8B/EC8C/EC8D sheet for an election, party, and scope.
func (s *Service) GetLatestCollationResultForFigures(ctx context.Context, params queries.GetLatestCollationResultForFiguresParams) (queries.CollationResult, error) {
	return s.queries.GetLatestCollationResultForFigures(ctx, params)
}

// AttachCollationResultVideoInput carries video fields attached asynchronously after an EC8B-EC8D submission succeeds.
type AttachCollationResultVideoInput struct {
	ResultID               int64
	UserID                 int64
	ResultSheetVideoURL    string
	ResultSheetVideoFileID *int64
	VideoMetadata          json.RawMessage
}

// AttachCollationResultVideo attaches a verification video to an existing collation submission owned by UserID.
// Returns pgx.ErrNoRows when the result does not exist or does not belong to UserID.
func (s *Service) AttachCollationResultVideo(ctx context.Context, input AttachCollationResultVideoInput) error {
	videoCapturedAt, videoDeviceModel, videoMetadataBytes := utils.NormalizeAgentMediaMetadata(input.VideoMetadata)

	rows, err := s.queries.AttachCollationResultVideo(ctx, queries.AttachCollationResultVideoParams{
		ID:                     input.ResultID,
		SubmittedBy:            pgtype.Int8{Int64: input.UserID, Valid: true},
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
