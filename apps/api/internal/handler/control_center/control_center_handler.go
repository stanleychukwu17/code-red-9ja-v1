package controlcenter

import (
	"fmt"
	"net/http"

	apimiddleware "free9ja/api/internal/middleware"
	controlcenterservice "free9ja/api/internal/service/control_center"
	"free9ja/api/internal/utils"
)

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

// GetResultsUploadedSummary returns upload summary counts for the control-center results header charts.
func (h *Handler) GetResultsUploadedSummary(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionGroupID := q.Get("election_group_id")
	electionID := q.Get("election_id")
	officeID := q.Get("office_id")
	resultType := q.Get("result_type")
	stateID := q.Get("state_id")
	selectorType := q.Get("selector_type")
	senatorialDistrictID := q.Get("senatorial_district_id")
	federalConstituencyID := q.Get("federal_constituency_id")
	stateConstituencyID := q.Get("state_constituency_id")
	lgaID := q.Get("lga_id")
	wardID := q.Get("ward_id")
	pollingUnitID := q.Get("polling_unit_id")

	fmt.Printf(
		"[GetResultsUploadedSummary] access => party_id=%d, eg=%d, scope=%q, state_id=%v, lga_id=%v, ward_id=%v | filters => election_group_id=%q, election_id=%q, office_id=%q, result_type=%q, state_id=%q, selector_type=%q, senatorial_district_id=%q, federal_constituency_id=%q, state_constituency_id=%q, lga_id=%q, ward_id=%q, polling_unit_id=%q\n",
		access.PartyID,
		access.ElectionGroupID,
		access.Scope,
		access.StateID,
		access.LgaID,
		access.WardID,
		electionGroupID,
		electionID,
		officeID,
		resultType,
		stateID,
		selectorType,
		senatorialDistrictID,
		federalConstituencyID,
		stateConstituencyID,
		lgaID,
		wardID,
		pollingUnitID,
	)

	h.utils.RespondSuccess(w, http.StatusOK, "Results uploaded summary filters received", map[string]interface{}{
		"access": map[string]interface{}{
			"party_id":          access.PartyID,
			"election_group_id": access.ElectionGroupID,
			"scope":             access.Scope,
			"state_id":          access.StateID,
			"lga_id":            access.LgaID,
			"ward_id":           access.WardID,
		},
		"filters": map[string]interface{}{
			"election_group_id":       electionGroupID,
			"election_id":             electionID,
			"office_id":               officeID,
			"result_type":             resultType,
			"state_id":                stateID,
			"selector_type":           selectorType,
			"senatorial_district_id":  senatorialDistrictID,
			"federal_constituency_id": federalConstituencyID,
			"state_constituency_id":   stateConstituencyID,
			"lga_id":                  lgaID,
			"ward_id":                 wardID,
			"polling_unit_id":         pollingUnitID,
		},
	})
}
