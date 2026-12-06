package polling_unit_updates

import (
	"context"
	"encoding/json"
	"fmt"
	"free9ja/api/internal/config"
	"free9ja/api/internal/constants"
	"free9ja/api/internal/db/queries"
	apimiddleware "free9ja/api/internal/middleware"
	"free9ja/api/internal/service/polling_unit_updates"
	supervisorassignmentsservice "free9ja/api/internal/service/supervisor_assignments"
	"free9ja/api/internal/utils"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service interface {
	CreateUpdate(ctx context.Context, input polling_unit_updates.CreateUpdateInput) (queries.PollingUnitUpdate, error)
	ListUpdates(ctx context.Context, params queries.ListPollingUnitUpdatesParams) ([]queries.ListPollingUnitUpdatesRow, error)
	GetMyLatestUpdate(ctx context.Context, electionGroupID int32, userID int64) (*queries.GetMyLatestPollingUnitUpdateRow, error)
	GetActiveIssues(ctx context.Context, pollingUnitID int32) ([]queries.ListActivePollingUnitIssuesRow, error)
	GetElectionGroupByID(ctx context.Context, id int32) (queries.ElectionGroup, error)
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

type Handler struct {
	service             Service
	assignmentsService  PollingUnitAssignmentsService
	supervisorService   SupervisorAssignmentsService
	pollingUnitsService PollingUnitsService
	utils               *utils.Utils
	validate            *validator.Validate
}

func NewHandler(s Service, u *utils.Utils, asgnSvc PollingUnitAssignmentsService, supSvc SupervisorAssignmentsService, puSvc PollingUnitsService) *Handler {
	return &Handler{
		service:             s,
		utils:               u,
		assignmentsService:  asgnSvc,
		supervisorService:   supSvc,
		pollingUnitsService: puSvc,
		validate:            validator.New(),
	}
}

type CreateUpdateRequest struct {
	AssignmentID      int64                            `json:"assignment_id"`
	PollingUnitID     int32                            `json:"polling_unit_id"`
	ElectionGroupID   int32                            `json:"election_group_id" validate:"required,gt=0"`
	StatusCategoryID  *int16                           `json:"status_category_id,omitempty" validate:"required,gt=0"`
	StatusOptionID    *int16                           `json:"status_option_id,omitempty"`
	HasIssues         bool                             `json:"has_issues"`
	IsEmergency       bool                             `json:"is_emergency"`
	IssueAction       string                           `json:"issue_action,omitempty"`
	ExistingIssueIDs  []int64                          `json:"existing_issue_ids,omitempty"`
	NewIssueOptionIDs []int16                          `json:"new_issue_option_ids,omitempty"`
	Title             *string                          `json:"title,omitempty" validate:"required,min=1"`
	Message           string                           `json:"message"`
	Media             []polling_unit_updates.MediaItem `json:"media,omitempty"`
	Latitude          *float64                         `json:"latitude,omitempty"`
	Longitude         *float64                         `json:"longitude,omitempty"`
	AccuracyMeters    *float64                         `json:"accuracy_meters,omitempty"`
	CreatedAt         *time.Time                       `json:"created_at,omitempty"`
}

// CreateUpdate godoc
// @Summary Create Polling Unit Update
// @Description Submit an update or report for a polling unit
// @Tags Updates
// @Accept json
// @Produce json
// @Param request body CreateUpdateRequest true "Update Details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-updates [post]
// @Security BearerAuth
func (h *Handler) CreateUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Decode request payload
	var req CreateUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate required fields
	if err := h.validate.Struct(req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}
	if req.Title == nil || len(strings.Fields(*req.Title)) < 2 {
		h.utils.RespondError(w, http.StatusBadRequest, "title must be at least 2 words")
		return
	}

	var roleType string
	var partyID *int16
	var stateID, lgaID, wardID int32
	var senatorialDistrictID, federalConstituencyID, stateAssemblyConstituencyID pgtype.Int4
	var assignmentArrivedAt, assignmentStartedAt, assignmentEndedAt pgtype.Timestamptz

	if req.AssignmentID > 0 {
		// Polling unit agent flow
		assignment, err := h.assignmentsService.GetMyAssignment(r.Context(), claims.UserID, req.ElectionGroupID)
		if err != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify assignment: "+err.Error())
			return
		}
		if status, errMsg := utils.ValidateAssignmentMatch(assignment, req.AssignmentID, req.PollingUnitID); status != 0 {
			h.utils.RespondError(w, status, errMsg)
			return
		}

		pu, err := h.pollingUnitsService.GetPollingUnitByID(r.Context(), req.PollingUnitID)
		if err != nil {
			h.utils.RespondError(w, http.StatusBadRequest, "Invalid polling unit id: "+err.Error())
			return
		}

		roleType = constants.RolePollingAgent
		partyID = &assignment.PartyID
		stateID = pu.StateID
		lgaID = pu.LgaID
		wardID = pu.WardID
		senatorialDistrictID = pu.SenatorialDistrictID
		federalConstituencyID = pu.FederalConstituencyID
		stateAssemblyConstituencyID = pu.StateConstituencyID
		assignmentArrivedAt = assignment.ArrivedAt
		assignmentStartedAt = assignment.ElectionStartedAt
		assignmentEndedAt = assignment.ElectionEndedAt
	} else {
		// Supervisor flow
		supRes, err := h.supervisorService.GetUserSupervisorAssignments(r.Context(), claims.UserID, req.ElectionGroupID)
		if err != nil {
			h.utils.RespondError(w, http.StatusInternalServerError, "Failed to verify supervisor assignment: "+err.Error())
			return
		}

		if supRes != nil {
			if supRes.WardSupervisor != nil && supRes.WardSupervisor.ID > 0 {
				roleType = constants.RoleWardElectionSupervisor
				stateID = int32(supRes.WardSupervisor.StateID)
				lgaID = supRes.WardSupervisor.LgaID
				wardID = supRes.WardSupervisor.WardID
				p := supRes.WardSupervisor.PartyID
				partyID = &p
			} else if supRes.LgaSupervisor != nil && supRes.LgaSupervisor.ID > 0 {
				roleType = constants.RoleLgaElectionSupervisor
				stateID = int32(supRes.LgaSupervisor.StateID)
				lgaID = supRes.LgaSupervisor.LgaID
				p := supRes.LgaSupervisor.PartyID
				partyID = &p
			} else if supRes.StateSupervisor != nil && supRes.StateSupervisor.ID > 0 {
				roleType = constants.RoleStateElectionSupervisor
				stateID = int32(supRes.StateSupervisor.StateID)
				p := supRes.StateSupervisor.PartyID
				partyID = &p
			}
		}
		if roleType == "" {
			h.utils.RespondError(w, http.StatusForbidden, "You do not have an active assignment for this election")
			return
		}

		if req.PollingUnitID > 0 {
			if pu, puErr := h.pollingUnitsService.GetPollingUnitByID(r.Context(), req.PollingUnitID); puErr == nil {
				stateID = pu.StateID
				lgaID = pu.LgaID
				wardID = pu.WardID
				senatorialDistrictID = pu.SenatorialDistrictID
				federalConstituencyID = pu.FederalConstituencyID
				stateAssemblyConstituencyID = pu.StateConstituencyID
			}
		}
	}

	// Verify election date: updates can only be submitted starting from election day.
	// A 1-day post-election window is allowed so agents with no/poor connectivity can sync offline outbox items.
	eg, err := h.service.GetElectionGroupByID(r.Context(), req.ElectionGroupID)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid election group: "+err.Error())
		return
	}

	if config.Load().Env == "production" {
		if err := utils.ValidateElectionReportingWindow(eg.ElectionDate.Time, time.Now(), utils.PostElectionCollationGraceDays); err != nil {
			h.utils.RespondError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	// Validate client created_at timestamp if provided (offline sync)
	var clientCreatedAt *time.Time
	if req.CreatedAt != nil && !req.CreatedAt.IsZero() {
		now := time.Now()
		// Guard: must not be in the future (allow 5m clock skew)
		if req.CreatedAt.After(now.Add(5 * time.Minute)) {
			h.utils.RespondError(w, http.StatusBadRequest, "created_at cannot be in the future")
			return
		}

		// Guard: must not be before election day
		electionDay := time.Date(eg.ElectionDate.Time.Year(), eg.ElectionDate.Time.Month(), eg.ElectionDate.Time.Day(), 0, 0, 0, 0, time.UTC)
		if utils.LagosDate(*req.CreatedAt).Before(electionDay) {
			h.utils.RespondError(w, http.StatusBadRequest, "created_at cannot be prior to election day")
			return
		}

		clientCreatedAt = req.CreatedAt
	}

	// Persist the update
	update, err := h.service.CreateUpdate(r.Context(), polling_unit_updates.CreateUpdateInput{
		RoleType:                    roleType,
		UserID:                      claims.UserID,
		PollingUnitID:               req.PollingUnitID,
		ElectionGroupID:             req.ElectionGroupID,
		AssignmentID:                req.AssignmentID,
		PartyID:                     partyID,
		StateID:                     stateID,
		LgaID:                       lgaID,
		WardID:                      wardID,
		SenatorialDistrictID:        senatorialDistrictID,
		FederalConstituencyID:       federalConstituencyID,
		StateAssemblyConstituencyID: stateAssemblyConstituencyID,
		StatusCategoryID:            req.StatusCategoryID,
		StatusOptionID:              req.StatusOptionID,
		HasIssues:                   req.HasIssues,
		IsEmergency:                 req.IsEmergency,
		IssueAction:                 req.IssueAction,
		ExistingIssueIDs:            req.ExistingIssueIDs,
		NewIssueOptionIDs:           req.NewIssueOptionIDs,
		Title:                       req.Title,
		Message:                     req.Message,
		Media:                       req.Media,
		Latitude:                    req.Latitude,
		Longitude:                   req.Longitude,
		AccuracyMeters:              req.AccuracyMeters,
		CreatedAt:                   clientCreatedAt,
		AssignmentArrivedAt:         assignmentArrivedAt,
		AssignmentElectionStartedAt: assignmentStartedAt,
		AssignmentElectionEndedAt:   assignmentEndedAt,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Return response
	h.utils.RespondSuccess(w, http.StatusCreated, "Update submitted successfully", map[string]interface{}{
		"update": update,
	})
}

// GetMyLatestUpdate returns the authenticated user's most recent update timestamp.
func (h *Handler) GetMyLatestUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := apimiddleware.GetClaims(r)
	if !ok {
		h.utils.RespondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	val := r.URL.Query().Get("election_group_id")
	v, err := strconv.ParseInt(val, 10, 32)
	if err != nil || v <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	latest, err := h.service.GetMyLatestUpdate(r.Context(), int32(v), claims.UserID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch latest update: "+err.Error())
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Latest update fetched", latest)
}

// ListUpdates godoc
// @Summary List Polling Unit Updates
// @Description Fetches a list of polling unit updates using cursor-based pagination
// @Tags Updates
// @Accept json
// @Produce json
// @Param election_group_id query int false "Filter by Election Group ID"
// @Param party_id query int false "Filter by Party ID"
// @Param polling_unit_id query int false "Filter by Polling Unit ID"
// @Param user_id query int false "Filter by User ID"
// @Param state_id query int false "Filter by State ID"
// @Param lga_id query int false "Filter by LGA ID"
// @Param ward_id query int false "Filter by Ward ID"
// @Param status_category_id query int false "Filter by Status Category ID"
// @Param has_issues query bool false "Filter by Has Issues"
// @Param has_media query bool false "Filter by Has Media"
// @Param cursor query int false "Cursor (ID to paginate from)"
// @Param limit query int false "Limit (default 20, max 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-updates [get]
// @Security BearerAuth
func (h *Handler) ListUpdates(w http.ResponseWriter, r *http.Request) {
	var params queries.ListPollingUnitUpdatesParams

	if val := r.URL.Query().Get("election_group_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.ElectionGroupID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("party_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			params.PartyID = pgtype.Int2{Int16: int16(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("polling_unit_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.PollingUnitID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("user_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			params.UserID = pgtype.Int8{Int64: v, Valid: true}
		}
	}
	if val := r.URL.Query().Get("state_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 16); err == nil {
			params.StateID = pgtype.Int2{Int16: int16(v), Valid: true}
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
	if val := r.URL.Query().Get("state_assembly_constituency_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 32); err == nil {
			params.StateAssemblyConstituencyID = pgtype.Int4{Int32: int32(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("status_category_id"); val != "" {
		if v, err := strconv.ParseInt(val, 10, 16); err == nil {
			params.StatusCategoryID = pgtype.Int2{Int16: int16(v), Valid: true}
		}
	}
	if val := r.URL.Query().Get("has_issues"); val != "" {
		if v, err := strconv.ParseBool(val); err == nil {
			params.HasIssues = pgtype.Bool{Bool: v, Valid: true}
		}
	} else if val := r.URL.Query().Get("is_report"); val != "" {
		if v, err := strconv.ParseBool(val); err == nil {
			params.HasIssues = pgtype.Bool{Bool: v, Valid: true}
		}
	}
	if val := r.URL.Query().Get("has_media"); val != "" {
		if v, err := strconv.ParseBool(val); err == nil {
			params.HasMedia = pgtype.Bool{Bool: v, Valid: true}
		}
	}

	// Pagination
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

	updates, err := h.service.ListUpdates(r.Context(), params)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to list updates: "+err.Error())
		return
	}

	var nextCursor *int64
	if len(updates) > 0 && len(updates) == int(params.Limit) {
		lastItem := updates[len(updates)-1]
		nextCursor = &lastItem.ID
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Updates retrieved successfully", map[string]interface{}{
		"updates":     updates,
		"next_cursor": nextCursor,
	})
}

// ListActiveIssues godoc
// @Summary List Active Polling Unit Issues
// @Description Fetches active issues currently affecting a specific polling unit
// @Tags Updates
// @Accept json
// @Produce json
// @Param polling_unit_id query int true "Polling Unit ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /polling-unit-updates/issues [get]
// @Security BearerAuth
func (h *Handler) ListActiveIssues(w http.ResponseWriter, r *http.Request) {
	val := r.URL.Query().Get("polling_unit_id")
	if val == "" {
		h.utils.RespondError(w, http.StatusBadRequest, "polling_unit_id is required")
		return
	}
	puID, err := strconv.ParseInt(val, 10, 32)
	if err != nil || puID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "invalid polling_unit_id")
		return
	}

	issues, err := h.service.GetActiveIssues(r.Context(), int32(puID))
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch active issues: "+err.Error())
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Active issues retrieved successfully", issues)
}

// GetNewsLead handles deliberate news lead fetches using operational geography filters.
func (h *Handler) GetNewsLead(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	stateID := q.Get("state_id")
	selectorType := q.Get("selector_type")
	senatorialDistrictID := q.Get("senatorial_district_id")
	federalConstituencyID := q.Get("federal_constituency_id")
	stateAssemblyConstituencyID := q.Get("state_assembly_constituency_id")
	lgaID := q.Get("lga_id")
	wardID := q.Get("ward_id")
	pollingUnitID := q.Get("polling_unit_id")

	fmt.Printf(
		"[GetNewsLead] access => party_id=%d, scope=%q, state_id=%v, lga_id=%v, ward_id=%v | filters => state_id=%q, selector_type=%q, senatorial_district_id=%q, federal_constituency_id=%q, state_assembly_constituency_id=%q, lga_id=%q, ward_id=%q, polling_unit_id=%q\n",
		access.PartyID,
		access.Scope,
		access.StateID,
		access.LgaID,
		access.WardID,
		stateID,
		selectorType,
		senatorialDistrictID,
		federalConstituencyID,
		stateAssemblyConstituencyID,
		lgaID,
		wardID,
		pollingUnitID,
	)

	h.utils.RespondSuccess(w, http.StatusOK, "News lead filters received", map[string]interface{}{
		"access": map[string]interface{}{
			"party_id": access.PartyID,
			"scope":    access.Scope,
			"state_id": access.StateID,
			"lga_id":   access.LgaID,
			"ward_id":  access.WardID,
		},
		"filters": map[string]interface{}{
			"state_id":                       stateID,
			"selector_type":                  selectorType,
			"senatorial_district_id":         senatorialDistrictID,
			"federal_constituency_id":        federalConstituencyID,
			"state_assembly_constituency_id": stateAssemblyConstituencyID,
			"lga_id":                         lgaID,
			"ward_id":                        wardID,
			"polling_unit_id":                pollingUnitID,
		},
	})
}
