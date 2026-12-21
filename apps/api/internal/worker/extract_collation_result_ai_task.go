package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/service/election_rollups"
	"free9ja/api/internal/utils"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	TaskExtractCollationResultAI = "collation_result:ai_extract"
)

type ExtractCollationResultAIPayload struct {
	ResultID            int64  `json:"result_id"`
	ElectionID          int32  `json:"election_id"`
	FormType            string `json:"form_type"`
	StateID             int16  `json:"state_id"`
	LgaID               int32  `json:"lga_id"`
	WardID              int32  `json:"ward_id"`
	ResultSheetImageURL string `json:"result_sheet_image_url"`
}

// collationCandidateResult matches the collation_results.candidate_results JSONB shape.
type collationCandidateResult struct {
	PartyShortName string  `json:"party_short_name"`
	VoteCount      int32   `json:"vote_count"`
	VoteShare      float64 `json:"vote_share"`
	HasSignature   bool    `json:"has_signature"`
}

func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskExtractCollationResultAI(
	ctx context.Context,
	payload *ExtractCollationResultAIPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal extract collation result AI payload: %w", err)
	}

	defaults := []asynq.Option{
		asynq.MaxRetry(3),
		asynq.Timeout(60 * time.Second),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskExtractCollationResultAI, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue extract collation result AI task: %w", err)
	}

	slog.Info("enqueued collation result AI extraction task", "result_id", payload.ResultID, "form_type", payload.FormType, "queue", info.Queue)
	return nil
}

func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskExtractCollationResultAI(ctx context.Context, task *asynq.Task) error {
	var payload ExtractCollationResultAIPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal extract collation result payload: %w", err)
	}

	cfg := config.Load()

	// Pass 1: fast low-thinking extraction of header, footer, and TOTAL NO. OF VOTES row only
	extracted, rawJSON, err := utils.ExtractCollationResultFromImage(ctx, cfg.GeminiAPIKey, cfg.GeminiModel, payload.ResultSheetImageURL, payload.FormType, true)
	if err != nil {
		slog.Error("failed to extract collation result from image with Gemini", "result_id", payload.ResultID, "form_type", payload.FormType, "err", err)

		_, _ = redisTaskProcessor.queries.UpdateCollationResultStatus(ctx, queries.UpdateCollationResultStatusParams{
			ID:             payload.ResultID,
			Status:         constants.ResultStatusDisputed,
			DisputeCodes:   []string{constants.DisputeCodeAIExtractionFailed},
			DisputedReason: pgtype.Text{String: fmt.Sprintf("AI extraction failed: %v", err), Valid: true},
		})

		return fmt.Errorf("gemini collation extraction failed for result #%d: %w", payload.ResultID, err)
	}

	// Escalate to fallback thinking model when Flash hits borderline confidence or an arithmetic mismatch
	if extracted.IsValidCollationForm && !extracted.IsAIGenerated && utils.NeedsCollationFallbackEscalation(extracted) {
		slog.Warn("escalating ambiguous collation sheet to fallback Gemini model", "result_id", payload.ResultID, "form_type", payload.FormType, "fallback_model", cfg.GeminiFallbackModel, "confidence", extracted.ConfidenceScore)

		if fbExtracted, fbRawJSON, fbErr := utils.ExtractCollationResultFromImage(ctx, cfg.GeminiAPIKey, cfg.GeminiFallbackModel, payload.ResultSheetImageURL, payload.FormType, false); fbErr != nil {
			slog.Warn("fallback Gemini collation extraction failed, keeping primary result", "result_id", payload.ResultID, "err", fbErr)
		} else {
			extracted = fbExtracted
			rawJSON = fbRawJSON
		}
	}

	// Clamp counts to non-negative int32 before persisting
	registeredVoters := clampNonNegInt32(extracted.RegisteredVoters)
	accreditedVoters := clampNonNegInt32(extracted.AccreditedVoters)
	votesCast := clampNonNegInt32(extracted.VotesCast)
	validVotes := clampNonNegInt32(extracted.ValidVotes)
	rejectedVotes := clampNonNegInt32(extracted.RejectedVotes)

	// Validate authenticity, arithmetic, turnout, and OCR confidence
	validation := utils.ValidateCollationExtraction(extracted, payload.FormType)
	var confidence pgtype.Numeric
	_ = confidence.Scan(validation.ConfidenceScore)

	// Build normalized candidate_results JSONB array from TOTAL NO. OF VOTES party cells
	candidateResults := make([]collationCandidateResult, 0, len(extracted.Parties))
	for _, p := range extracted.Parties {
		shortName := strings.ToUpper(strings.TrimSpace(p.PartyShortName))
		if shortName == "" {
			continue
		}

		voteCount := clampNonNegInt32(p.VoteCount)
		var voteShare float64
		if validVotes > 0 {
			voteShare = math.Round((float64(voteCount)/float64(validVotes))*10000) / 100
		}

		candidateResults = append(candidateResults, collationCandidateResult{
			PartyShortName: shortName,
			VoteCount:      voteCount,
			VoteShare:      voteShare,
			HasSignature:   p.HasSignature,
		})
	}
	candidateResultsJSON, err := json.Marshal(candidateResults)
	if err != nil {
		return fmt.Errorf("failed to marshal candidate_results for collation result #%d: %w", payload.ResultID, err)
	}

	// Normalize nil slice to []string{} so Postgres stores '{}' instead of NULL on dispute_codes (NOT NULL)
	disputeCodes := validation.DisputeCodes
	if disputeCodes == nil {
		disputeCodes = []string{}
	}

	// Save what Gemini read to the database
	updated, err := redisTaskProcessor.queries.UpdateCollationResultAIExtraction(ctx, queries.UpdateCollationResultAIExtractionParams{
		ID:                           payload.ResultID,
		RegisteredVoters:             registeredVoters,
		AccreditedVoters:             accreditedVoters,
		VotesCast:                    votesCast,
		ValidVotes:                   validVotes,
		RejectedVotes:                rejectedVotes,
		CandidateResults:             candidateResultsJSON,
		SerialNumber:                 utils.PgTextFromString(strings.TrimSpace(extracted.SerialNumber)),
		SheetDate:                    utils.PgDateFromString(strings.TrimSpace(extracted.SheetDate)),
		CollationOfficerName:         utils.PgTextFromString(strings.TrimSpace(extracted.CollationOfficerName)),
		HasCollationOfficerSignature: extracted.HasCollationOfficerSignature,
		Status:                       validation.Status,
		AiExtractedData:              rawJSON,
		IsValidResultSheet:           utils.PgBool(extracted.IsValidCollationForm),
		ResultIsAiGenerated:          utils.PgBool(extracted.IsAIGenerated),
		AiConfidenceScore:            confidence,
		DisputeCodes:                 disputeCodes,
		DisputedReason:               utils.PgTextFromString(validation.DisputedReason),
	})
	if err != nil {
		return fmt.Errorf("failed to save AI extracted data for collation result #%d: %w", payload.ResultID, err)
	}

	// Check if this sheet matches our agent totals
	if rErr := election_rollups.ReconcileCollationResults(ctx, redisTaskProcessor.queries, updated.ElectionID, updated.PartyID, election_rollups.SourceAgent); rErr != nil {
		slog.Warn("failed to reconcile collation result against agent rollups", "result_id", payload.ResultID, "err", rErr)
	}

	// Check if this sheet matches INEC totals
	if rErr := election_rollups.ReconcileCollationResults(ctx, redisTaskProcessor.queries, updated.ElectionID, 0, election_rollups.SourceINEC); rErr != nil {
		slog.Warn("failed to reconcile collation result against inec rollups", "result_id", payload.ResultID, "err", rErr)
	}

	slog.Info("successfully extracted and saved collation AI result", "result_id", payload.ResultID, "form_type", payload.FormType, "status", validation.Status)
	return nil
}
