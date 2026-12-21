package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"free9ja/api/internal/constants"

	"google.golang.org/genai"
)

// GeminiExtractedCollationPartyScore maps a party column in the TOTAL NO. OF VOTES row of EC8B/EC8C/EC8D.
type GeminiExtractedCollationPartyScore struct {
	PartyShortName string `json:"party_short_name"`
	VoteCount      int    `json:"vote_count"`
	HasSignature   bool   `json:"has_signature"`
}

// GeminiExtractedCollationResult is the Phase 1 JSON output for INEC collation sheets (EC8B, EC8C, EC8D).
// Only the header, footer certification, and TOTAL NO. OF VOTES summary row are extracted.
type GeminiExtractedCollationResult struct {
	FormTypeDetected             string                               `json:"form_type_detected"`
	StateName                    string                               `json:"state_name"`
	LgaName                      string                               `json:"lga_name"`
	WardName                     string                               `json:"ward_name"`
	SerialNumber                 string                               `json:"serial_number"`
	RegisteredVoters             int                                  `json:"registered_voters"`
	AccreditedVoters             int                                  `json:"accredited_voters"`
	ValidVotes                   int                                  `json:"valid_votes"`
	RejectedVotes                int                                  `json:"rejected_votes"`
	VotesCast                    int                                  `json:"votes_cast"`
	CollationOfficerName         string                               `json:"collation_officer_name"`
	HasCollationOfficerSignature bool                                 `json:"has_collation_officer_signature"`
	SheetDate                    string                               `json:"sheet_date"`
	Parties                      []GeminiExtractedCollationPartyScore `json:"parties"`
	IsValidCollationForm         bool                                 `json:"is_valid_collation_form"`
	IsAIGenerated                bool                                 `json:"is_ai_generated"`
	ConfidenceScore              float64                              `json:"confidence_score"`
}

const collationExtractionPromptTemplate = `
You are an expert election data extractor for the Nigerian Independent National Electoral Commission (INEC).
Your task is to analyze the provided INEC collation summary sheet image (expected form: %s — EC8B Ward, EC8C LGA, or EC8D State collation) and extract ONLY:
1. The sheet HEADER metadata.
2. The single "TOTAL NO. OF VOTES" summary row (DO NOT transcribe individual polling unit, ward, or LGA grid rows).
3. The footer Collation Officer certification details and party agent signatures.

IMPORTANT IMAGE HANDLING:
- The image may be rotated sideways or upside down (90°, 180°, or 270°). Mentally rotate/orient it upright before reading ANY text or numbers.
- Handwritten cells written as "NIL", "Nil", "nil", "-", "—", or left blank MUST be recorded as 0 without lowering "confidence_score".

Extract the following fields strictly as written (do NOT guess unreadable values or force arithmetic to match):
1. "form_type_detected": Normalized form code printed at top right, e.g. "EC8B", "EC8C", "EC8D", "EC8A" (strip parentheses/roman numerals like "(I)" or "(1)"). Return "" if illegible.
2. "state_name": State name printed/written in the header (e.g. "ANAMBRA").
3. "lga_name": Local Government Area name printed/written in the header (e.g. "DUNUKOFIA", or "" if not present on EC8D).
4. "ward_name": Registration Area / Ward name printed/written in the header (e.g. "NAWGU II", or "" if not present on EC8C/EC8D).
5. "serial_number": Form Serial Number at top right (e.g. "S/N: 0005" -> "0005").
6. "registered_voters": Total Number of Registered Voters from the "TOTAL NO. OF VOTES" row (remove commas, e.g. "2,344" -> 2344).
7. "accredited_voters": Total Number of Accredited Voters from the "TOTAL NO. OF VOTES" row.
8. "valid_votes": Total Valid Votes from the "TOTAL NO. OF VOTES" row.
9. "rejected_votes": Total Rejected Votes from the "TOTAL NO. OF VOTES" row ("NIL" / "-" / blank -> 0).
10. "votes_cast": Total Votes Cast from the "TOTAL NO. OF VOTES" row.
11. "parties": Every printed political party column in order from the "TOTAL NO. OF VOTES" row ONLY:
    - "party_short_name": standard acronym (e.g. A, AA, AAC, ADC, ADP, APC, APGA, APM, APP, BP, LP, NNPP, NRM, PDP, PRP, SDP, YPP, ZLP).
    - "vote_count": integer from the "TOTAL NO. OF VOTES" row ("NIL" / "-" / blank -> 0).
    - "has_signature": true if a signature or thumbprint/mark is present next to that party in the footer signature section.
12. "collation_officer_name": Name of the Collation Officer written in the bottom footer.
13. "has_collation_officer_signature": true if the Collation Officer's signature or official INEC stamp is present in the bottom footer.
14. "sheet_date": Date written in the Collation Officer certification section normalized to YYYY-MM-DD (e.g. "18/03/23" -> "2023-03-18", or "" if blank/illegible).
15. "is_valid_collation_form": true if this is genuinely an INEC collation summary sheet (EC8B/EC8C/EC8D or variant) with a "TOTAL NO. OF VOTES" row; false for selfies, blank/unreadable images, unrelated documents, or single polling unit sheets (EC8A).
16. "is_ai_generated": true if the image shows signs of AI generation or digital manipulation.
17. "confidence_score": Overall legibility confidence for the header, footer, and TOTAL NO. OF VOTES row from 0.0 to 1.0.

If a handwritten digit in the TOTAL row is smudged or illegible, return 0 and lower "confidence_score" accordingly. Return strict JSON matching the provided response schema.
`

var collationExtractionSchema = &genai.Schema{
	Type: genai.TypeObject,
	Properties: map[string]*genai.Schema{
		"form_type_detected":              {Type: genai.TypeString},
		"state_name":                      {Type: genai.TypeString},
		"lga_name":                        {Type: genai.TypeString},
		"ward_name":                       {Type: genai.TypeString},
		"serial_number":                   {Type: genai.TypeString},
		"registered_voters":               {Type: genai.TypeInteger},
		"accredited_voters":               {Type: genai.TypeInteger},
		"valid_votes":                     {Type: genai.TypeInteger},
		"rejected_votes":                  {Type: genai.TypeInteger},
		"votes_cast":                      {Type: genai.TypeInteger},
		"collation_officer_name":          {Type: genai.TypeString},
		"has_collation_officer_signature": {Type: genai.TypeBoolean},
		"sheet_date":                      {Type: genai.TypeString},
		"parties": {
			Type: genai.TypeArray,
			Items: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"party_short_name": {Type: genai.TypeString},
					"vote_count":       {Type: genai.TypeInteger},
					"has_signature":    {Type: genai.TypeBoolean},
				},
				Required: []string{"party_short_name", "vote_count", "has_signature"},
			},
		},
		"is_valid_collation_form": {Type: genai.TypeBoolean},
		"is_ai_generated":         {Type: genai.TypeBoolean},
		"confidence_score":        {Type: genai.TypeNumber},
	},
	Required: []string{
		"form_type_detected", "state_name", "lga_name", "ward_name", "serial_number",
		"registered_voters", "accredited_voters", "valid_votes", "rejected_votes", "votes_cast",
		"collation_officer_name", "has_collation_officer_signature", "sheet_date",
		"parties", "is_valid_collation_form", "is_ai_generated", "confidence_score",
	},
}

// ExtractCollationResultFromImage downloads a collation sheet photo (EC8B/EC8C/EC8D) and extracts
// only its header, footer, and TOTAL NO. OF VOTES summary row using Gemini.
func ExtractCollationResultFromImage(ctx context.Context, apiKey, modelName, imageURL, expectedFormType string, lowThinking bool) (*GeminiExtractedCollationResult, []byte, error) {
	if apiKey == "" {
		return nil, nil, errors.New("gemini api key is not configured")
	}

	// Download the photo
	imgBytes, mimeType, err := downloadResultSheetImage(ctx, imageURL)
	if err != nil {
		return nil, nil, err
	}

	// Connect to Gemini
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	if modelName == "" {
		modelName = "gemini-3.8-flash"
	}

	// Put the photo and question together
	prompt := fmt.Sprintf(collationExtractionPromptTemplate, expectedFormType)
	parts := []*genai.Part{
		genai.NewPartFromBytes(imgBytes, mimeType),
		genai.NewPartFromText(prompt),
	}
	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}

	// Pick how hard Gemini should think
	thinkingLevel := genai.ThinkingLevelMedium
	if lowThinking {
		thinkingLevel = genai.ThinkingLevelLow
	}
	// Ask Gemini to reply in JSON matching our shape
	genCfg := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   collationExtractionSchema,
		ThinkingConfig: &genai.ThinkingConfig{
			ThinkingLevel: thinkingLevel,
		},
	}

	// Send the photo to Gemini
	resp, err := client.Models.GenerateContent(ctx, modelName, contents, genCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("gemini collation extraction failed: %w", err)
	}

	// Read the text Gemini sent back
	rawJSON := resp.Text()
	if rawJSON == "" {
		return nil, nil, errors.New("gemini returned an empty response")
	}

	// Remove code fences if Gemini added any
	rawJSON = stripMarkdownJSONFence(rawJSON)

	// Turn the JSON text into Go data
	var extracted GeminiExtractedCollationResult
	if err := json.Unmarshal([]byte(rawJSON), &extracted); err != nil {
		return nil, []byte(rawJSON), fmt.Errorf("failed to parse gemini collation json: %w", err)
	}

	return &extracted, []byte(rawJSON), nil
}

// ValidateCollationExtraction runs authenticity, arithmetic, turnout, and confidence checks.
func ValidateCollationExtraction(extracted *GeminiExtractedCollationResult, expectedFormType string) EC8AValidationResult {
	status := constants.ResultStatusAIVerified
	var disputeCodes []string
	var disputeReasons []string

	// Track problems without adding the same code twice
	seenCodes := make(map[string]bool)
	addDispute := func(code, reason string) {
		if !seenCodes[code] {
			seenCodes[code] = true
			disputeCodes = append(disputeCodes, code)
		}

		disputeReasons = append(disputeReasons, reason)
	}

	// Flag fake or edited photos
	if extracted.IsAIGenerated {
		addDispute(constants.DisputeCodeAIGeneratedImage, "Collation sheet image flagged as potentially AI-generated or manipulated")
	}

	// Turn any negative numbers into 0
	registeredVoters := max(0, extracted.RegisteredVoters)
	accreditedVoters := max(0, extracted.AccreditedVoters)
	validVotes := max(0, extracted.ValidVotes)
	rejectedVotes := max(0, extracted.RejectedVotes)
	votesCast := max(0, extracted.VotesCast)
	confidenceScore := min(max(extracted.ConfidenceScore, 0), 1)

	// Check it is a genuine collation summary sheet (don't fail on printed form-code variants)
	if !extracted.IsValidCollationForm {
		addDispute(constants.DisputeCodeInvalidCollationForm, fmt.Sprintf("Uploaded image is not a valid INEC Form %s collation sheet", expectedFormType))
	} else {
		// 1. Arithmetic checks
		if validVotes+rejectedVotes != votesCast {
			addDispute(constants.DisputeCodeVoteArithmeticMismatch, fmt.Sprintf("Vote arithmetic mismatch: valid(%d) + rejected(%d) != cast(%d)", validVotes, rejectedVotes, votesCast))
		}
		if len(extracted.Parties) == 0 {
			addDispute(constants.DisputeCodeNoPartyScores, "No political party scores could be extracted from the TOTAL NO. OF VOTES row")
		} else {
			partySum := 0
			for _, p := range extracted.Parties {
				partySum += max(0, p.VoteCount)
			}

			if partySum != validVotes {
				addDispute(constants.DisputeCodePartySumMismatch, fmt.Sprintf("Party vote sum(%d) != valid_votes(%d)", partySum, validVotes))
			}
		}

		if accreditedVoters > 0 && votesCast > accreditedVoters {
			addDispute(constants.DisputeCodeOverVoting, fmt.Sprintf("Over-voting detected: votes_cast(%d) > accredited_voters(%d)", votesCast, accreditedVoters))
		}
		if registeredVoters > 0 && accreditedVoters > registeredVoters {
			addDispute(constants.DisputeCodeAccreditedExceedsRegistered, fmt.Sprintf("Accredited voters(%d) > registered_voters(%d)", accreditedVoters, registeredVoters))
		}

		// 2. OCR confidence threshold
		if confidenceScore < 0.6 {
			addDispute(constants.DisputeCodeLowConfidence, fmt.Sprintf("Low OCR confidence score (%.2f)", confidenceScore))
		}
	}

	// Mark as disputed if we found any problem
	if len(disputeReasons) > 0 {
		status = constants.ResultStatusDisputed
	}

	return EC8AValidationResult{
		Status:          status,
		DisputeCodes:    disputeCodes,
		DisputedReason:  strings.Join(disputeReasons, "; "),
		ConfidenceScore: fmt.Sprintf("%.4f", confidenceScore),
	}
}

// NeedsCollationFallbackEscalation returns true when low-thinking Flash hit borderline confidence or an arithmetic mismatch.
func NeedsCollationFallbackEscalation(extracted *GeminiExtractedCollationResult) bool {
	if extracted.ConfidenceScore < 0.75 {
		return true
	}

	// Turn any negative numbers into 0
	validVotes := max(0, extracted.ValidVotes)
	rejectedVotes := max(0, extracted.RejectedVotes)
	votesCast := max(0, extracted.VotesCast)

	// Retry if valid + rejected do not match total
	if validVotes+rejectedVotes != votesCast {
		return true
	}

	// Retry if party votes do not add up
	if len(extracted.Parties) > 0 {
		partySum := 0
		for _, p := range extracted.Parties {
			partySum += max(0, p.VoteCount)
		}

		if partySum != validVotes {
			return true
		}
	}

	return false
}
