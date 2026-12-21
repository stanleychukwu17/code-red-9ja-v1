package polling_unit_results

import "encoding/json"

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
