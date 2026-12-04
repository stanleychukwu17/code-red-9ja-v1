package simulation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	simulationservice "free9ja/api/internal/service/simulation"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"
)

type Handler struct {
	service     *simulationservice.Service
	distributor worker.TaskDistributor
	utils       *utils.Utils
}

func NewHandler(service *simulationservice.Service, distributor worker.TaskDistributor, u *utils.Utils) *Handler {
	return &Handler{
		service:     service,
		distributor: distributor,
		utils:       u,
	}
}

// TestMediaFolderIndex is a public test endpoint to inspect resolved R2 folders and sample media picks.
func (h *Handler) TestMediaFolderIndex(w http.ResponseWriter, r *http.Request) {
	root := r.URL.Query().Get("root")
	zone := r.URL.Query().Get("zone")

	res, err := h.service.TestMediaFolderIndex(r.Context(), root, zone)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}

// GetStats returns assigned unit counts, active simulation script runs, and resolved media asset counts.
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	// Parse and validate simulation scope parameters
	var req simulationservice.SimulationStatsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id and party_id are required")
		return
	}

	// Fetch aggregated assignment counts and media folder stats
	res, err := h.service.GetStats(r.Context(), req)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return simulation preview payload
	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}

// RunFullDayDemo enqueues an asynchronous Asynq job to replay a full-day simulation demo.
func (h *Handler) RunFullDayDemo(w http.ResponseWriter, r *http.Request) {
	// Parse and validate demo execution scope
	var req simulationservice.RunFullDayDemoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id and party_id are required")
		return
	}

	// Acquire per-scope Redis lock, persist queued status, and enqueue on Asynq
	status, err := h.service.QueueFullDayDemo(r.Context(), req, func(ctx context.Context, payload simulationservice.RunFullDayDemoJobPayload) error {
		return h.distributor.DistributeTaskRunSimulationDemo(ctx, &worker.RunSimulationDemoPayload{
			JobID:   payload.JobID,
			Request: payload.Request,
		})
	})

	if err != nil {
		if errors.Is(err, simulationservice.ErrSimulationAlreadyRunning) {
			h.utils.RespondError(w, http.StatusConflict, err.Error())
			return
		}

		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return queued job status immediately
	h.utils.RespondJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"data":    status,
	})
}

// GetJobStatus returns the latest Redis-tracked progress for a simulation demo run.
func (h *Handler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	egRaw := r.URL.Query().Get("election_group_id")
	partyRaw := r.URL.Query().Get("party_id")

	egID, err := strconv.ParseInt(egRaw, 10, 32)
	if err != nil || egID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "valid election_group_id is required")
		return
	}
	partyID, err := strconv.ParseInt(partyRaw, 10, 16)
	if err != nil || partyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "valid party_id is required")
		return
	}

	status, err := h.service.GetJobStatus(r.Context(), int32(egID), int16(partyID))
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    status,
	})
}

// ResetUpdates removes simulated updates and issues for the specified election group / party.
func (h *Handler) ResetUpdates(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.ResetUpdatesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	res, err := h.service.ResetUpdates(r.Context(), req)
	if err != nil {
		if errors.Is(err, simulationservice.ErrSimulationAlreadyRunning) {
			h.utils.RespondError(w, http.StatusConflict, err.Error())
			return
		}
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}
