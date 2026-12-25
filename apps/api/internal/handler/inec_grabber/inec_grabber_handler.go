package inecgrabber

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"free9ja/api/internal/config"
	inecservice "free9ja/api/internal/service/inec_grabber"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"

	"github.com/go-chi/chi/v5"
)

type INECGrabberHandler struct {
	svc         *inecservice.INECGrabberService
	distributor worker.TaskDistributor
	utils       *utils.Utils
}

func NewINECGrabberHandler(svc *inecservice.INECGrabberService, distributor worker.TaskDistributor, u *utils.Utils) *INECGrabberHandler {
	return &INECGrabberHandler{
		svc:         svc,
		distributor: distributor,
		utils:       u,
	}
}

// SyncGrabber godoc
// @Summary      Manually trigger INEC result grabber sync
// @Description  Triggers a manual sync run for the specified INEC result grabber
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "INEC Result Grabber ID"
// @Success      200 {object} map[string]interface{} "Sync completed successfully"
// @Failure      400 {object} map[string]interface{} "Invalid request params"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/inec-result-grabbers/{id}/sync [post]
func (h *INECGrabberHandler) SyncGrabber(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	grabberID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		slog.Warn("SyncGrabber request received with invalid ID", "id", idStr, "err", err)
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid grabber ID")
		return
	}

	// Read extra sync settings if the caller sent any.
	var opts inecservice.SyncOptions
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&opts)
	}

	slog.Info("INEC SyncGrabber API hit", "grabber_id", grabberID, "upload_to_r2", opts.UploadToR2, "ai_extract", opts.AIExtract, "force", opts.Force)

	// Validate grabber status before enqueueing so paused/completed errors return 400 immediately
	if err := h.svc.ValidateSync(r.Context(), grabberID, opts); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Dispatch the scrape to the Asynq background worker with no 15-minute HTTP deadline
	if err := h.distributor.DistributeTaskSyncINECGrabber(r.Context(), &worker.SyncINECGrabberPayload{
		GrabberID: grabberID,
		Options:   opts,
	}); err != nil {
		slog.Error("INEC SyncGrabber failed to enqueue background job", "grabber_id", grabberID, "err", err)
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to queue INEC grabber sync")
		return
	}

	h.utils.RespondSuccess(w, http.StatusAccepted, "INEC result grabber sync queued in background", map[string]interface{}{
		"grabber_id": grabberID,
		"queued":     true,
	})
}

// PreviewElections fetches matching upstream INEC elections for a grabber, optionally filtered by year.
func (h *INECGrabberHandler) PreviewElections(w http.ResponseWriter, r *http.Request) {
	// Parse and validate the grabber ID path parameter
	idStr := chi.URLParam(r, "id")
	grabberID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid grabber ID")
		return
	}

	// Parse optional year query filter
	var year *int
	if yStr := r.URL.Query().Get("year"); yStr != "" {
		if y, err := strconv.Atoi(yStr); err == nil && y > 0 {
			year = &y
		}
	}

	// Fetch matching upstream INEC elections for this grabber
	elections, err := h.svc.PreviewINECElections(r.Context(), grabberID, year)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "INEC elections fetched successfully", map[string]interface{}{
		"elections": elections,
	})
}

// DiscoverElections queries INEC elections directly by office_id, optional state_id, and optional year.
func (h *INECGrabberHandler) DiscoverElections(w http.ResponseWriter, r *http.Request) {
	// Require a valid local office_id to map to an INEC election_type
	officeStr := r.URL.Query().Get("office_id")
	officeIDVal, err := strconv.ParseInt(officeStr, 10, 16)
	if err != nil || officeIDVal <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "valid office_id is required")
		return
	}

	// Parse optional state_id filter (omitted for nationwide elections)
	var stateID *int16
	if sStr := r.URL.Query().Get("state_id"); sStr != "" {
		if sVal, err := strconv.ParseInt(sStr, 10, 16); err == nil && sVal > 0 {
			v := int16(sVal)
			stateID = &v
		}
	}

	// Parse optional target year filter (e.g. 2023, 2022)
	var year *int
	if yStr := r.URL.Query().Get("year"); yStr != "" {
		if y, err := strconv.Atoi(yStr); err == nil && y > 0 {
			year = &y
		}
	}

	// Query upstream INEC IReV API for matching elections
	elections, err := h.svc.DiscoverINECElections(r.Context(), int16(officeIDVal), stateID, year)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "INEC elections discovered successfully", map[string]interface{}{
		"elections": elections,
	})
}

// SyncLGAWardMongoIDs loops through all states for an INEC election and backfills lgas.mongo_id and wards.mongo_id.
func (h *INECGrabberHandler) SyncLGAWardMongoIDs(w http.ResponseWriter, r *http.Request) {
	// Parse and validate the pinned upstream INEC election ID
	var body struct {
		INECElectionID string `json:"inec_election_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.INECElectionID == "" {
		h.utils.RespondError(w, http.StatusBadRequest, "inec_election_id is required")
		return
	}

	// Use a detached 5-minute context so all 37 state requests finish even if the client disconnects
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Loop through all states and backfill lgas.mongo_id and wards.mongo_id by primary key
	lgasSynced, wardsSynced, err := h.svc.SyncAllStatesMongoIDs(ctx, body.INECElectionID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "LGAs and wards mongo_id sync completed", map[string]interface{}{
		"lgas_synced":  lgasSynced,
		"wards_synced": wardsSynced,
	})
}

// TogglePause godoc
// @Summary      Toggle pause/resume status of INEC result grabber
// @Tags         INEC Result Grabber
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "INEC Result Grabber ID"
// @Success      200 {object} map[string]interface{}
// @Router       /admin/inec-result-grabbers/{id}/toggle-pause [post]
func (h *INECGrabberHandler) TogglePause(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	grabberID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid grabber ID")
		return
	}

	grabber, err := h.svc.TogglePause(r.Context(), grabberID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	msg := "INEC grabber paused"
	if grabber.SyncStatus != "paused" {
		msg = "INEC grabber resumed"
	}

	h.utils.RespondSuccess(w, http.StatusOK, msg, map[string]interface{}{
		"grabber": grabber,
	})
}

// ListLogs godoc
// @Summary      List INEC result grabber sync logs
// @Description  Retrieves paginated execution logs for a specific INEC result grabber
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "INEC Result Grabber ID"
// @Param        limit query int false "Limit results (default 20)"
// @Param        offset query int false "Offset results (default 0)"
// @Success      200 {object} map[string]interface{} "Logs retrieved successfully"
// @Failure      400 {object} map[string]interface{} "Invalid grabber ID"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/inec-result-grabbers/{id}/logs [get]
func (h *INECGrabberHandler) ListLogs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	grabberID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid grabber ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	logs, err := h.svc.ListLogs(r.Context(), grabberID, int32(limit), int32(offset))
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Logs retrieved successfully", map[string]interface{}{
		"logs": logs,
	})
}

// ListUnmatchedResults godoc
// @Summary      List unmatched polling unit results
// @Description  Retrieves paginated queue of results submitted without a matching polling unit in the system
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        election_id query int false "Filter by election ID"
// @Param        resolution_status query string false "Filter by status (pending, resolved_mapped, resolved_created_pu, rejected)"
// @Param        limit query int false "Limit results (default 20)"
// @Param        offset query int false "Offset results (default 0)"
// @Success      200 {object} map[string]interface{} "Unmatched results retrieved successfully"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/unmatched-polling-unit-results [get]
func (h *INECGrabberHandler) ListUnmatchedResults(w http.ResponseWriter, r *http.Request) {
	var electionID *int32
	if eStr := r.URL.Query().Get("election_id"); eStr != "" {
		if id, err := strconv.ParseInt(eStr, 10, 32); err == nil {
			val := int32(id)
			electionID = &val
		}
	}

	var status *string
	if st := r.URL.Query().Get("resolution_status"); st != "" {
		status = &st
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	results, err := h.svc.ListUnmatchedResults(r.Context(), electionID, status, int32(limit), int32(offset))
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Unmatched results retrieved successfully", map[string]interface{}{
		"unmatched_results": results,
	})
}

type ResolveUnmatchedRequest struct {
	Status        string `json:"status"` // resolved_mapped, resolved_created_pu, rejected
	Notes         string `json:"notes"`
	PollingUnitID *int32 `json:"polling_unit_id"`
}

// ResolveUnmatchedResult godoc
// @Summary      Resolve unmatched polling unit result
// @Description  Resolves an unmatched result by mapping to an existing/new polling unit or rejecting it
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Unmatched Result ID"
// @Param        request body ResolveUnmatchedRequest true "Resolution payload"
// @Success      200 {object} map[string]interface{} "Unmatched result resolved successfully"
// @Failure      400 {object} map[string]interface{} "Invalid request payload or ID"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/unmatched-polling-unit-results/{id}/resolve [post]
func (h *INECGrabberHandler) ResolveUnmatchedResult(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	unmatchedID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid unmatched result ID")
		return
	}

	var body ResolveUnmatchedRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if body.Status != "resolved_mapped" && body.Status != "resolved_created_pu" && body.Status != "rejected" {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid resolution status")
		return
	}

	adminUserID := int64(1) // Placeholder system admin user ID

	res, err := h.svc.ResolveUnmatchedResult(r.Context(), unmatchedID, body.Status, body.Notes, body.PollingUnitID, adminUserID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Unmatched result resolved successfully", map[string]interface{}{
		"result": res,
	})
}

// ListGrabbers godoc
// @Summary      List INEC result grabbers
// @Description  Retrieves paginated INEC result grabbers with election details and metrics
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        limit query int false "Limit results (default 20)"
// @Param        cursor query int false "Cursor for pagination"
// @Success      200 {object} map[string]interface{} "INEC result grabbers retrieved successfully"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/inec-result-grabbers [get]
func (h *INECGrabberHandler) ListGrabbers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	var cursor *int64
	if cStr := q.Get("cursor"); cStr != "" {
		if c, err := strconv.ParseInt(cStr, 10, 64); err == nil {
			cursor = &c
		}
	}

	grabbers, err := h.svc.ListGrabbersPaginated(r.Context(), inecservice.ListGrabbersFilter{
		Cursor:           cursor,
		Limit:            int32(limit),
		ElectionGroupIDs: utils.ParseCommaSeparatedInts[int32](q.Get("election_group_ids"), 32),
		Scopes:           utils.ParseCommaSeparatedStrings(q.Get("scopes")),
		Statuses:         utils.ParseCommaSeparatedStrings(q.Get("statuses")),
		StateIDs:         utils.ParseCommaSeparatedInts[int16](q.Get("state_ids"), 16),
		OfficeIDs:        utils.ParseCommaSeparatedInts[int16](q.Get("office_ids"), 16),
		DateFrom:         q.Get("date_from"),
		DateTo:           q.Get("date_to"),
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var nextCursor *int64
	hasMore := false
	if len(grabbers) > 0 {
		lastID := grabbers[len(grabbers)-1].ID
		nextCursor = &lastID
		if len(grabbers) >= limit {
			hasMore = true
		}
	}

	h.utils.RespondSuccess(w, http.StatusOK, "INEC result grabbers retrieved successfully", map[string]interface{}{
		"inec_result_grabbers": grabbers,
		"meta": map[string]interface{}{
			"has_more":    hasMore,
			"next_cursor": nextCursor,
			"limit":       limit,
		},
	})
}

// ListAllLogs godoc
// @Summary      List all INEC result grabber logs
// @Description  Retrieves paginated execution logs across grabbers
// @Tags         INEC Result Grabber
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        grabber_id query int false "Filter by grabber ID"
// @Param        limit query int false "Limit results (default 20)"
// @Param        cursor query int false "Cursor for pagination"
// @Success      200 {object} map[string]interface{} "Logs retrieved successfully"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /admin/inec-result-grabber-logs [get]
func (h *INECGrabberHandler) ListAllLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	var grabberID *int64
	if gStr := r.URL.Query().Get("grabber_id"); gStr != "" {
		if g, err := strconv.ParseInt(gStr, 10, 64); err == nil {
			grabberID = &g
		}
	}
	var cursor *int64
	if cStr := r.URL.Query().Get("cursor"); cStr != "" {
		if c, err := strconv.ParseInt(cStr, 10, 64); err == nil {
			cursor = &c
		}
	}

	logs, err := h.svc.ListLogsPaginated(r.Context(), grabberID, cursor, int32(limit))
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var nextCursor *int64
	hasMore := false
	if len(logs) > 0 {
		lastID := logs[len(logs)-1].ID
		nextCursor = &lastID
		if len(logs) >= limit {
			hasMore = true
		}
	}

	h.utils.RespondSuccess(w, http.StatusOK, "Logs retrieved successfully", map[string]interface{}{
		"logs": logs,
		"meta": map[string]interface{}{
			"has_more":    hasMore,
			"next_cursor": nextCursor,
			"limit":       limit,
		},
	})
}

// SubmitMockEEc8a handles admin uploads simulating an INEC Form E-EC8A submission.
// It extracts the uploaded R2 sheet image via Gemini, cross-checks declared counts,
// persists the result to inec_polling_unit_results, and returns the diff summary.
func (h *INECGrabberHandler) SubmitMockEEc8a(w http.ResponseWriter, r *http.Request) {
	if config.Load().Env != "development" {
		h.utils.RespondError(w, http.StatusForbidden, "This endpoint is only available in development mode")
		return
	}

	var input inecservice.MockEEc8aSubmitInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	result, err := h.svc.SubmitMockEEc8a(r.Context(), input)
	if err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "INEC E-EC8A result processed successfully", result)
}
