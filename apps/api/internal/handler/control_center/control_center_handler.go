package controlcenter

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	apimiddleware "free9ja/api/internal/middleware"
	controlcenterservice "free9ja/api/internal/service/control_center"
	"free9ja/api/internal/utils"
)

type ScopedGeoFilters struct {
	StateID               *int16 `json:"state_id"`
	LgaID                 *int32 `json:"lga_id"`
	WardID                *int32 `json:"ward_id"`
	PollingUnitID         *int32 `json:"polling_unit_id"`
	SenatorialDistrictID  *int32 `json:"senatorial_district_id"`
	FederalConstituencyID *int32 `json:"federal_constituency_id"`
	StateConstituencyID   *int32 `json:"state_constituency_id"`
}

func parsePositiveInt16(val string) *int16 {
	if val == "" {
		return nil
	}
	v, err := strconv.ParseInt(val, 10, 16)
	if err != nil || v <= 0 {
		return nil
	}
	out := int16(v)
	return &out
}

func parsePositiveInt32(val string) *int32 {
	if val == "" {
		return nil
	}
	v, err := strconv.ParseInt(val, 10, 32)
	if err != nil || v <= 0 {
		return nil
	}
	out := int32(v)
	return &out
}

// resolveScopedFilters enforces the user's allowed access scope over the requested query filters.
func resolveScopedFilters(access apimiddleware.ControlCenterAccess, q url.Values) ScopedGeoFilters {
	req := ScopedGeoFilters{
		StateID:               parsePositiveInt16(q.Get("state_id")),
		LgaID:                 parsePositiveInt32(q.Get("lga_id")),
		WardID:                parsePositiveInt32(q.Get("ward_id")),
		PollingUnitID:         parsePositiveInt32(q.Get("polling_unit_id")),
		SenatorialDistrictID:  parsePositiveInt32(q.Get("senatorial_district_id")),
		FederalConstituencyID: parsePositiveInt32(q.Get("federal_constituency_id")),
		StateConstituencyID:   parsePositiveInt32(q.Get("state_constituency_id")),
	}

	switch access.Scope {
	case "national":
		return req
	case "state":
		req.StateID = access.StateID
		return req
	default:
		return ScopedGeoFilters{
			StateID: access.StateID,
		}
	}
}

type Handler struct {
	service *controlcenterservice.Service
	utils   *utils.Utils
}

func NewHandler(service *controlcenterservice.Service, utilsInstance *utils.Utils) *Handler {
	return &Handler{
		service: service,
		utils:   utilsInstance,
	}
}

// GetNewsLead handles deliberate news lead fetches using operational geography filters.
func (h *Handler) GetNewsLead(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	selectorType := q.Get("selector_type")
	geo := resolveScopedFilters(access, q)

	fmt.Printf(
		"[GetNewsLead] access => party_id=%d, eg=%d, scope=%q | resolved => state_id=%v, lga_id=%v, ward_id=%v, pu_id=%v, sen=%v, fed=%v, state_const=%v, selector_type=%q\n",
		access.PartyID,
		access.ElectionGroupID,
		access.Scope,
		geo.StateID,
		geo.LgaID,
		geo.WardID,
		geo.PollingUnitID,
		geo.SenatorialDistrictID,
		geo.FederalConstituencyID,
		geo.StateConstituencyID,
		selectorType,
	)

	h.utils.RespondSuccess(w, http.StatusOK, "News lead filters received", map[string]interface{}{
		"access": map[string]interface{}{
			"party_id":          access.PartyID,
			"election_group_id": access.ElectionGroupID,
			"scope":             access.Scope,
		},
		"filters": geo,
	})
}

// GetResultsUploadedSummary returns upload summary counts for the control-center results header charts.
func (h *Handler) GetResultsUploadedSummary(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionID := q.Get("election_id")
	officeID := q.Get("office_id")
	resultType := q.Get("result_type")
	selectorType := q.Get("selector_type")
	geo := resolveScopedFilters(access, q)

	fmt.Printf(
		"[GetResultsUploadedSummary] access => party_id=%d, eg=%d, scope=%q | resolved => election_id=%q, office_id=%q, result_type=%q, selector_type=%q, state_id=%v, lga_id=%v, ward_id=%v, pu_id=%v, sen=%v, fed=%v, state_const=%v\n",
		access.PartyID,
		access.ElectionGroupID,
		access.Scope,
		electionID,
		officeID,
		resultType,
		selectorType,
		geo.StateID,
		geo.LgaID,
		geo.WardID,
		geo.PollingUnitID,
		geo.SenatorialDistrictID,
		geo.FederalConstituencyID,
		geo.StateConstituencyID,
	)

	h.utils.RespondSuccess(w, http.StatusOK, "Results uploaded summary filters received", map[string]interface{}{
		"access": map[string]interface{}{
			"party_id":          access.PartyID,
			"election_group_id": access.ElectionGroupID,
			"scope":             access.Scope,
		},
		"filters": map[string]interface{}{
			"election_id":   electionID,
			"office_id":     officeID,
			"result_type":   resultType,
			"selector_type": selectorType,
			"geo":           geo,
		},
	})
}
