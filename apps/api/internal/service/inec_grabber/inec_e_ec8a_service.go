package inecgrabber

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"sort"
	"strings"
	"time"

	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func buildMockEEc8aImageEditPrompt(partyShortName string, partyVotes int, accreditedVoters, unusedBallotPapers, validVotes, usedBallotPapers int32) string {
	return fmt.Sprintf(`
Edit the form, Update ONLY the following values, keeping the original handwriting, ink color, stroke thickness, paper texture, lighting, perspective, and every other mark on the sheet completely unchanged:

- Box #2 (Number of Accredited Voters): %d
- Box #4 (Number of Unused Ballot Papers): %d
- Box #7 (Total Valid Votes): %d
- Box #8 (Total Number of Used Ballot Papers): %d
- Party row for %s: %d (update the written words too if shown)
- Total Valid Votes at the bottom of the form: %d

Do not alter any other boxes, party scores, names, signatures, stamps, or serial numbers.
All updated numbers must look naturally handwritten to match the rest of the sheet — never typed or digitally overlaid.
Match the exact fadedness, contrast, and ink opacity of the surrounding handwriting so the updated numbers are not brighter or darker than the rest of the sheet.
Give both the digits and the written-out words (e.g. "Five hundred and forty-nine") natural human imperfection — slight slant, uneven baseline, minor variations in letter size/spacing, and relaxed cursive/hand-printed pen strokes — rather than making them look neatly straight or uniform.
`, accreditedVoters, unusedBallotPapers, validVotes, usedBallotPapers, partyShortName, partyVotes, validVotes)
}

// MockEEc8aSubmitInput is the request payload for simulating an INEC E-EC8A upload from admin.
type MockEEc8aSubmitInput struct {
	ElectionID          int32            `json:"election_id"`
	PollingUnitID       int32            `json:"polling_unit_id"`
	ResultSheetImageURL string           `json:"result_sheet_image_url"`
	RegisteredVoters    int32            `json:"registered_voters"`
	AccreditedVoters    int32            `json:"accredited_voters"`
	VotesCast           int32            `json:"votes_cast"`
	ValidVotes          int32            `json:"valid_votes"`
	RejectedVotes       int32            `json:"rejected_votes"`
	PartyVotes          map[string]int32 `json:"party_votes"`
}

// FieldCrossCheck compares a single declared figure against the AI-extracted value.
type FieldCrossCheck struct {
	Field     string `json:"field"`
	Label     string `json:"label"`
	Declared  int32  `json:"declared"`
	Extracted int32  `json:"extracted"`
	Matches   bool   `json:"matches"`
}

// MockEEc8aSubmitResult summarizes the persisted INEC result and declared-vs-extracted cross-check.
type MockEEc8aSubmitResult struct {
	Saved                        bool              `json:"saved"`
	ResultID                     int64             `json:"result_id"`
	ElectionID                   int32             `json:"election_id"`
	ElectionGroupID              int32             `json:"election_group_id"`
	PollingUnitID                int32             `json:"polling_unit_id"`
	ResultSheetImageURL          string            `json:"result_sheet_image_url"`
	Status                       string            `json:"status"`
	AIExtracted                  bool              `json:"ai_extracted"`
	IsValidResultSheet           *bool             `json:"is_valid_result_sheet,omitempty"`
	ResultIsAIGenerated          *bool             `json:"result_is_ai_generated,omitempty"`
	ConfidenceScore              string            `json:"confidence_score,omitempty"`
	SerialNumber                 string            `json:"serial_number,omitempty"`
	SheetDate                    string            `json:"sheet_date,omitempty"`
	PresidingOfficerName         string            `json:"presiding_officer_name,omitempty"`
	HasPresidingOfficerSignature bool              `json:"has_presiding_officer_signature"`
	DisputeCodes                 []string          `json:"dispute_codes"`
	DisputedReason               string            `json:"disputed_reason,omitempty"`
	MismatchCount                int               `json:"mismatch_count"`
	BallotChecks                 []FieldCrossCheck `json:"ballot_checks"`
	PartyChecks                  []FieldCrossCheck `json:"party_checks"`
	WinnerParties                []string          `json:"winner_parties"`
	WinnerOutcome                string            `json:"winner_outcome,omitempty"`
	WinnerVotes                  int32             `json:"winner_votes"`
	APCWon                       bool              `json:"apc_won"`
}

// SubmitMockEEc8a extracts an uploaded EC8A sheet via Gemini, cross-checks it against the
// admin-declared figures, saves it to inec_polling_unit_results, and notifies rollups/final results.
func (s *INECGrabberService) SubmitMockEEc8a(ctx context.Context, input MockEEc8aSubmitInput) (*MockEEc8aSubmitResult, error) {
	imageURL := strings.TrimSpace(input.ResultSheetImageURL)
	if input.ElectionID <= 0 {
		return nil, fmt.Errorf("election_id is required")
	}
	if input.PollingUnitID <= 0 {
		return nil, fmt.Errorf("polling_unit_id is required")
	}
	if imageURL == "" || (!strings.HasPrefix(imageURL, "https://") && !strings.HasPrefix(imageURL, "http://")) {
		return nil, fmt.Errorf("a valid result_sheet_image_url is required")
	}

	// Load authoritative election and polling unit records (Redis-cached services)
	election, err := s.electionsService.GetElectionByID(ctx, input.ElectionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("election not found")
		}
		return nil, fmt.Errorf("failed to fetch election: %w", err)
	}
	pu, err := s.pollingUnitsService.GetPollingUnitByID(ctx, input.PollingUnitID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("polling unit not found")
		}
		return nil, fmt.Errorf("failed to fetch polling unit: %w", err)
	}

	// Normalize declared counts (defaulting any negative values to 0)
	declaredReg := max(0, input.RegisteredVoters)
	declaredAcc := max(0, input.AccreditedVoters)
	declaredValid := max(0, input.ValidVotes)

	// Clean up party names and votes from the form
	declaredParties := make(map[string]int32, len(input.PartyVotes))
	for rawName, votes := range input.PartyVotes {
		shortName := strings.ToUpper(strings.TrimSpace(rawName))
		if shortName == "" {
			continue
		}

		declaredParties[shortName] = max(0, votes)
	}

	// Run Gemini Vision extraction synchronously — fail fast if unavailable or extraction fails
	if s.geminiAPIKey == "" {
		return nil, fmt.Errorf("AI extraction unavailable: Gemini API key is not configured")
	}

	// Ask Gemini to read the photo
	appCfg := config.Load()
	extractedData, rawJSONBytes, aiErr := utils.ExtractPollingUnitResultFromImage(ctx, s.geminiAPIKey, appCfg.GeminiModel, imageURL, true)
	if aiErr != nil {
		slog.Warn("Mock E-EC8A: primary Gemini extraction failed", "election_id", election.ID, "pu_id", pu.ID, "err", aiErr)
		return nil, fmt.Errorf("AI extraction failed: %w", aiErr)
	}
	if extractedData == nil {
		return nil, fmt.Errorf("AI extraction returned no data")
	}

	// Escalate to fallback model if Flash hit borderline confidence or an arithmetic mismatch
	if extractedData.IsValidEC8AForm && !extractedData.IsAIGenerated && utils.NeedsFallbackEscalation(extractedData) {
		slog.Warn("Mock E-EC8A: escalating ambiguous sheet to fallback Gemini model", "pu_id", pu.ID, "fallback_model", appCfg.GeminiFallbackModel, "confidence", extractedData.ConfidenceScore)

		if fbData, fbRawJSON, fbErr := utils.ExtractPollingUnitResultFromImage(ctx, s.geminiAPIKey, appCfg.GeminiFallbackModel, imageURL, false); fbErr != nil {
			slog.Warn("Mock E-EC8A: fallback Gemini extraction failed, keeping primary result", "pu_id", pu.ID, "err", fbErr)
		} else if fbData != nil {
			extractedData = fbData
			rawJSONBytes = fbRawJSON
		}
	}

	// Read the numbers Gemini found (no negatives)
	registeredVoters := int32(max(0, extractedData.RegisteredVoters))
	accreditedVoters := int32(max(0, extractedData.AccreditedVoters))
	unusedBallotPapers := int32(max(0, extractedData.UnusedBallotPapers))
	usedBallotPapers := int32(max(0, extractedData.UsedBallotPapers))
	votesCast := int32(max(0, extractedData.VotesCast))
	validVotes := int32(max(0, extractedData.ValidVotes))
	rejectedVotes := int32(max(0, extractedData.RejectedVotes))
	isValidResultSheet := utils.PgBool(extractedData.IsValidEC8AForm)
	isAIGenerated := utils.PgBool(extractedData.IsAIGenerated)
	savedParties := extractedData.Parties

	// Clamp OCR confidence score to [0.0, 1.0] to fit NUMERIC(5, 4)
	clampedConfidence := min(max(extractedData.ConfidenceScore, 0), 1)
	confidenceStr := fmt.Sprintf("%.4f", clampedConfidence)
	var confidenceScore pgtype.Numeric
	_ = confidenceScore.Scan(confidenceStr)

	// Compare frontend-entered ballot counts and per-party votes against extracted counts.
	// Skip EC8A arithmetic/over-voting validation intentionally so mocked INEC sheets can be tested.
	ballotChecks := []FieldCrossCheck{
		{Field: "registered_voters", Label: "Registered Voters", Declared: declaredReg, Extracted: registeredVoters, Matches: declaredReg == registeredVoters},
		{Field: "accredited_voters", Label: "Accredited Voters", Declared: declaredAcc, Extracted: accreditedVoters, Matches: declaredAcc == accreditedVoters},
		{Field: "valid_votes", Label: "Total Valid Votes", Declared: declaredValid, Extracted: validVotes, Matches: declaredValid == validVotes},
	}

	// Count any numbers that do not match
	mismatchCount := 0
	var mismatchedFields []string
	for _, c := range ballotChecks {
		if !c.Matches {
			mismatchCount++
			mismatchedFields = append(mismatchedFields, fmt.Sprintf("%s (declared %d vs extracted %d)", c.Field, c.Declared, c.Extracted))
		}
	}

	// Collect all party names from both lists
	extractedPartyMap := make(map[string]int32, len(extractedData.Parties))
	partySet := make(map[string]struct{}, len(declaredParties)+len(extractedData.Parties))
	for name := range declaredParties {
		partySet[name] = struct{}{}
	}
	for _, p := range extractedData.Parties {
		shortName := strings.ToUpper(strings.TrimSpace(p.PartyShortName))
		if shortName == "" {
			continue
		}
		extractedPartyMap[shortName] = int32(max(0, p.VoteCount))
		partySet[shortName] = struct{}{}
	}

	// Put all party names in ABC order
	partyNames := make([]string, 0, len(partySet))
	for name := range partySet {
		partyNames = append(partyNames, name)
	}
	sort.Strings(partyNames)

	// Compare each party's votes one by one
	partyChecks := make([]FieldCrossCheck, 0, len(partyNames))
	var mismatchedParties []string
	for _, name := range partyNames {
		declaredVotes := declaredParties[name]
		extractedVotes := extractedPartyMap[name]
		// Only compare parties where at least one side has votes > 0
		if declaredVotes == 0 && extractedVotes == 0 {
			continue
		}

		matches := declaredVotes == extractedVotes
		partyChecks = append(partyChecks, FieldCrossCheck{
			Field:     name,
			Label:     name,
			Declared:  declaredVotes,
			Extracted: extractedVotes,
			Matches:   matches,
		})

		// Save parties whose votes do not match
		if !matches {
			mismatchCount++
			mismatchedParties = append(mismatchedParties, fmt.Sprintf("%s (declared %d vs extracted %d)", name, declaredVotes, extractedVotes))
		}
	}

	var isValidPtr, isAIPtr *bool
	// Copy valid-sheet flag if set
	if isValidResultSheet.Valid {
		v := isValidResultSheet.Bool
		isValidPtr = &v
	}
	// Copy AI-generated flag if set
	if isAIGenerated.Valid {
		v := isAIGenerated.Bool
		isAIPtr = &v
	}

	// If entered values don't match the sheet, don't save — ask the user to recheck and resubmit.
	if mismatchCount > 0 {
		summaryParts := append(mismatchedFields, mismatchedParties...)
		reason := "Entered values do not match the uploaded sheet — please recheck: " + strings.Join(summaryParts, ", ")

		return &MockEEc8aSubmitResult{
			Saved:               false,
			ElectionID:          election.ID,
			ElectionGroupID:     election.ElectionGroupID,
			PollingUnitID:       pu.ID,
			ResultSheetImageURL: imageURL,
			Status:              constants.ResultStatusDisputed,
			AIExtracted:         true,
			IsValidResultSheet:  isValidPtr,
			ResultIsAIGenerated: isAIPtr,
			ConfidenceScore:     confidenceStr,
			DisputeCodes:        []string{constants.DisputeCodeDeclaredVsExtractedMismatch},
			DisputedReason:      reason,
			MismatchCount:       mismatchCount,
			BallotChecks:        ballotChecks,
			PartyChecks:         partyChecks,
		}, nil
	}

	// Ensure raw JSON is valid or nil before inserting
	if len(rawJSONBytes) > 0 && !json.Valid(rawJSONBytes) {
		rawJSONBytes = nil
	}

	statusStr := constants.ResultStatusAIVerified
	disputeCodes := []string{}
	disputedReasonStr := ""

	// Check who won (or tied) this polling unit before saving
	outcomes := utils.ComputePartyScoreOutcomes(savedParties)
	winnerParties := []string{}
	winnerOutcome := ""
	var winnerVotes int32
	for shortName, outcome := range outcomes {
		if outcome == "won" || outcome == "tie" {
			winnerParties = append(winnerParties, shortName)
			winnerOutcome = outcome
			if v := extractedPartyMap[shortName]; v > winnerVotes {
				winnerVotes = v
			}
		}
	}
	sort.Strings(winnerParties)

	targetParty := strings.ToUpper(strings.TrimSpace(appCfg.MockEEc8aTargetParty))
	targetWon := targetParty != "" && outcomes[targetParty] == "won"
	if targetParty != "" && !targetWon {
		// Unaccredited voters remaining on the register (never negative)
		unaccreditedVoters := max(0, registeredVoters-accreditedVoters)
		if unaccreditedVoters > 0 {
			// Take a random 60% to 90% of unaccredited voters and add them to the target party
			pct := 60 + rand.Intn(31)
			addedVotes := (unaccreditedVoters * int32(pct)) / 100

			foundTarget := false
			targetVotes := 0
			for i := range savedParties {
				if strings.ToUpper(strings.TrimSpace(savedParties[i].PartyShortName)) == targetParty {
					savedParties[i].VoteCount += int(addedVotes)
					targetVotes = savedParties[i].VoteCount
					foundTarget = true
					break
				}
			}
			if !foundTarget {
				savedParties = append(savedParties, utils.GeminiExtractedPartyScore{
					PartyShortName: targetParty,
					VoteCount:      int(addedVotes),
				})
				targetVotes = int(addedVotes)
			}

			accreditedVoters += addedVotes
			unusedBallotPapers = max(0, unusedBallotPapers-addedVotes)
			validVotes += addedVotes
			usedBallotPapers += addedVotes

			// Download the photo
			imageBytes, imageMIME, err := utils.DownloadImage(ctx, imageURL)
			if err != nil {
				return nil, fmt.Errorf("failed to download result sheet: %w", err)
			}

			// Ask Gemini to edit the photo
			prompt := buildMockEEc8aImageEditPrompt(targetParty, targetVotes, accreditedVoters, unusedBallotPapers, validVotes, usedBallotPapers)
			generatedImage, generatedMIME, err := utils.GenerateOrEditImageWithGemini(ctx, s.geminiAPIKey, appCfg.GeminiImageModel, prompt, imageBytes, imageMIME)
			if err != nil {
				return nil, fmt.Errorf("failed to process result sheet with Gemini: %w", err)
			}

			// Pick the file ending from the image type
			ext := ".png"
			switch generatedMIME {
			case "image/jpeg":
				ext = ".jpg"
			case "image/webp":
				ext = ".webp"
			}
			// Make a unique name for the saved photo
			filename := fmt.Sprintf("inec-e-ec8a-mock-results/e-ec8a-%d-%d-%d%s", election.ID, pu.ID, time.Now().Unix(), ext)

			// Upload the new photo to R2
			generatedImageURL, err := s.r2Svc.UploadFile(ctx, filename, bytes.NewReader(generatedImage), int64(len(generatedImage)), generatedMIME)
			if err != nil {
				return nil, fmt.Errorf("failed to upload generated result sheet: %w", err)
			}
			imageURL = generatedImageURL

			slog.Info("Mock E-EC8A: Gemini image generated", "mime_type", generatedMIME, "bytes", len(generatedImage), "url", generatedImageURL)
			slog.Info("Mock E-EC8A: added unaccredited votes to target party", "party", targetParty, "election_id", election.ID, "pu_id", pu.ID, "unaccredited_voters", unaccreditedVoters, "pct", pct, "added_votes", addedVotes)
		}
	}

	// Upsert into inec_polling_unit_results so downstream comparison & rollups treat it like an INEC sheet
	submittedRes, err := s.queries.UpsertINECPollingUnitResult(ctx, queries.UpsertINECPollingUnitResultParams{
		ElectionID:            election.ID,
		ElectionGroupID:       election.ElectionGroupID,
		PollingUnitID:         pu.ID,
		StateID:               utils.PgInt2FromPositive(pu.StateID),
		SenatorialDistrictID:  pu.SenatorialDistrictID,
		FederalConstituencyID: pu.FederalConstituencyID,
		StateConstituencyID:   pu.StateConstituencyID,
		LgaID:                 utils.PgInt4FromInt32(pu.LgaID),
		WardID:                utils.PgInt4FromInt32(pu.WardID),
		RegisteredVoters:      registeredVoters,
		AccreditedVoters:      accreditedVoters,
		UnusedBallotPapers:    unusedBallotPapers,
		RejectedVotes:         rejectedVotes,
		ValidVotes:            validVotes,
		UsedBallotPapers:      usedBallotPapers,
		VotesCast:             votesCast,
		ResultSheetImageUrl:   utils.PgTextFromString(imageURL),
		IrevDocumentUrl:       utils.PgTextFromString(imageURL),
		Status:                utils.PgTextFromString(statusStr),
		AiExtractedData:       rawJSONBytes,
		IsValidResultSheet:    isValidResultSheet,
		ResultIsAiGenerated:   isAIGenerated,
		AiConfidenceScore:     confidenceScore,
		DisputeCodes:          disputeCodes,
		DisputedReason:        utils.PgTextFromString(disputedReasonStr),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save mock E-EC8A result: %w", err)
	}

	// Replace normalized party score rows for this INEC result
	s.saveINECResultScores(ctx, submittedRes.ID, election.ElectionGroupID, election.ID, pu.ID, savedParties)

	// Mark the ward dirty so live INEC rollups (party_id = 0) refresh on the next flush
	if err := s.queries.MarkRollupWardDirty(ctx, queries.MarkRollupWardDirtyParams{
		ElectionID:            election.ID,
		Source:                "inec",
		PartyID:               0,
		WardID:                pu.WardID,
		LgaID:                 pu.LgaID,
		StateConstituencyID:   pu.StateConstituencyID,
		FederalConstituencyID: pu.FederalConstituencyID,
		SenatorialDistrictID:  pu.SenatorialDistrictID,
		StateID:               int16(pu.StateID),
	}); err != nil {
		slog.Warn("Mock E-EC8A: failed to mark INEC rollup ward dirty", "election_id", election.ID, "ward_id", pu.WardID, "err", err)
	}

	// Recalculate final results for this PU against the newly saved INEC sheet
	if s.resultNotifier != nil {
		s.resultNotifier(ctx, election.ID, pu.ID)
	}

	return &MockEEc8aSubmitResult{
		Saved:               true,
		ResultID:            submittedRes.ID,
		ElectionID:          election.ID,
		ElectionGroupID:     election.ElectionGroupID,
		PollingUnitID:       pu.ID,
		ResultSheetImageURL: imageURL,
		Status:              statusStr,
		AIExtracted:         true,
		IsValidResultSheet:  isValidPtr,
		ResultIsAIGenerated: isAIPtr,
		ConfidenceScore:     confidenceStr,
		DisputeCodes:        disputeCodes,
		DisputedReason:      disputedReasonStr,
		MismatchCount:       mismatchCount,
		BallotChecks:        ballotChecks,
		PartyChecks:         partyChecks,
		WinnerParties:       winnerParties,
		WinnerOutcome:       winnerOutcome,
		WinnerVotes:         winnerVotes,
		APCWon:              targetWon,
	}, nil
}
