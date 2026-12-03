package simulation

import (
	"encoding/json"
	"net/http"

	simulationservice "free9ja/api/internal/service/simulation"
	"free9ja/api/internal/utils"
)

type Handler struct {
	service *simulationservice.Service
	utils   *utils.Utils
}

func NewHandler(service *simulationservice.Service, u *utils.Utils) *Handler {
	return &Handler{
		service: service,
		utils:   u,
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

// RunFullDayDemo replays a full election-day scripted demo across assigned agents and supervisors.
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

	// Execute full-day simulation waves and collect summary metrics
	res, err := h.service.RunFullDayDemo(r.Context(), req)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return demo run results
	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}

// ResetUpdates removes simulated updates and issues for the specified election group / party / states.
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
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}
