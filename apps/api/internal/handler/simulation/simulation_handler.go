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

// PreviewUpdates returns assigned agent/supervisor counts and resolved media folders for the given scope.
func (h *Handler) PreviewUpdates(w http.ResponseWriter, r *http.Request) {
	// Decode and validate the scope payload
	var req simulationservice.PreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	// Compute live coverage counts and matching asset folders
	res, err := h.service.Preview(r.Context(), req)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return preview summary to the admin UI
	h.utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    res,
	})
}

// RunUpdatesWave generates and batch-inserts simulated updates, media, and issues for assigned agents/supervisors.
func (h *Handler) RunUpdatesWave(w http.ResponseWriter, r *http.Request) {
	var req simulationservice.RunUpdatesWaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.ElectionGroupID <= 0 {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	res, err := h.service.RunUpdatesWave(r.Context(), req)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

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
