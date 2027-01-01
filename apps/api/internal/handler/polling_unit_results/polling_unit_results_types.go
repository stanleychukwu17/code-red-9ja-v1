package polling_unit_results

import (
	"encoding/json"
	"time"
)

type PollingUnitFinalResultUploaderInfo struct {
	ID                  interface{} `json:"id"`
	ResultSheetImageUrl interface{} `json:"result_sheet_image_url"`
	ResultSheetVideoUrl interface{} `json:"result_sheet_video_url"`
	UploaderFirstName   interface{} `json:"uploader_first_name"`
	UploaderLastName    interface{} `json:"uploader_last_name"`
	UploaderAvatar      interface{} `json:"uploader_avatar"`
}

type PollingUnitFinalResultItemResponse struct {
	ID                    int64                              `json:"id"`
	ElectionID            int32                              `json:"election_id"`
	ElectionGroupID       int32                              `json:"election_group_id"`
	PollingUnitID         int32                              `json:"polling_unit_id"`
	PollingUnitName       string                             `json:"polling_unit_name"`
	StateID               interface{}                        `json:"state_id"`
	StateName             interface{}                        `json:"state_name"`
	LgaID                 interface{}                        `json:"lga_id"`
	LgaName               interface{}                        `json:"lga_name"`
	WardID                interface{}                        `json:"ward_id"`
	SenatorialDistrictID  interface{}                        `json:"senatorial_district_id"`
	FederalConstituencyID interface{}                        `json:"federal_constituency_id"`
	StateConstituencyID   interface{}                        `json:"state_constituency_id"`
	AccreditedVoters      int32                              `json:"accredited_voters"`
	VotesCast             int32                              `json:"votes_cast"`
	ValidVotes            int32                              `json:"valid_votes"`
	RejectedVotes         int32                              `json:"rejected_votes"`
	CandidateResults      json.RawMessage                    `json:"candidate_results"`
	CreatedAt             interface{}                        `json:"created_at"`
	FinalResult           PollingUnitFinalResultUploaderInfo `json:"finalResult"`
}

type PollingUnitFinalResultsListResponse struct {
	Results    []PollingUnitFinalResultItemResponse `json:"results"`
	NextCursor *int64                               `json:"next_cursor"`
}

type SubmitResultRequest struct {
	AssignmentID           *int64          `json:"assignment_id,omitempty"`
	ElectionID             int32           `json:"election_id" validate:"required,gt=0"`
	ElectionGroupID        int32           `json:"election_group_id" validate:"required,gt=0"`
	PollingUnitID          int32           `json:"polling_unit_id"`
	ResultSheetImageURL    string          `json:"result_sheet_image_url"`
	ResultSheetVideoURL    string          `json:"result_sheet_video_url"`
	ResultSheetImageFileID *int64          `json:"result_sheet_image_file_id,omitempty"`
	ResultSheetVideoFileID *int64          `json:"result_sheet_video_file_id,omitempty"`
	ImageMetadata          json.RawMessage `json:"image_metadata,omitempty"`
	VideoMetadata          json.RawMessage `json:"video_metadata,omitempty"`
	PUOutcome              string          `json:"pu_outcome,omitempty"`
	DisruptionCode         string          `json:"disruption_code,omitempty"`
	DisruptionReason       string          `json:"disruption_reason,omitempty"`
}

type AttachResultVideoRequest struct {
	FormType               string          `json:"form_type,omitempty"` // "EC8A" (default) or "EC8B"-"EC8D"
	ResultSheetVideoURL    string          `json:"result_sheet_video_url" validate:"required,url"`
	ResultSheetVideoFileID *int64          `json:"result_sheet_video_file_id,omitempty"`
	VideoMetadata          json.RawMessage `json:"video_metadata,omitempty"`
}

type resultFigurePartyItem struct {
	PartyShortName string  `json:"party_short_name"`
	VoteCount      int64   `json:"vote_count"`
	VoteShare      float64 `json:"vote_share"`
	HasSignature   bool    `json:"has_signature"`
}

type resultFigureDetail struct {
	ID                  int64                   `json:"id"`
	Status              string                  `json:"status"`
	RegisteredVoters    int64                   `json:"registered_voters"`
	AccreditedVoters    int64                   `json:"accredited_voters"`
	VotesCast           int64                   `json:"votes_cast"`
	ValidVotes          int64                   `json:"valid_votes"`
	RejectedVotes       int64                   `json:"rejected_votes"`
	SerialNumber        string                  `json:"serial_number"`
	SheetDate           string                  `json:"sheet_date"`
	OfficerName         string                  `json:"officer_name"`
	HasOfficerSignature bool                    `json:"has_officer_signature"`
	ResultSheetImageURL string                  `json:"result_sheet_image_url"`
	ResultSheetVideoURL string                  `json:"result_sheet_video_url"`
	AIConfidenceScore   *float64                `json:"ai_confidence_score"`
	MatchesAgent        *bool                   `json:"matches_agent"`
	MatchesINEC         *bool                   `json:"matches_inec"`
	DisputeCodes        []string                `json:"dispute_codes"`
	DisputedReason      string                  `json:"disputed_reason"`
	Parties             []resultFigurePartyItem `json:"parties"`
	CreatedAt           time.Time               `json:"created_at"`
}

type resultFiguresResponse struct {
	Tab           string              `json:"tab"`
	FormType      string              `json:"form_type"`
	IsRollup      bool                `json:"is_rollup"`
	ScopeType     string              `json:"scope_type,omitempty"`
	UploadedCount int32               `json:"uploaded_count,omitempty"`
	Found         bool                `json:"found"`
	Result        *resultFigureDetail `json:"result"`
}
