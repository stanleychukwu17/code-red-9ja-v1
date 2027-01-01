package polling_unit_results

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	apimiddleware "free9ja/api/internal/middleware"
	collation_results "free9ja/api/internal/service/collation_results"
	pu_results "free9ja/api/internal/service/polling_unit_results"
	supervisorassignmentsservice "free9ja/api/internal/service/supervisor_assignments"
	"free9ja/api/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PollingUnitResultsService interface {
	HasSubmittedResult(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32, userID int64) (bool, error)
	SubmitResult(ctx context.Context, input pu_results.SubmitResultInput) (queries.PollingUnitResult, error)
	AttachResultVideo(ctx context.Context, input pu_results.AttachResultVideoInput) error
	ListResults(ctx context.Context, params queries.ListPollingUnitResultsParams) ([]queries.PollingUnitResult, error)
	ListPollingUnitFinalResults(ctx context.Context, params queries.ListPollingUnitFinalResultsParams) ([]queries.ListPollingUnitFinalResultsRow, error)
	GetLatestResultForFigures(ctx context.Context, electionID int32, partyID int16, pollingUnitID int32) (queries.PollingUnitResult, error)
	GetResultScoresByResultIDs(ctx context.Context, resultIDs []int64) ([]queries.PollingUnitResultScore, error)
	GetINECResultForFigures(ctx context.Context, electionID int32, pollingUnitID int32) (queries.InecPollingUnitResult, error)
	GetINECResultScoresByResultID(ctx context.Context, inecResultID int64) ([]queries.InecPollingUnitResultScore, error)
	GetResultRollupForFigures(ctx context.Context, electionID int32, source string, partyID int16, scopeType string, scopeID int32) (queries.ElectionResultRollup, error)
	ListPartyVoteRollupsForFigures(ctx context.Context, electionID int32, source string, partyID int16, scopeType string, scopeID int32) ([]queries.ElectionPartyVoteRollup, error)
}

type CollationResultsService interface {
	SubmitCollationResult(ctx context.Context, input collation_results.SubmitCollationResultInput) (queries.CollationResult, error)
	GetCollationResultByID(ctx context.Context, id int64) (queries.CollationResult, error)
	ListMyCollationResults(ctx context.Context, userID int64, electionGroupID int32) ([]queries.CollationResult, error)
	GetLatestCollationResultForFigures(ctx context.Context, params queries.GetLatestCollationResultForFiguresParams) (queries.CollationResult, error)
	AttachCollationResultVideo(ctx context.Context, input collation_results.AttachCollationResultVideoInput) error
}

type PollingUnitAssignmentsService interface {
	GetMyAssignment(ctx context.Context, userID int64, electionGroupID int32) (*queries.GetUserAssignmentRow, error)
}

type PollingUnitsService interface {
	GetPollingUnitByID(ctx context.Context, id int32) (queries.PollingUnit, error)
}

type SupervisorAssignmentsService interface {
	GetUserSupervisorAssignments(ctx context.Context, userID int64, electionGroupID int32) (*supervisorassignmentsservice.SupervisorAssignmentsResponse, error)
}

type ElectionsService interface {
	GetElectionsForWard(ctx context.Context, electionGroupID, wardID int32) ([]queries.GetElectionsForWardRow, error)
	GetElectionsForLGA(ctx context.Context, electionGroupID, lgaID int32) ([]queries.GetElectionsForLGARow, error)
	GetElectionsForState(ctx context.Context, electionGroupID int32, stateID int16) ([]queries.GetElectionsForStateRow, error)
}

type ElectionGroupsService interface {
	GetElectionGroupByID(ctx context.Context, id int32) (queries.ElectionGroup, error)
}

type BodiesService interface {
	GetLGAByID(ctx context.Context, id int32) (queries.Lga, error)
}

type WardsService interface {
	GetWardByID(ctx context.Context, id int32) (queries.Ward, error)
}

type Handler struct {
	service               PollingUnitResultsService
	collationService      CollationResultsService
	assignmentsService    PollingUnitAssignmentsService
	supervisorService     SupervisorAssignmentsService
	pollingUnitsService   PollingUnitsService
	electionsService      ElectionsService
	electionGroupsService ElectionGroupsService
	bodiesService         BodiesService
	wardsService          WardsService
	utils                 *utils.Utils
	validate              *validator.Validate
}

func NewHandler(s PollingUnitResultsService, cs CollationResultsService, u *utils.Utils, asgnSvc PollingUnitAssignmentsService, supSvc SupervisorAssignmentsService, puSvc PollingUnitsService, elecSvc ElectionsService, egSvc ElectionGroupsService, bodiesSvc BodiesService, wardsSvc WardsService) *Handler {
	return &Handler{
		service:               s,
		collationService:      cs,
		assignmentsService:    asgnSvc,
		supervisorService:     supSvc,
		pollingUnitsService:   puSvc,
		electionsService:      elecSvc,
		electionGroupsService: egSvc,
		bodiesService:         bodiesSvc,
		wardsService:          wardsSvc,
		utils:                 u,
		validate:              validator.New(),
	}
}

// ── Handlers ───────────────────────────────────────────────────────────────

// verifyAgentAssignment checks that the caller holds an active polling unit assignment for the
// given election group and polling unit. When expectedAssignmentID > 0, it also enforces an exact ID match.
func (h *Handler) verifyAgentAssignment(
	ctx context.Context,
	userID int64,
	electionGroupID int32,
	expectedAssignmentID int64,
	pollingUnitID int32,
) (*queries.GetUserAssignmentRow, int, string) {
	assignment, err := h.assignmentsService.GetMyAssignment(ctx, userID, electionGroupID)
	if err != nil {
		return nil, http.StatusInternalServerError, "Failed to verify assignment: " + err.Error()
	}
	if expectedAssignmentID > 0 {
		if status, errMsg := utils.ValidateAssignmentMatch(assignment, expectedAssignmentID, pollingUnitID); status != 0 {
			return nil, status, errMsg
		}
		return assignment, 0, ""
	}

	if assignment == nil || assignment.PollingUnitID != pollingUnitID {
		return nil, http.StatusForbidden, "You are not assigned to this polling unit for this election group"
	}

	return assignment, 0, ""
}

// SubmitResult godoc
// @Summary Submit Election Result
// @Description Submit official election results. Assigned polling agents upload EC8A; supervisors upload collation sheets (EC8B, EC8C, EC8D).
// @Tags Results
// @Accept json
// @Produce json
// @Param request body SubmitResultRequest true "Result Details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-results [post]
// @Security BearerAuth
func (h *Handler) SubmitResult(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req SubmitResultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate required fields
	if err := h.validate.Struct(req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Verify election group exists and current time is within the election reporting window
	eg, err := h.electionGroupsService.GetElectionGroupByID(r.Context(), req.ElectionGroupID)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid election_group_id")
		return
	}
	if config.Load().Env == "production" {
		if err := utils.ValidateElectionReportingWindow(eg.ElectionDate.Time, time.Now(), utils.PostElectionCollationGraceDays); err != nil {
			h.utils.RespondError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	// =========================================================================
	// 1. Polling Unit Agent Flow -> polling_unit_results (Form EC8A)
	// =========================================================================
	if req.AssignmentID != nil && *req.AssignmentID > 0 {
		if req.PollingUnitID <= 0 {
			h.utils.RespondError(w, http.StatusBadRequest, "polling_unit_id is required for polling unit agent results")
			return
		}

		assignment, status, errMsg := h.verifyAgentAssignment(r.Context(), claims.UserID, req.ElectionGroupID, *req.AssignmentID, req.PollingUnitID)
		if status != 0 {
			h.utils.RespondError(w, status, errMsg)
			return
		}

		// get the polling unit details
		pu, err := h.pollingUnitsService.GetPollingUnitByID(r.Context(), req.PollingUnitID)
		if err != nil {
			h.utils.RespondError(w, http.StatusBadRequest, "Invalid polling unit id: "+err.Error())
			return
		}

		// Verify the requested election applies to this polling unit's ward
		wardElections, err := h.electionsService.GetElectionsForWard(r.Context(), req.ElectionGroupID, pu.WardID)
		if err != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify eligible elections: "+err.Error())
			return
		}

		// Ensure the requested election is actually contested in this PU's ward (blocks cross-ward/constituency submissions)
		electionAllowed := false
		for _, e := range wardElections {
			if e.ID == req.ElectionID {
				electionAllowed = true
				break
			}
		}

		// Reject if the election ID is not part of the PU's eligible ward ballot
		if !electionAllowed {
			h.utils.RespondError(w, http.StatusForbidden, "This election does not apply to your assigned polling unit")
			return
		}

		// Fast-path duplicate check (Redis-cached) before opening a DB transaction
		alreadySubmitted, err := h.service.HasSubmittedResult(r.Context(), req.ElectionID, assignment.PartyID, req.PollingUnitID, claims.UserID)
		if err != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify existing result: "+err.Error())
			return
		}
		if alreadySubmitted {
			h.utils.RespondError(w, http.StatusConflict, "you have already submitted results for this election at your polling unit")
			return
		}

		result, err := h.service.SubmitResult(r.Context(), pu_results.SubmitResultInput{
			UserID:                 claims.UserID,
			AssignmentID:           *req.AssignmentID,
			PartyID:                assignment.PartyID,
			ElectionID:             req.ElectionID,
			ElectionGroupID:        req.ElectionGroupID,
			PollingUnitID:          req.PollingUnitID,
			StateID:                pu.StateID,
			LgaID:                  pu.LgaID,
			WardID:                 pu.WardID,
			SenatorialDistrictID:   pu.SenatorialDistrictID,
			FederalConstituencyID:  pu.FederalConstituencyID,
			StateConstituencyID:    pu.StateConstituencyID,
			ResultSheetImageURL:    req.ResultSheetImageURL,
			ResultSheetVideoURL:    req.ResultSheetVideoURL,
			ResultSheetImageFileID: req.ResultSheetImageFileID,
			ResultSheetVideoFileID: req.ResultSheetVideoFileID,
			ImageMetadata:          req.ImageMetadata,
			VideoMetadata:          req.VideoMetadata,
			PUOutcome:              req.PUOutcome,
			DisruptionCode:         req.DisruptionCode,
			DisruptionReason:       req.DisruptionReason,
		})
		if err != nil {
			h.utils.RespondError(w, http.StatusBadRequest, err.Error())
			return
		}

		h.utils.RespondSuccess(w, http.StatusCreated, "Result submitted successfully", map[string]interface{}{
			"result": result,
		})

		return
	}

	// =========================================================================
	// 2. Supervisor Flow -> collation_results (Form EC8B / EC8C / EC8D)
	// =========================================================================
	if req.ResultSheetImageURL == "" {
		h.utils.RespondError(w, http.StatusBadRequest, "result_sheet_image_url is required")
		return
	}
	supRes, err := h.supervisorService.GetUserSupervisorAssignments(r.Context(), claims.UserID, req.ElectionGroupID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify supervisor assignment: "+err.Error())
		return
	}

	var roleType string
	var stateID int16
	var lgaID *int32
	var wardID *int32
	var partyID int16

	// Pick the user's supervisor role and area
	if supRes != nil {
		if supRes.WardSupervisor != nil && supRes.WardSupervisor.ID > 0 {
			roleType = constants.RoleWardElectionSupervisor
			partyID = supRes.WardSupervisor.PartyID
			stateID = supRes.WardSupervisor.StateID
			l := supRes.WardSupervisor.LgaID
			lgaID = &l
			w := supRes.WardSupervisor.WardID
			wardID = &w
		} else if supRes.LgaSupervisor != nil && supRes.LgaSupervisor.ID > 0 {
			roleType = constants.RoleLgaElectionSupervisor
			partyID = supRes.LgaSupervisor.PartyID
			stateID = supRes.LgaSupervisor.StateID
			l := supRes.LgaSupervisor.LgaID
			lgaID = &l
		} else if supRes.StateSupervisor != nil && supRes.StateSupervisor.ID > 0 {
			roleType = constants.RoleStateElectionSupervisor
			partyID = supRes.StateSupervisor.PartyID
			stateID = supRes.StateSupervisor.StateID
		}
	}

	// Stop if the user has no supervisor job
	if roleType == "" {
		h.utils.RespondError(w, http.StatusForbidden, "You do not have an active assignment for this election")
		return
	}

	// Verify the requested election applies to the supervisor's assigned ward, LGA, or state
	var electionAllowed bool
	switch roleType {
	case constants.RoleWardElectionSupervisor:
		// Get elections for this ward
		wardElections, wErr := h.electionsService.GetElectionsForWard(r.Context(), req.ElectionGroupID, *wardID)
		if wErr != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify eligible elections: "+wErr.Error())
			return
		}

		// Check if this election is in the ward
		for _, e := range wardElections {
			if e.ID == req.ElectionID {
				electionAllowed = true
				break
			}
		}
	case constants.RoleLgaElectionSupervisor:
		// Get elections for this LGA
		lgaElections, lErr := h.electionsService.GetElectionsForLGA(r.Context(), req.ElectionGroupID, *lgaID)
		if lErr != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify eligible elections: "+lErr.Error())
			return
		}

		// Check if this election is in the LGA
		for _, e := range lgaElections {
			if e.ID == req.ElectionID {
				electionAllowed = true
				break
			}
		}
	case constants.RoleStateElectionSupervisor:
		// Get elections for this state
		stateElections, sErr := h.electionsService.GetElectionsForState(r.Context(), req.ElectionGroupID, stateID)
		if sErr != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify eligible elections: "+sErr.Error())
			return
		}

		// Check if this election is in the state
		for _, e := range stateElections {
			if e.ID == req.ElectionID {
				electionAllowed = true
				break
			}
		}
	}

	// Block if the election is not in their area
	if !electionAllowed {
		h.utils.RespondError(w, http.StatusForbidden, "This election does not apply to your assigned collation scope")
		return
	}

	// Resolve constituency IDs from the supervisor's assigned ward (EC8B) or LGA (EC8C)
	var senatorialDistrictID, federalConstituencyID, stateConstituencyID pgtype.Int4
	if wardID != nil {
		if ward, wErr := h.wardsService.GetWardByID(r.Context(), *wardID); wErr == nil {
			senatorialDistrictID = ward.SenatorialDistrictID
			federalConstituencyID = ward.FederalConstituencyID
			stateConstituencyID = ward.StateConstituencyID
		}
	} else if lgaID != nil {
		if lga, lErr := h.bodiesService.GetLGAByID(r.Context(), *lgaID); lErr == nil {
			senatorialDistrictID = lga.SenatorialDistrictID
			federalConstituencyID = lga.FederalConstituencyID
		}
	}

	// Save the supervisor's result
	collationResult, err := h.collationService.SubmitCollationResult(r.Context(), collation_results.SubmitCollationResultInput{
		UserID:                 claims.UserID,
		ElectionID:             req.ElectionID,
		ElectionGroupID:        req.ElectionGroupID,
		RoleType:               roleType,
		PartyID:                partyID,
		StateID:                stateID,
		SenatorialDistrictID:   senatorialDistrictID,
		FederalConstituencyID:  federalConstituencyID,
		StateConstituencyID:    stateConstituencyID,
		LgaID:                  lgaID,
		WardID:                 wardID,
		ResultSheetImageURL:    req.ResultSheetImageURL,
		ResultSheetVideoURL:    req.ResultSheetVideoURL,
		ResultSheetImageFileID: req.ResultSheetImageFileID,
		ResultSheetVideoFileID: req.ResultSheetVideoFileID,
		ImageMetadata:          req.ImageMetadata,
		VideoMetadata:          req.VideoMetadata,
	})
	if err != nil {
		if errors.Is(err, collation_results.ErrDuplicateCollationResult) {
			h.utils.RespondError(w, http.StatusConflict, err.Error())
			return
		}
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusCreated, "Collation result submitted successfully", map[string]interface{}{
		"result": collationResult,
	})
}

// AttachResultVideo attaches a verification video to an existing EC8A or collation result owned by the caller.
func (h *Handler) AttachResultVideo(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Read and check the result ID from the link
	resultID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || resultID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid result id")
		return
	}

	// Read the request body JSON
	var req AttachResultVideoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Make sure the video link is valid
	if err := h.validate.Struct(req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "result_sheet_video_url must be a valid URL")
		return
	}

	// Pick which table to update based on the form type
	formType := strings.ToUpper(strings.TrimSpace(req.FormType))
	switch formType {
	case "", "EC8A":
		// Attach video to a polling unit (EC8A) result
		err = h.service.AttachResultVideo(r.Context(), pu_results.AttachResultVideoInput{
			ResultID:               resultID,
			UserID:                 claims.UserID,
			ResultSheetVideoURL:    req.ResultSheetVideoURL,
			ResultSheetVideoFileID: req.ResultSheetVideoFileID,
			VideoMetadata:          req.VideoMetadata,
		})
	case "EC8B", "EC8C", "EC8D":
		err = h.collationService.AttachCollationResultVideo(r.Context(), collation_results.AttachCollationResultVideoInput{
			ResultID:               resultID,
			UserID:                 claims.UserID,
			ResultSheetVideoURL:    req.ResultSheetVideoURL,
			ResultSheetVideoFileID: req.ResultSheetVideoFileID,
			VideoMetadata:          req.VideoMetadata,
		})
	default:
		h.utils.RespondError(w, http.StatusBadRequest, "form_type must be one of EC8A, EC8B, EC8C, EC8D")
		return
	}

	// Send 404 if not found or not owned by this user, otherwise 500
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.utils.RespondError(w, http.StatusNotFound, "Result not found or not owned by user")
			return
		}
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to attach video: "+err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Video attached successfully", map[string]interface{}{
		"result_id": resultID,
	})
}

// ListMyCollationResults returns the logged-in supervisor's submitted collation results (EC8B/EC8C/EC8D) for an election group.
func (h *Handler) ListMyCollationResults(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	egID := utils.ParsePositiveQueryIntPtr[int32](r.URL.Query(), "election_group_id")
	if egID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	results, err := h.collationService.ListMyCollationResults(r.Context(), claims.UserID, *egID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation results: "+err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Collation results fetched successfully", map[string]interface{}{
		"results": results,
	})
}

// ListResults godoc
// @Summary List Polling Unit Results
// @Description Fetches a cursor-paginated list of polling unit results with filters
// @Tags Results
// @Produce json
// @Param election_id query int false "Filter by Election ID"
// @Param election_group_id query int false "Filter by Election Group ID"
// @Param party_id query int false "Filter by Party ID"
// @Param polling_unit_id query int false "Filter by Polling Unit ID"
// @Param submitted_by query int false "Filter by Submitter User ID"
// @Param state_id query int false "Filter by State ID"
// @Param lga_id query int false "Filter by LGA ID"
// @Param ward_id query int false "Filter by Ward ID"
// @Param status query string false "Filter by status (submitted|ai_verified|confirmed|disputed|nullified)"
// @Param cursor query int false "Cursor (ID to paginate from)"
// @Param limit query int false "Limit (default 20, max 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-results [get]
// @Security BearerAuth
func (h *Handler) ListResults(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	q := r.URL.Query()
	var params queries.ListPollingUnitResultsParams

	// Fail fast: require an active polling unit assignment for the requested election group and PU
	egID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	puID := utils.ParsePositiveQueryIntPtr[int32](q, "polling_unit_id")
	if egID == nil || puID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id and polling_unit_id are required")
		return
	}
	assignment, status, errMsg := h.verifyAgentAssignment(r.Context(), claims.UserID, *egID, 0, *puID)
	if status != 0 {
		h.utils.RespondError(w, status, errMsg)
		return
	}

	// Lock strictly to the agent's assigned party, election group, and polling unit
	params.ElectionGroupID = *egID
	params.PollingUnitID = *puID
	params.PartyID = assignment.PartyID
	params.ElectionID = utils.PgInt4FromPtr(utils.ParsePositiveQueryIntPtr[int32](q, "election_id"))
	params.Status = utils.PgTextFromString(q.Get("status"))

	// Cursor pagination
	params.Cursor = math.MaxInt64
	if c := utils.ParsePositiveQueryIntPtr[int64](q, "cursor"); c != nil {
		params.Cursor = *c
	}

	// limit of what to fetch
	params.Limit = 20
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		params.Limit = min(*l, 100)
	}

	// fetch the results
	results, err := h.service.ListResults(r.Context(), params)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch results: "+err.Error())
		return
	}

	var nextCursor *int64
	if len(results) == int(params.Limit) {
		lastID := results[len(results)-1].ID
		nextCursor = &lastID
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Results fetched successfully", map[string]interface{}{
		"results":     results,
		"next_cursor": nextCursor,
	})
}

// ListFinalResults godoc
// @Summary List Polling Unit Final Results
// @Description Fetches a cursor-paginated list of final polling unit results with details
// @Tags Results
// @Produce json
// @Param election_group_id query int false "Filter by Election Group ID"
// @Param state_id query int false "Filter by State ID"
// @Param senatorial_district_id query int false "Filter by Senatorial District ID"
// @Param federal_constituency_id query int false "Filter by Federal Constituency ID"
// @Param state_constituency_id query int false "Filter by State Constituency ID"
// @Param lga_id query int false "Filter by LGA ID"
// @Param ward_id query int false "Filter by Ward ID"
// @Param has_media query bool false "Filter by presence of media"
// @Param cursor query int false "Cursor (ID to paginate from)"
// @Param limit query int false "Limit (default 20, max 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-final-results [get]
// @Security BearerAuth
func (h *Handler) ListFinalResults(w http.ResponseWriter, r *http.Request) {
	_, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var params queries.ListPollingUnitFinalResultsParams

	if val := r.URL.Query().Get("election_group_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.ElectionGroupID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("state_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 16); err == nil {
			params.StateID = pgtype.Int2{Int16: int16(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("senatorial_district_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.SenatorialDistrictID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("federal_constituency_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.FederalConstituencyID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("state_constituency_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.StateConstituencyID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("lga_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.LgaID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("ward_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.WardID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("has_media"); val != "" {
		if v, err := strconv.ParseBool(val); err == nil {
			params.HasMedia = pgtype.Bool{Bool: v, Valid: true}
		}
	}

	// Cursor pagination
	params.Cursor = math.MaxInt64
	if val := r.URL.Query().Get("cursor"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil && v > 0 {
			params.Cursor = v
		}
	}
	params.Limit = 20
	if val := r.URL.Query().Get("limit"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil && v > 0 {
			if v > 100 {
				v = 100
			}
			params.Limit = int32(v)
		}
	}

	results, err := h.service.ListPollingUnitFinalResults(r.Context(), params)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch final results: "+err.Error())
		return
	}

	var nextCursor *int64
	if len(results) == int(params.Limit) {
		lastID := results[len(results)-1].ID
		nextCursor = &lastID
	}

	mappedResults := make([]PollingUnitFinalResultItemResponse, 0, len(results))
	for _, res := range results {
		mappedResults = append(mappedResults, PollingUnitFinalResultItemResponse{
			ID:                    res.ID,
			ElectionID:            res.ElectionID,
			ElectionGroupID:       res.ElectionGroupID,
			PollingUnitID:         res.PollingUnitID,
			PollingUnitName:       res.PollingUnitName,
			StateID:               res.StateID,
			StateName:             res.StateName,
			LgaID:                 res.LgaID,
			LgaName:               res.LgaName,
			WardID:                res.WardID,
			SenatorialDistrictID:  res.SenatorialDistrictID,
			FederalConstituencyID: res.FederalConstituencyID,
			StateConstituencyID:   res.StateConstituencyID,
			AccreditedVoters:      res.AccreditedVoters,
			VotesCast:             res.VotesCast,
			ValidVotes:            res.ValidVotes,
			RejectedVotes:         res.RejectedVotes,
			CandidateResults:      json.RawMessage(res.CandidateResults),
			CreatedAt:             res.CreatedAt,
			FinalResult: PollingUnitFinalResultUploaderInfo{
				ID:                  res.PollingUnitResultID,
				ResultSheetImageUrl: res.ResultSheetImageUrl,
				ResultSheetVideoUrl: res.ResultSheetVideoUrl,
				UploaderFirstName:   res.UploaderFirstName,
				UploaderLastName:    res.UploaderLastName,
				UploaderAvatar:      res.UploaderAvatar,
			},
		})
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Final results fetched successfully", PollingUnitFinalResultsListResponse{
		Results:    mappedResults,
		NextCursor: nextCursor,
	})
}

type callerResultScope struct {
	roleType string
	partyID  int16
	stateID  int16
	lgaID    int32
	wardID   int32
	puID     int32
}

// resolveCallerResultScope resolves the caller's highest active role for an election group
// (supervisor takes precedence over polling_agent) and verifies access to the requested result tab.
// Returns (scope, 0, "") on success, or (nil, httpStatus, message) on failure.
func (h *Handler) resolveCallerResultScope(ctx context.Context, userID int64, electionGroupID int32, tab string) (*callerResultScope, int, string) {
	var scope callerResultScope

	// Check if the user is a supervisor (state, LGA, or ward).
	if supRes, err := h.supervisorService.GetUserSupervisorAssignments(ctx, userID, electionGroupID); err != nil {
		return nil, http.StatusInternalServerError, "Failed to verify assignment: " + err.Error()
	} else if supRes != nil {
		switch {
		case supRes.StateSupervisor != nil && supRes.StateSupervisor.ID > 0:
			scope = callerResultScope{
				roleType: constants.RoleStateElectionSupervisor,
				partyID:  supRes.StateSupervisor.PartyID,
				stateID:  supRes.StateSupervisor.StateID,
			}
		case supRes.LgaSupervisor != nil && supRes.LgaSupervisor.ID > 0:
			scope = callerResultScope{
				roleType: constants.RoleLgaElectionSupervisor,
				partyID:  supRes.LgaSupervisor.PartyID,
				stateID:  supRes.LgaSupervisor.StateID,
				lgaID:    supRes.LgaSupervisor.LgaID,
			}
		case supRes.WardSupervisor != nil && supRes.WardSupervisor.ID > 0:
			scope = callerResultScope{
				roleType: constants.RoleWardElectionSupervisor,
				partyID:  supRes.WardSupervisor.PartyID,
				stateID:  supRes.WardSupervisor.StateID,
				lgaID:    supRes.WardSupervisor.LgaID,
				wardID:   supRes.WardSupervisor.WardID,
			}
		}
	}

	// If not a supervisor, check if the user is a polling agent.
	if scope.roleType == "" {
		asgn, err := h.assignmentsService.GetMyAssignment(ctx, userID, electionGroupID)
		if err != nil {
			return nil, http.StatusInternalServerError, "Failed to verify assignment: " + err.Error()
		}
		if asgn == nil || asgn.ID == 0 {
			return nil, http.StatusForbidden, "You do not have an active assignment for this election"
		}

		scope = callerResultScope{
			roleType: constants.RolePollingAgent,
			partyID:  asgn.PartyID,
			stateID:  int16(asgn.StateID),
			lgaID:    asgn.LgaID,
			wardID:   asgn.WardID,
			puID:     asgn.PollingUnitID,
		}
	}

	// Enforce tab access per role
	switch scope.roleType {
	case constants.RolePollingAgent:
		if tab != "pu" {
			return nil, http.StatusForbidden, "Polling agents can only view PU results"
		}
	case constants.RoleWardElectionSupervisor:
		if tab != "pu" && tab != "ward" {
			return nil, http.StatusForbidden, "Ward supervisors can only view PU and ward results"
		}
	case constants.RoleLgaElectionSupervisor:
		if tab == "state" {
			return nil, http.StatusForbidden, "LGA supervisors cannot view state results"
		}
	}

	return &scope, 0, ""
}

// resolveScopedWard loads a ward (Redis-cached) and verifies it falls inside the supervisor's territory.
func (h *Handler) resolveScopedWard(ctx context.Context, scope *callerResultScope, wardID int32) (queries.Ward, int, string) {
	ward, err := h.wardsService.GetWardByID(ctx, wardID)
	if err != nil {
		return queries.Ward{}, http.StatusBadRequest, "Invalid ward_id"
	}

	if (scope.roleType == constants.RoleLgaElectionSupervisor && ward.LgaID != scope.lgaID) ||
		(scope.roleType == constants.RoleStateElectionSupervisor && int16(ward.StateID) != scope.stateID) {
		return queries.Ward{}, http.StatusForbidden, "Ward is outside your assigned territory"
	}

	return ward, 0, ""
}

// resolveScopedLGA loads an LGA (Redis-cached) and verifies it belongs to the supervisor's state.
func (h *Handler) resolveScopedLGA(ctx context.Context, scope *callerResultScope, lgaID int32) (queries.Lga, int, string) {
	lga, err := h.bodiesService.GetLGAByID(ctx, lgaID)
	if err != nil {
		return queries.Lga{}, http.StatusBadRequest, "Invalid lga_id"
	}

	if int16(lga.StateID) != scope.stateID {
		return queries.Lga{}, http.StatusForbidden, "LGA is outside your assigned territory"
	}

	return lga, 0, ""
}

// GetResultFigures returns extracted sheet totals for the selected tab (pu/ward/lga/state) and election,
// strictly scoped to the logged-in agent or supervisor's active assignment and party.
func (h *Handler) GetResultFigures(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	q := r.URL.Query()

	// Check which tab the user wants
	tab := strings.ToLower(strings.TrimSpace(q.Get("tab")))
	if tab != "pu" && tab != "ward" && tab != "lga" && tab != "state" {
		h.utils.RespondError(w, http.StatusBadRequest, "tab must be one of: pu, ward, lga, state")
		return
	}

	// Read optional result source ("agent" or "inec"); defaults to "agent"
	source := strings.ToLower(strings.TrimSpace(q.Get("source")))
	if source == "" {
		source = "agent"
	}
	if source != "agent" && source != "inec" {
		h.utils.RespondError(w, http.StatusBadRequest, "source must be one of: agent, inec")
		return
	}

	// Read the election group and election IDs
	egID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if egID == nil || electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id and election_id are required")
		return
	}

	// Check what area this user can view
	scope, status, errMsg := h.resolveCallerResultScope(r.Context(), claims.UserID, *egID, tab)
	if status != 0 {
		h.utils.RespondError(w, status, errMsg)
		return
	}

	// Tab "pu" -> single EC8A sheet when polling_unit_id is given;
	// for supervisors with no polling_unit_id, return the pre-aggregated PU rollup at the deepest selected scope
	if tab == "pu" {
		reqPU := utils.ParsePositiveQueryIntPtr[int32](q, "polling_unit_id")
		var targetPU int32

		if scope.roleType == constants.RolePollingAgent {
			if reqPU != nil && *reqPU != scope.puID {
				h.utils.RespondError(w, http.StatusForbidden, "You can only view results for your assigned polling unit")
				return
			}

			targetPU = scope.puID
		} else if reqPU == nil {
			// if reqPu is nil, the supervisor might be trying to see the total result from all PU in they area

			// Determine deepest authorized rollup scope (ward -> lga -> state)
			var (
				rollupScopeType string
				rollupScopeID   int32
			)

			// Pick the most specific rollup scope allowed for this supervisor's role (ward, LGA, or state)
			switch scope.roleType {
			case constants.RoleWardElectionSupervisor:
				rollupScopeType = "ward"
				rollupScopeID = scope.wardID
			case constants.RoleLgaElectionSupervisor:
				// If a specific ward is requested, use that ward's rollup after checking it belongs to this LGA
				if reqWard := utils.ParsePositiveQueryIntPtr[int32](q, "ward_id"); reqWard != nil {
					// Verify the requested ward exists and belongs to this supervisor's LGA or state
					ward, status, errMsg := h.resolveScopedWard(r.Context(), scope, *reqWard)
					if status != 0 {
						h.utils.RespondError(w, status, errMsg)
						return
					}

					// Scope the rollup read to the selected ward
					rollupScopeType = "ward"
					rollupScopeID = ward.ID
				} else {
					// Default to the supervisor's whole LGA when no ward is selected
					rollupScopeType = "lga"
					rollupScopeID = scope.lgaID
				}

			case constants.RoleStateElectionSupervisor:
				if reqWard := utils.ParsePositiveQueryIntPtr[int32](q, "ward_id"); reqWard != nil {
					// Verify the requested ward exists and belongs to this supervisor's LGA or state
					ward, status, errMsg := h.resolveScopedWard(r.Context(), scope, *reqWard)
					if status != 0 {
						h.utils.RespondError(w, status, errMsg)
						return
					}

					rollupScopeType = "ward"
					rollupScopeID = ward.ID
				} else if reqLga := utils.ParsePositiveQueryIntPtr[int32](q, "lga_id"); reqLga != nil {
					lga, status, errMsg := h.resolveScopedLGA(r.Context(), scope, *reqLga)
					if status != 0 {
						h.utils.RespondError(w, status, errMsg)
						return
					}

					rollupScopeType = "lga"
					rollupScopeID = lga.ID
				} else {
					rollupScopeType = "state"
					rollupScopeID = int32(scope.stateID)
				}
			}

			// Get the combined totals for this area (ward, LGA, or state).
			rollup, err := h.service.GetResultRollupForFigures(r.Context(), *electionID, source, scope.partyID, rollupScopeType, rollupScopeID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					h.utils.RespondSuccessData(w, http.StatusOK, "No results uploaded yet", resultFiguresResponse{
						Tab:       tab,
						FormType:  "EC8A",
						IsRollup:  true,
						ScopeType: rollupScopeType,
						Found:     false,
					})
					return
				}

				h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch result rollup: "+err.Error())
				return
			}

			// Load ranked per-party vote totals for this scope from election_party_vote_rollups
			voteRows, err := h.service.ListPartyVoteRollupsForFigures(r.Context(), *electionID, source, scope.partyID, rollupScopeType, rollupScopeID)
			if err != nil {
				h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch party vote rollups: "+err.Error())
				return
			}

			// Sum all party votes first so each party's vote_share percentage is exact
			var totalVotes int64
			for _, vr := range voteRows {
				totalVotes += vr.VoteCount
			}

			// Calculate each party's percentage of total votes (rounded to 2 decimal places, e.g. 42.35%)
			parties := make([]resultFigurePartyItem, 0, len(voteRows))
			for _, vr := range voteRows {
				// Leave vote_share at 0 when totalVotes is 0 to avoid divide-by-zero
				var share float64
				if totalVotes > 0 {
					share = math.Round((float64(vr.VoteCount)/float64(totalVotes))*10000) / 100
				}

				parties = append(parties, resultFigurePartyItem{
					PartyShortName: vr.PartyShortName,
					VoteCount:      vr.VoteCount,
					VoteShare:      share,
				})
			}

			h.utils.RespondSuccessData(w, http.StatusOK, "Result rollup fetched", resultFiguresResponse{
				Tab:           tab,
				FormType:      "EC8A",
				IsRollup:      true,
				ScopeType:     rollupScopeType,
				UploadedCount: rollup.UploadedCount,
				Found:         true,
				Result: &resultFigureDetail{
					RegisteredVoters: rollup.RegisteredVoters,
					AccreditedVoters: rollup.AccreditedVoters,
					VotesCast:        rollup.VotesCast,
					ValidVotes:       rollup.ValidVotes,
					RejectedVotes:    rollup.RejectedVotes,
					DisputeCodes:     []string{},
					Parties:          parties,
					CreatedAt:        rollup.UpdatedAt.Time,
				},
			})
			return
		} else {
			// Load the requested polling unit (Redis-cached) so we can verify it belongs to this supervisor's territory
			pu, err := h.pollingUnitsService.GetPollingUnitByID(r.Context(), *reqPU)
			if err != nil {
				h.utils.RespondError(w, http.StatusBadRequest, "Invalid polling_unit_id")
				return
			}

			// Block supervisors from viewing polling units outside their assigned ward, LGA, or state
			if (scope.roleType == constants.RoleWardElectionSupervisor && pu.WardID != scope.wardID) ||
				(scope.roleType == constants.RoleLgaElectionSupervisor && pu.LgaID != scope.lgaID) ||
				(scope.roleType == constants.RoleStateElectionSupervisor && int16(pu.StateID) != scope.stateID) {
				h.utils.RespondError(w, http.StatusForbidden, "Polling unit is outside your assigned territory")
				return
			}

			targetPU = *reqPU
		}

		// When source=inec, read the INEC IReV EC8A sheet and scores for this polling unit
		if source == "inec" {
			// Get the INEC result for this polling unit.
			inecRes, err := h.service.GetINECResultForFigures(r.Context(), *electionID, targetPU)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					h.utils.RespondSuccessData(w, http.StatusOK, "No INEC result uploaded yet", resultFiguresResponse{
						Tab:      tab,
						FormType: "EC8A",
						Found:    false,
					})
					return
				}

				h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch INEC result figures: "+err.Error())
				return
			}

			// Get each party's votes from the INEC result.
			scoreRows, err := h.service.GetINECResultScoresByResultID(r.Context(), inecRes.ID)
			if err != nil {
				h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch INEC party scores: "+err.Error())
				return
			}

			// Work out each party's vote percentage.
			parties := make([]resultFigurePartyItem, 0, len(scoreRows))
			for _, s := range scoreRows {
				var share float64
				if inecRes.ValidVotes > 0 {
					share = math.Round((float64(s.VoteCount)/float64(inecRes.ValidVotes))*10000) / 100
				}

				parties = append(parties, resultFigurePartyItem{
					PartyShortName: s.PartyShortName,
					VoteCount:      int64(s.VoteCount),
					VoteShare:      share,
				})
			}
			// Put the party with the most votes first.
			sort.Slice(parties, func(i, j int) bool { return parties[i].VoteCount > parties[j].VoteCount })

			// Make sure dispute codes is a list, not null.
			disputeCodes := inecRes.DisputeCodes
			if disputeCodes == nil {
				disputeCodes = []string{}
			}

			// Send the INEC result back to the app.
			h.utils.RespondSuccessData(w, http.StatusOK, "INEC result figures fetched", resultFiguresResponse{
				Tab:      tab,
				FormType: "EC8A",
				Found:    true,
				Result: &resultFigureDetail{
					ID:                  inecRes.ID,
					Status:              inecRes.Status,
					RegisteredVoters:    int64(inecRes.RegisteredVoters),
					AccreditedVoters:    int64(inecRes.AccreditedVoters),
					VotesCast:           int64(inecRes.VotesCast),
					ValidVotes:          int64(inecRes.ValidVotes),
					RejectedVotes:       int64(inecRes.RejectedVotes),
					SerialNumber:        inecRes.SerialNumber.String,
					SheetDate:           utils.PgDateToString(inecRes.SheetDate),
					OfficerName:         inecRes.PresidingOfficerName.String,
					HasOfficerSignature: inecRes.HasPresidingOfficerSignature,
					ResultSheetImageURL: inecRes.ResultSheetImageUrl.String,
					AIConfidenceScore:   utils.PtrFromPgNumeric(inecRes.AiConfidenceScore),
					DisputeCodes:        disputeCodes,
					DisputedReason:      inecRes.DisputedReason.String,
					Parties:             parties,
					CreatedAt:           inecRes.CreatedAt.Time,
				},
			})
			return
		}

		// Load the latest uploaded EC8A sheet for this election, party, and polling unit
		res, err := h.service.GetLatestResultForFigures(r.Context(), *electionID, scope.partyID, targetPU)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				h.utils.RespondSuccessData(w, http.StatusOK, "No result uploaded yet", resultFiguresResponse{
					Tab:      tab,
					FormType: "EC8A",
					Found:    false,
				})
				return
			}

			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch result figures: "+err.Error())
			return
		}

		// Load each party's extracted vote count and agent signature for this EC8A sheet
		scoreRows, err := h.service.GetResultScoresByResultIDs(r.Context(), []int64{res.ID})
		if err != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch party scores: "+err.Error())
			return
		}

		// Calculate each party's percentage of valid votes (rounded to 2 decimal places, e.g. 42.35%)
		parties := make([]resultFigurePartyItem, 0, len(scoreRows))
		for _, s := range scoreRows {
			// Leave vote_share at 0 when valid_votes is 0 to avoid divide-by-zero
			var share float64
			if res.ValidVotes > 0 {
				share = math.Round((float64(s.VoteCount)/float64(res.ValidVotes))*10000) / 100
			}

			parties = append(parties, resultFigurePartyItem{
				PartyShortName: s.PartyShortName,
				VoteCount:      int64(s.VoteCount),
				VoteShare:      share,
				HasSignature:   s.HasSignature,
			})
		}

		// Sort parties from highest to lowest vote count
		sort.Slice(parties, func(i, j int) bool { return parties[i].VoteCount > parties[j].VoteCount })

		// Return [] instead of null in JSON when there are no dispute codes
		disputeCodes := res.DisputeCodes
		if disputeCodes == nil {
			disputeCodes = []string{}
		}

		// Send the extracted EC8A sheet totals and ranked party breakdown
		h.utils.RespondSuccessData(w, http.StatusOK, "Result figures fetched", resultFiguresResponse{
			Tab:      tab,
			FormType: "EC8A",
			Found:    true,
			Result: &resultFigureDetail{
				ID:                  res.ID,
				Status:              res.Status,
				RegisteredVoters:    int64(res.RegisteredVoters),
				AccreditedVoters:    int64(res.AccreditedVoters),
				VotesCast:           int64(res.VotesCast),
				ValidVotes:          int64(res.ValidVotes),
				RejectedVotes:       int64(res.RejectedVotes),
				SerialNumber:        res.SerialNumber.String,
				SheetDate:           utils.PgDateToString(res.SheetDate),
				OfficerName:         res.PresidingOfficerName.String,
				HasOfficerSignature: res.HasPresidingOfficerSignature,
				ResultSheetImageURL: res.ResultSheetImageUrl.String,
				ResultSheetVideoURL: res.ResultSheetVideoUrl.String,
				AIConfidenceScore:   utils.PtrFromPgNumeric(res.AiConfidenceScore),
				DisputeCodes:        disputeCodes,
				DisputedReason:      res.DisputedReason.String,
				Parties:             parties,
				CreatedAt:           res.CreatedAt.Time,
			},
		})
		return
	}

	// Tabs "ward" (EC8B), "lga" (EC8C), "state" (EC8D) -> collation_results
	var (
		formType string
		lgaID    pgtype.Int4
		wardID   pgtype.Int4
	)

	switch tab {
	case "ward":
		formType = "EC8B"

		if scope.roleType == constants.RoleWardElectionSupervisor {
			lgaID = utils.PgInt4FromInt32(scope.lgaID)
			wardID = utils.PgInt4FromInt32(scope.wardID)
		} else {
			reqWard := utils.ParsePositiveQueryIntPtr[int32](q, "ward_id")
			if reqWard == nil {
				h.utils.RespondError(w, http.StatusBadRequest, "ward_id is required")
				return
			}

			// Verify the requested ward exists and belongs to this supervisor's LGA or state
			ward, status, errMsg := h.resolveScopedWard(r.Context(), scope, *reqWard)
			if status != 0 {
				h.utils.RespondError(w, status, errMsg)
				return
			}

			lgaID = utils.PgInt4FromInt32(ward.LgaID)
			wardID = utils.PgInt4FromInt32(ward.ID)
		}

	case "lga":
		formType = "EC8C"
		if scope.roleType == constants.RoleLgaElectionSupervisor {
			lgaID = utils.PgInt4FromInt32(scope.lgaID)
		} else {
			reqLga := utils.ParsePositiveQueryIntPtr[int32](q, "lga_id")
			if reqLga == nil {
				h.utils.RespondError(w, http.StatusBadRequest, "lga_id is required")
				return
			}

			lga, status, errMsg := h.resolveScopedLGA(r.Context(), scope, *reqLga)
			if status != 0 {
				h.utils.RespondError(w, status, errMsg)
				return
			}

			lgaID = utils.PgInt4FromInt32(lga.ID)
		}

	case "state":
		formType = "EC8D"
	}

	// Get the latest saved collation result
	colRes, err := h.collationService.GetLatestCollationResultForFigures(r.Context(), queries.GetLatestCollationResultForFiguresParams{
		ElectionID: *electionID,
		PartyID:    scope.partyID,
		FormType:   formType,
		StateID:    scope.stateID,
		LgaID:      lgaID,
		WardID:     wardID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.utils.RespondSuccessData(w, http.StatusOK, "No collation result uploaded yet", resultFiguresResponse{
				Tab:      tab,
				FormType: formType,
				Found:    false,
			})
			return
		}

		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation result figures: "+err.Error())
		return
	}

	// Read the party votes from JSON
	var parties []resultFigurePartyItem
	if len(colRes.CandidateResults) > 0 {
		_ = json.Unmarshal(colRes.CandidateResults, &parties)
	}
	// Send an empty list instead of null
	if parties == nil {
		parties = []resultFigurePartyItem{}
	}
	// Sort parties from highest to lowest vote count
	sort.Slice(parties, func(i, j int) bool { return parties[i].VoteCount > parties[j].VoteCount })

	// Send an empty list instead of null
	disputeCodes := colRes.DisputeCodes
	if disputeCodes == nil {
		disputeCodes = []string{}
	}

	// Send the extracted collation sheet (EC8B/EC8C/EC8D) totals, reconciliation flags, and ranked party breakdown
	h.utils.RespondSuccessData(w, http.StatusOK, "Result figures fetched", resultFiguresResponse{
		Tab:      tab,
		FormType: formType,
		Found:    true,
		Result: &resultFigureDetail{
			ID:                  colRes.ID,
			Status:              colRes.Status,
			RegisteredVoters:    int64(colRes.RegisteredVoters),
			AccreditedVoters:    int64(colRes.AccreditedVoters),
			VotesCast:           int64(colRes.VotesCast),
			ValidVotes:          int64(colRes.ValidVotes),
			RejectedVotes:       int64(colRes.RejectedVotes),
			SerialNumber:        colRes.SerialNumber.String,
			SheetDate:           utils.PgDateToString(colRes.SheetDate),
			OfficerName:         colRes.CollationOfficerName.String,
			HasOfficerSignature: colRes.HasCollationOfficerSignature,
			ResultSheetImageURL: colRes.ResultSheetImageUrl,
			ResultSheetVideoURL: colRes.ResultSheetVideoUrl.String,
			AIConfidenceScore:   utils.PtrFromPgNumeric(colRes.AiConfidenceScore),
			MatchesAgent:        utils.PtrFromPgBool(colRes.MatchesAgent),
			MatchesINEC:         utils.PtrFromPgBool(colRes.MatchesInec),
			DisputeCodes:        disputeCodes,
			DisputedReason:      colRes.DisputedReason.String,
			Parties:             parties,
			CreatedAt:           colRes.CreatedAt.Time,
		},
	})
}
