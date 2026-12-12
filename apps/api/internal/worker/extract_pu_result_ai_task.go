package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	TaskExtractPUResultAI = "pu_result:ai_extract"
)

type ExtractPUResultAIPayload struct {
	ResultID            int64  `json:"result_id"`
	ElectionID          int32  `json:"election_id"`
	PollingUnitID       int32  `json:"polling_unit_id"`
	ResultSheetImageURL string `json:"result_sheet_image_url"`
}

// clampNonNegInt32 prevents negative AI/OCR numbers from violating non-negative DB CHECK constraints.
func clampNonNegInt32(v int) int32 {
	if v < 0 {
		return 0
	}

	return int32(v)
}

func (redisTaskDistributor *RedisTaskDistributor) DistributeTaskExtractPUResultAI(
	ctx context.Context,
	payload *ExtractPUResultAIPayload,
	opts ...asynq.Option,
) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal extract PU result AI payload: %w", err)
	}

	defaults := []asynq.Option{
		asynq.MaxRetry(3),
		asynq.Timeout(60 * time.Second),
		asynq.Queue("default"),
	}
	opts = append(defaults, opts...)

	task := asynq.NewTask(TaskExtractPUResultAI, jsonPayload, opts...)
	info, err := redisTaskDistributor.asynqClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue extract PU result AI task: %w", err)
	}

	slog.Info("enqueued PU result AI extraction task", "result_id", payload.ResultID, "queue", info.Queue)
	return nil
}

func (redisTaskProcessor *RedisTaskProcessor) ProcessTaskExtractPUResultAI(ctx context.Context, task *asynq.Task) error {
	var payload ExtractPUResultAIPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal extract PU result payload: %w", err)
	}

	// Load Configuration
	cfg := config.Load()

	// Pass 1: fast, low-thinking OCR extraction via primary Flash model
	extracted, rawJSON, err := utils.ExtractPollingUnitResultFromImage(ctx, cfg.GeminiAPIKey, cfg.GeminiModel, payload.ResultSheetImageURL, true)
	if err != nil {
		slog.Error("failed to extract PU result from image with Gemini", "result_id", payload.ResultID, "err", err)

		// Mark as disputed with reason if failure persists
		_, _ = redisTaskProcessor.queries.UpdateResultStatus(ctx, queries.UpdateResultStatusParams{
			ID:             payload.ResultID,
			Status:         constants.ResultStatusDisputed,
			DisputeCodes:   []string{constants.DisputeCodeAIExtractionFailed},
			DisputedReason: pgtype.Text{String: fmt.Sprintf("AI extraction failed: %v", err), Valid: true},
		})

		return fmt.Errorf("gemini extraction failed for result #%d: %w", payload.ResultID, err)
	}

	// Escalate to fallback model (e.g. gemini-4-hydrogen with thinking enabled) if Flash hit an OCR-solvable mismatch or low confidence
	if extracted.IsValidEC8AForm && !extracted.IsAIGenerated && utils.NeedsFallbackEscalation(extracted) {
		slog.Warn("escalating ambiguous sheet to fallback Gemini model", "result_id", payload.ResultID, "fallback_model", cfg.GeminiFallbackModel, "confidence", extracted.ConfidenceScore)
		if fbExtracted, fbRawJSON, fbErr := utils.ExtractPollingUnitResultFromImage(ctx, cfg.GeminiAPIKey, cfg.GeminiFallbackModel, payload.ResultSheetImageURL, false); fbErr != nil {
			slog.Warn("fallback Gemini extraction failed, keeping primary result", "result_id", payload.ResultID, "err", fbErr)
		} else {
			extracted = fbExtracted
			rawJSON = fbRawJSON
		}
	}

	// Clamp extracted counts to non-negative int32 before DB writes
	registeredVoters := clampNonNegInt32(extracted.RegisteredVoters)
	accreditedVoters := clampNonNegInt32(extracted.AccreditedVoters)
	ballotPapersIssued := clampNonNegInt32(extracted.BallotPapersIssued)
	unusedBallotPapers := clampNonNegInt32(extracted.UnusedBallotPapers)
	spoiledBallotPapers := clampNonNegInt32(extracted.SpoiledBallotPapers)
	rejectedVotes := clampNonNegInt32(extracted.RejectedVotes)
	validVotes := clampNonNegInt32(extracted.ValidVotes)
	usedBallotPapers := clampNonNegInt32(extracted.UsedBallotPapers)
	votesCast := clampNonNegInt32(extracted.VotesCast)

	// Validate integrity, EC8A arithmetic, turnout, and OCR confidence
	validation := utils.ValidateEC8AExtraction(extracted)
	status := validation.Status
	disputeCodes := validation.DisputeCodes
	disputedReason := utils.PgTextFromString(validation.DisputedReason)

	var confidence pgtype.Numeric
	_ = confidence.Scan(validation.ConfidenceScore)

	tx, err := redisTaskProcessor.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction for result #%d: %w", payload.ResultID, err)
	}
	defer tx.Rollback(ctx)
	qtx := redisTaskProcessor.queries.WithTx(tx)

	// Update the polling unit result record with extracted numbers
	updatedResult, err := qtx.UpdatePollingUnitResultAIExtraction(ctx, queries.UpdatePollingUnitResultAIExtractionParams{
		ID:                           payload.ResultID,
		RegisteredVoters:             registeredVoters,
		AccreditedVoters:             accreditedVoters,
		BallotPapersIssued:           ballotPapersIssued,
		UnusedBallotPapers:           unusedBallotPapers,
		SpoiledBallotPapers:          spoiledBallotPapers,
		VotesCast:                    votesCast,
		ValidVotes:                   validVotes,
		RejectedVotes:                rejectedVotes,
		UsedBallotPapers:             usedBallotPapers,
		SerialNumber:                 utils.PgTextFromString(strings.TrimSpace(extracted.SerialNumber)),
		SheetDate:                    utils.PgDateFromString(strings.TrimSpace(extracted.SheetDate)),
		PresidingOfficerName:         utils.PgTextFromString(strings.TrimSpace(extracted.PresidingOfficerName)),
		HasPresidingOfficerSignature: extracted.HasPresidingOfficerSignature,
		Status:                       status,
		AiExtractedData:              rawJSON,
		IsValidResultSheet:           utils.PgBool(extracted.IsValidEC8AForm),
		ResultIsAiGenerated:          utils.PgBool(extracted.IsAIGenerated),
		AiConfidenceScore:            confidence,
		DisputeCodes:                 disputeCodes,
		DisputedReason:               disputedReason,
	})
	if err != nil {
		return fmt.Errorf("failed to save AI extracted data for result #%d: %w", payload.ResultID, err)
	}

	// saves each of the parties scores at this polling unit
	if err := savePollingUnitResultScores(ctx, qtx, payload.ResultID, updatedResult.ElectionID, updatedResult.ElectionGroupID, updatedResult.PollingUnitID, extracted.Parties); err != nil {
		return err
	}

	// Commit the updated result and all party scores together
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit AI extraction for result #%d: %w", payload.ResultID, err)
	}

	slog.Info("successfully extracted and saved AI result", "result_id", payload.ResultID, "status", status)

	// Credit agent "results" earnings only after AI verifies the image is a genuine EC8A sheet
	if updatedResult.AssignmentID.Valid && extracted.IsValidEC8AForm && !extracted.IsAIGenerated {
		if err := redisTaskProcessor.taskDistributor.DistributeTaskCalculateAgentEarnings(ctx, &CalculateAgentEarningsPayload{
			AssignmentID: updatedResult.AssignmentID.Int64,
			TaskType:     "results",
		}); err != nil {
			slog.Error("failed to enqueue agent earnings task", "result_id", payload.ResultID, "assignment_id", updatedResult.AssignmentID.Int64, "err", err)
		}
	}

	// Trigger consensus calculation and hierarchical rollup (include disputed sheets so flagged results still ascend)
	if status == constants.ResultStatusAIVerified || status == constants.ResultStatusDisputed {
		err = redisTaskProcessor.taskDistributor.DistributeTaskCalculateFinalResult(ctx, &CalculateFinalResultPayload{
			ElectionID:    payload.ElectionID,
			PartyID:       updatedResult.PartyID,
			PollingUnitID: payload.PollingUnitID,
		})
		if err != nil {
			slog.Error("failed to enqueue calculate final result task", "err", err)
		}
	}

	return nil
}

// savePollingUnitResultScores replaces normalized per-party scores for a polling unit result inside a transaction.
func savePollingUnitResultScores(
	ctx context.Context,
	qtx *queries.Queries,
	resultID int64,
	electionID, electionGroupID, pollingUnitID int32,
	parties []utils.GeminiExtractedPartyScore,
) error {
	if err := qtx.DeletePollingUnitResultScoresByResultID(ctx, resultID); err != nil {
		return fmt.Errorf("failed to clear old scores for result #%d: %w", resultID, err)
	}

	outcomes := utils.ComputePartyScoreOutcomes(parties)

	// loop through the parties returned from the extraction
	for _, partyExtract := range parties {
		// Normalize party acronym to match uq_pu_result_score_party and skip blank rows
		shortName := strings.ToUpper(strings.TrimSpace(partyExtract.PartyShortName))
		if shortName == "" {
			continue
		}

		// Upsert so duplicate party entries from OCR update in place instead of violating the unique index
		if _, err := qtx.UpsertPollingUnitResultScore(ctx, queries.UpsertPollingUnitResultScoreParams{
			ResultID:        resultID,
			ElectionID:      electionID,
			ElectionGroupID: electionGroupID,
			PollingUnitID:   pollingUnitID,
			PartyShortName:  shortName,
			VoteCount:       clampNonNegInt32(partyExtract.VoteCount),
			Outcome:         outcomes[shortName],
			AgentName:       utils.PgTextFromString(strings.TrimSpace(partyExtract.AgentName)),
			HasSignature:    partyExtract.HasSignature,
		}); err != nil {
			return fmt.Errorf("failed to save score for party %s on result #%d: %w", shortName, resultID, err)
		}
	}

	return nil
}
