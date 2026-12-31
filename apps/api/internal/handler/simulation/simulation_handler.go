package simulation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"free9ja/api/internal/config"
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

// ResetAgentsAndSupervisors deletes all polling unit agents and supervisors and resets their ID sequences.
func (h *Handler) ResetAgentsAndSupervisors(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.ResetAgentsAndSupervisors(r.Context())
	h.respondSimulationResult(w, res, err)
}

// respondSimulationResult sends an error if err is not nil, or returns the data as JSON.
func (h *Handler) respondSimulationResult(w http.ResponseWriter, data interface{}, err error) {
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

// GetResultsStats returns assigned PU counts, existing simulated results, and results media counts.
func (h *Handler) GetResultsStats(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.ResultsSimulationStatsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 || req.ElectionID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id, election_id, and party_id are required")
		return
	}
	res, err := h.service.GetResultsSimulationStats(r.Context(), req)
	h.respondSimulationResult(w, res, err)
}

// RunResultsSimulation enqueues a background Asynq job to simulate polling unit and INEC results across the selected scope.
func (h *Handler) RunResultsSimulation(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.RunResultsSimulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Make sure election group, election, and party IDs are given
	if req.ElectionGroupID <= 0 || req.ElectionID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id, election_id, and party_id are required")
		return
	}

	// Send the simulation job to run in the background
	if err := h.distributor.DistributeTaskRunResultsSimulation(r.Context(), &worker.RunResultsSimulationPayload{
		Request: req,
	}); err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to queue results simulation: %v", err))
		return
	}

	// Tell the caller the job is queued
	h.utils.RespondJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"queued":  true,
			"message": "Results simulation queued in background",
		},
	})
}

// ResetResultsSimulation enqueues a background Asynq job to delete simulated agent, final, and INEC results.
func (h *Handler) ResetResultsSimulation(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.ResetResultsSimulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id and party_id are required")
		return
	}
	if err := h.distributor.DistributeTaskResetResultsSimulation(r.Context(), &worker.ResetResultsSimulationPayload{
		Request: req,
	}); err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to queue results reset: %v", err))
		return
	}
	h.utils.RespondJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"queued":  true,
			"message": "Results reset queued in background",
		},
	})
}

// RebuildElectionRollups enqueues a background Asynq job to rebuild agent and shared INEC rollup tables.
func (h *Handler) RebuildElectionRollups(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.RebuildRollupsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.ElectionGroupID <= 0 || req.ElectionID <= 0 || req.PartyID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id, election_id, and party_id are required")
		return
	}

	if err := h.distributor.DistributeTaskRebuildElectionRollups(r.Context(), &worker.RebuildElectionRollupsPayload{
		Request: req,
	}); err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to queue rollups rebuild: %v", err))
		return
	}

	h.utils.RespondJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"queued":  true,
			"message": "Election rollups rebuild queued in background",
		},
	})
}

// TruncateAllResults wipes all results, collation sheets, rollups, and grabber logs (development only).
func (h *Handler) TruncateAllResults(w http.ResponseWriter, r *http.Request) {
	if config.Load().Env != "development" {
		h.utils.RespondError(w, http.StatusForbidden, "Truncating all results is only allowed in development")
		return
	}
	res, err := h.service.TruncateAllResults(r.Context())
	h.respondSimulationResult(w, res, err)
}
