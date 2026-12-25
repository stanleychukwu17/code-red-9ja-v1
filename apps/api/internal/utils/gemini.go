package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"free9ja/api/internal/constants"

	"google.golang.org/genai"
)

// GeminiExtractedPartyScore maps a party short name to its extracted vote count
type GeminiExtractedPartyScore struct {
	PartyShortName string `json:"party_short_name"`
	VoteCount      int    `json:"vote_count"`
	VotesInWords   string `json:"votes_in_words"`
	AgentName      string `json:"agent_name"`
	HasSignature   bool   `json:"has_signature"`
}

// GeminiExtractedResult is the expected JSON output from the Gemini model
type GeminiExtractedResult struct {
	RegisteredVoters             int                         `json:"registered_voters"`
	AccreditedVoters             int                         `json:"accredited_voters"`
	BallotPapersIssued           int                         `json:"ballot_papers_issued"`
	UnusedBallotPapers           int                         `json:"unused_ballot_papers"`
	SpoiledBallotPapers          int                         `json:"spoiled_ballot_papers"`
	RejectedVotes                int                         `json:"rejected_votes"`
	ValidVotes                   int                         `json:"valid_votes"`
	UsedBallotPapers             int                         `json:"used_ballot_papers"`
	VotesCast                    int                         `json:"votes_cast"`
	SerialNumber                 string                      `json:"serial_number"`
	SheetDate                    string                      `json:"sheet_date"`
	PresidingOfficerName         string                      `json:"presiding_officer_name"`
	HasPresidingOfficerSignature bool                        `json:"has_presiding_officer_signature"`
	Parties                      []GeminiExtractedPartyScore `json:"parties"`
	IsValidEC8AForm              bool                        `json:"is_valid_ec8a_form"`
	IsAIGenerated                bool                        `json:"is_ai_generated"`
	ConfidenceScore              float64                     `json:"confidence_score"`
}

const resultExtractionPrompt = `
You are an expert election data extractor for the Nigerian Independent National Electoral Commission (INEC).
Your task is to analyze the provided EC8A election result sheet image and extract all ballot accounting figures, party vote counts, and officer certification details.

Extract the following fields strictly as written on the sheet (do NOT guess or extrapolate unreadable values):
1. Box #1: Number of Voters on the Register ("registered_voters")
2. Box #2: Number of Accredited Voters ("accredited_voters")
3. Box #3: Number of Ballot Papers Issued to the Polling Unit ("ballot_papers_issued")
4. Box #4: Number of Unused Ballot Papers ("unused_ballot_papers")
5. Box #5: Number of Spoiled Ballot Papers ("spoiled_ballot_papers")
6. Box #6: Number of Rejected Ballots ("rejected_votes")
7. Box #7: Number of Total Valid Votes ("valid_votes")
8. Box #8: Total Number of Used Ballot Papers read as written from Box #8 ("used_ballot_papers")
9. Total Votes Cast: sum of Box #6 and Box #7 as written ("votes_cast")
10. Form Serial Number printed at the top right (e.g. "S/N: 0000037" -> "0000037") ("serial_number")
11. Date written in the bottom Presiding Officer certification section, normalized to YYYY-MM-DD (e.g. "21-02-2026" -> "2026-02-21", or "" if blank/illegible) ("sheet_date")
12. Name of the Presiding Officer written in the bottom certification section ("presiding_officer_name")
13. Whether the Presiding Officer's signature or official stamp is present at the bottom right ("has_presiding_officer_signature")
14. Every printed political party row in order ("parties"): standard acronym ("party_short_name", e.g. APC, PDP, LP, NNPP), votes in figures ("vote_count", use 0 if blank or "-"), votes in words ("votes_in_words", or "" if blank), polling agent name if clearly written ("agent_name"), and whether a signature/mark is present in the agent column ("has_signature").
15. Overall legibility confidence from 0.0 to 1.0 ("confidence_score").
16. Whether the image shows signs of AI generation or digital manipulation ("is_ai_generated").
17. Whether the image is genuinely an INEC Form EC8A Statement of Result of Poll from Polling Unit ("is_valid_ec8a_form" - set to false for selfies, blank/unreadable images, unrelated documents, or other form types such as EC8B/EC8C/EC40G).

For blank party vote cells ("IN FIGURES"), return 0 without lowering "confidence_score". If any handwritten number or summary box is smudged or illegible, return 0 and lower "confidence_score" accordingly. Return strict JSON matching the provided response schema.
`

var resultExtractionSchema = &genai.Schema{
	Type: genai.TypeObject,
	Properties: map[string]*genai.Schema{
		"registered_voters":               {Type: genai.TypeInteger},
		"accredited_voters":               {Type: genai.TypeInteger},
		"ballot_papers_issued":            {Type: genai.TypeInteger},
		"unused_ballot_papers":            {Type: genai.TypeInteger},
		"spoiled_ballot_papers":           {Type: genai.TypeInteger},
		"rejected_votes":                  {Type: genai.TypeInteger},
		"valid_votes":                     {Type: genai.TypeInteger},
		"used_ballot_papers":              {Type: genai.TypeInteger},
		"votes_cast":                      {Type: genai.TypeInteger},
		"serial_number":                   {Type: genai.TypeString},
		"sheet_date":                      {Type: genai.TypeString},
		"presiding_officer_name":          {Type: genai.TypeString},
		"has_presiding_officer_signature": {Type: genai.TypeBoolean},
		"parties": {
			Type: genai.TypeArray,
			Items: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"party_short_name": {Type: genai.TypeString},
					"vote_count":       {Type: genai.TypeInteger},
					"votes_in_words":   {Type: genai.TypeString},
					"agent_name":       {Type: genai.TypeString},
					"has_signature":    {Type: genai.TypeBoolean},
				},
				Required: []string{"party_short_name", "vote_count", "votes_in_words", "agent_name", "has_signature"},
			},
		},
		"is_valid_ec8a_form": {Type: genai.TypeBoolean},
		"is_ai_generated":    {Type: genai.TypeBoolean},
		"confidence_score":   {Type: genai.TypeNumber},
	},
	Required: []string{
		"registered_voters", "accredited_voters", "ballot_papers_issued", "unused_ballot_papers",
		"spoiled_ballot_papers", "rejected_votes", "valid_votes", "used_ballot_papers", "votes_cast",
		"serial_number", "sheet_date", "presiding_officer_name", "has_presiding_officer_signature",
		"parties", "is_valid_ec8a_form", "is_ai_generated", "confidence_score",
	},
}

// downloadResultSheetImage fetches image bytes and MIME type from a URL, respecting context cancellation.
func downloadResultSheetImage(ctx context.Context, imageURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create image request: %w", err)
	}

	imgResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to download result sheet image: %w", err)
	}
	defer imgResp.Body.Close()

	if imgResp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("failed to fetch image, status code: %d", imgResp.StatusCode)
	}

	imgBytes, err := io.ReadAll(imgResp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read image body: %w", err)
	}

	// Extract MIME type without parameters
	mimeType := strings.TrimSpace(strings.Split(imgResp.Header.Get("Content-Type"), ";")[0])
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(imgBytes)
	}

	return imgBytes, mimeType, nil
}

// stripMarkdownJSONFence removes optional ```json / ``` wrappers returned by Gemini.
func stripMarkdownJSONFence(raw string) string {
	raw = strings.TrimSpace(raw)

	if trimmed, ok := strings.CutPrefix(raw, "```json"); ok {
		raw = strings.TrimSuffix(trimmed, "```")
	} else if trimmed, ok := strings.CutPrefix(raw, "```"); ok {
		raw = strings.TrimSuffix(trimmed, "```")
	}

	return strings.TrimSpace(raw)
}

// ExtractPollingUnitResultFromImage downloads an image from a URL and uses Gemini to extract the vote counts.
// If modelName is empty, it falls back to "gemini-3.8-flash".
func ExtractPollingUnitResultFromImage(ctx context.Context, apiKey, modelName, imageURL string, lowThinking bool) (*GeminiExtractedResult, []byte, error) {
	if apiKey == "" {
		return nil, nil, errors.New("gemini api key is not configured")
	}

	// 1. Download the image bytes (respecting context deadline/cancellation)
	imgBytes, mimeType, err := downloadResultSheetImage(ctx, imageURL)
	if err != nil {
		return nil, nil, err
	}

	// 2. Initialize Gemini Client
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	// 3. Configure Model
	if modelName == "" {
		modelName = "gemini-3.8-flash"
	}

	// 4. Prepare prompt parts
	parts := []*genai.Part{
		genai.NewPartFromBytes(imgBytes, mimeType),
		genai.NewPartFromText(resultExtractionPrompt),
	}
	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}

	// 5. Generate Content
	thinkingLevel := genai.ThinkingLevelMedium
	if lowThinking {
		thinkingLevel = genai.ThinkingLevelLow
	}
	genCfg := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   resultExtractionSchema,
		ThinkingConfig: &genai.ThinkingConfig{
			ThinkingLevel: thinkingLevel,
		},
	}
	resp, err := client.Models.GenerateContent(ctx, modelName, contents, genCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("gemini generation failed: %w", err)
	}

	rawJSON := resp.Text()
	if rawJSON == "" {
		return nil, nil, errors.New("gemini returned an empty response")
	}

	rawJSON = stripMarkdownJSONFence(rawJSON)

	var extractedData GeminiExtractedResult
	if err := json.Unmarshal([]byte(rawJSON), &extractedData); err != nil {
		return nil, []byte(rawJSON), fmt.Errorf("failed to parse gemini json: %w", err)
	}

	return &extractedData, []byte(rawJSON), nil
}

// EC8AValidationResult holds the status, dispute details, and formatted confidence from validating a Gemini extraction.
type EC8AValidationResult struct {
	Status          string
	DisputeCodes    []string
	DisputedReason  string
	ConfidenceScore string
}

// ValidateEC8AExtraction runs EC8A arithmetic, turnout, authenticity, and confidence checks on extracted results.
func ValidateEC8AExtraction(extracted *GeminiExtractedResult) EC8AValidationResult {
	status := constants.ResultStatusAIVerified
	var disputeCodes []string
	var disputeReasons []string

	// Helper to record each dispute reason and keep disputeCodes deduplicated
	seenCodes := make(map[string]bool)
	addDispute := func(code, reason string) {
		if !seenCodes[code] {
			seenCodes[code] = true
			disputeCodes = append(disputeCodes, code)
		}
		disputeReasons = append(disputeReasons, reason)
	}

	// Flag if Gemini suspects the sheet image was AI-generated or edited
	if extracted.IsAIGenerated {
		addDispute(constants.DisputeCodeAIGeneratedImage, "Result sheet image flagged as potentially AI-generated or manipulated")
	}

	// Treat any negative OCR numbers as 0 before running math checks
	registeredVoters := max(0, extracted.RegisteredVoters)
	accreditedVoters := max(0, extracted.AccreditedVoters)
	spoiledBallotPapers := max(0, extracted.SpoiledBallotPapers)
	rejectedVotes := max(0, extracted.RejectedVotes)
	validVotes := max(0, extracted.ValidVotes)
	usedBallotPapers := max(0, extracted.UsedBallotPapers)
	votesCast := max(0, extracted.VotesCast)

	// Clamp OCR confidence score to [0.0, 1.0] to fit NUMERIC(5, 4)
	confidenceScore := min(max(extracted.ConfidenceScore, 0), 1)

	if !extracted.IsValidEC8AForm {
		addDispute(constants.DisputeCodeInvalidEC8AForm, "Uploaded image is not a valid INEC Form EC8A result sheet")
	} else {
		if validVotes+rejectedVotes != votesCast {
			addDispute(constants.DisputeCodeVoteArithmeticMismatch, fmt.Sprintf("Vote arithmetic mismatch: valid(%d) + rejected(%d) != cast(%d)", validVotes, rejectedVotes, votesCast))
		}
		if usedBallotPapers > 0 && spoiledBallotPapers+rejectedVotes+validVotes != usedBallotPapers {
			addDispute(constants.DisputeCodeUsedBallotsMismatch, fmt.Sprintf("Used ballots mismatch: spoiled(%d) + rejected(%d) + valid(%d) != used(%d)", spoiledBallotPapers, rejectedVotes, validVotes, usedBallotPapers))
		}

		if len(extracted.Parties) == 0 {
			addDispute(constants.DisputeCodeNoPartyScores, "No political party scores could be extracted from the result sheet")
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
			overVotes := votesCast - accreditedVoters
			addDispute(
				constants.DisputeCodeOverVoting,
				fmt.Sprintf(
					"Over-voting detected: total votes cast (%d = %d valid + %d rejected) > accredited voters (%d). Under INEC rules, rejected ballots still count as votes cast, so %d votes cast against %d accredited voters is genuinely %d vote(s) of over-voting on this sheet.",
					votesCast, validVotes, rejectedVotes, accreditedVoters, votesCast, accreditedVoters, overVotes,
				),
			)
		}

		if registeredVoters > 0 && accreditedVoters > registeredVoters {
			addDispute(constants.DisputeCodeAccreditedExceedsRegistered, fmt.Sprintf("Accredited voters(%d) > registered_voters(%d)", accreditedVoters, registeredVoters))
		}

		if confidenceScore < 0.6 {
			addDispute(constants.DisputeCodeLowConfidence, fmt.Sprintf("Low OCR confidence score (%.2f)", confidenceScore))
		}
	}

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

// NeedsFallbackEscalation returns true when low-thinking Flash hit borderline confidence or an EC8A arithmetic mismatch.
func NeedsFallbackEscalation(extracted *GeminiExtractedResult) bool {
	// 1. Low AI confidence: escalate if the model is less than 75% confident in its extraction
	if extracted.ConfidenceScore < 0.75 {
		return true
	}

	// 2. Votes cast reconciliation: valid votes + rejected votes must equal total votes cast
	validVotes := max(0, extracted.ValidVotes)
	rejectedVotes := max(0, extracted.RejectedVotes)
	votesCast := max(0, extracted.VotesCast)
	if validVotes+rejectedVotes != votesCast {
		return true
	}

	// 3. Ballot paper accounting: used ballots must account for spoiled, rejected, and valid votes
	spoiledBallots := max(0, extracted.SpoiledBallotPapers)
	usedBallots := max(0, extracted.UsedBallotPapers)
	if usedBallots > 0 && spoiledBallots+rejectedVotes+validVotes != usedBallots {
		return true
	}

	// 4. Candidate breakdown check: sum of individual party votes must match reported valid votes
	if len(extracted.Parties) > 0 {
		partySum := 0
		for _, party := range extracted.Parties {
			partySum += max(0, party.VoteCount)
		}

		if partySum != validVotes {
			return true
		}
	}

	// All arithmetic checks reconciled with high confidence; no escalation required
	return false
}

// ComputePartyScoreOutcomes returns each normalized party's polling unit outcome ("won", "tie", or "lost").
// Duplicate party entries keep the last non-empty row's vote count (matching upsert behavior); 0-vote sheets yield "lost".
func ComputePartyScoreOutcomes(parties []GeminiExtractedPartyScore) map[string]string {
	votesByParty := make(map[string]int, len(parties))

	// Deduplicate by normalized party acronym so any duplicate OCR rows resolve to the last entry, matching DB upserts.
	for _, p := range parties {
		shortName := strings.ToUpper(strings.TrimSpace(p.PartyShortName))
		if shortName == "" {
			continue
		}
		// Clamp negative counts to 0 so invalid OCR values don't skew the comparison.
		votesByParty[shortName] = max(0, p.VoteCount)
	}

	// Find the highest vote count and how many parties achieved it (ignoring 0-vote ties) to distinguish a win from a tie.
	maxVotes := 0
	topCount := 0
	for _, votes := range votesByParty {
		if votes > maxVotes {
			maxVotes = votes
			topCount = 1
		} else if votes == maxVotes && votes > 0 {
			topCount++
		}
	}

	// Assign each party its polling unit outcome based on whether it uniquely or jointly holds maxVotes (> 0).
	outcomes := make(map[string]string, len(votesByParty))
	for shortName, votes := range votesByParty {
		switch {
		case maxVotes > 0 && votes == maxVotes && topCount > 1:
			// Multiple parties tied for the highest non-zero vote count.
			outcomes[shortName] = "tie"
		case maxVotes > 0 && votes == maxVotes:
			// Sole party with the highest non-zero vote count.
			outcomes[shortName] = "won"
		default:
			// Trailing party or a 0-vote sheet where no party won.
			outcomes[shortName] = "lost"
		}
	}

	return outcomes
}
