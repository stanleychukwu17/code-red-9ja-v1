package controlcenter

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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

// resolveScopedFilters reads place IDs from the URL and locks them to what the user can see.
func (h *Handler) resolveScopedFilters(ctx context.Context, access apimiddleware.ControlCenterAccess, q url.Values) controlcenterservice.ScopedGeoFilters {
	req := controlcenterservice.ScopedGeoFilters{
		StateID:               utils.ParsePositiveQueryIntPtr[int16](q, "state_id"),
		LgaID:                 utils.ParsePositiveQueryIntPtr[int32](q, "lga_id"),
		WardID:                utils.ParsePositiveQueryIntPtr[int32](q, "ward_id"),
		PollingUnitID:         utils.ParsePositiveQueryIntPtr[int32](q, "polling_unit_id"),
		SenatorialDistrictID:  utils.ParsePositiveQueryIntPtr[int32](q, "senatorial_district_id"),
		FederalConstituencyID: utils.ParsePositiveQueryIntPtr[int32](q, "federal_constituency_id"),
		StateConstituencyID:   utils.ParsePositiveQueryIntPtr[int32](q, "state_constituency_id"),
	}

	return h.service.ResolveScopedFilters(ctx, access.Scope, access.StateID, req)
}

// GetNewsLead handles deliberate news lead fetches using operational geography filters.
func (h *Handler) GetNewsLead(w http.ResponseWriter, r *http.Request) {
	// Check which party this user belongs to
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, group, and polling unit IDs from the link
	q := r.URL.Query()
	selectorType := q.Get("selector_type")
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	fmt.Printf(
		"[GetNewsLead] access => party_id=%d, eg=%d, scope=%q | resolved => state_id=%v, lga_id=%v, lga_ids=%v, ward_id=%v, pu_id=%v, sen=%v, fed=%v, state_const=%v, selector_type=%q\n",
		access.PartyID,
		access.ElectionGroupID,
		access.Scope,
		geo.StateID,
		geo.LgaID,
		geo.LgaIDs,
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
	// Check what this user is allowed to see
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read filter choices from the link and keep them inside the user's area
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	//====================
	// fetch the parties stats for their agents
	//====================
	// Count total party agents assigned for this election group, party (or shared pool), and geo filter.
	totalPartyAgents, err := h.service.CountPartyAgents(r.Context(), access.ElectionGroupID, access.EffectiveDataPartyID(), geo)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to count party agents")
		return
	}

	// Count polling units with uploaded, disrupted, and INEC-mismatched results.
	summaryCounts, err := h.service.GetPartyResultUploadSummary(r.Context(), controlcenterservice.PartyResultUploadSummaryParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Geo:        geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch result upload summary")
		return
	}

	// the not uploaded counts
	notUploadedCount := max(int64(0), totalPartyAgents-summaryCounts.UploadedCount)

	//====================
	// fetch inec stats
	//====================
	// Total polling units covered by the selected election and geo filters.
	totalPollingUnits, err := h.service.CountPollingUnitsForSummary(r.Context(), *electionID, geo)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to count polling units")
		return
	}

	// Total scraped INEC results and those flagged with issues.
	inecCounts, err := h.service.GetInecUploadSummary(r.Context(), controlcenterservice.InecUploadSummaryParams{
		ElectionID: *electionID,
		Geo:        geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch INEC upload summary")
		return
	}

	// Count polling units without INEC results yet, never below zero
	inecNotUploadedCount := max(int64(0), totalPollingUnits-inecCounts.InecUploadedCount)

	h.utils.RespondSuccess(w, http.StatusOK, "Results uploaded summary fetched", map[string]interface{}{
		"total_party_agents":            totalPartyAgents,
		"uploaded_count":                summaryCounts.UploadedCount,
		"not_uploaded_count":            notUploadedCount,
		"disrupted_count":               summaryCounts.DisruptedCount,
		"inec_mismatch_count":           summaryCounts.InecMismatchCount,
		"agents_flagged_count":          summaryCounts.AgentsFlaggedCount,
		"disrupted_inec_uploaded_count": summaryCounts.DisruptedInecUploadedCount,
		"total_polling_units":           totalPollingUnits,
		"inec_uploaded_count":           inecCounts.InecUploadedCount,
		"inec_not_uploaded_count":       inecNotUploadedCount,
		"inec_flagged_count":            inecCounts.InecFlaggedCount,
	})
}

// GetFinalUploadedResults returns consensus final polling unit results for the control-center results view.
func (h *Handler) GetFinalUploadedResults(w http.ResponseWriter, r *http.Request) {
	// Check what this user is allowed to see
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, page cursor, and page size from the link
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}
	// Read the page cursor and how many results to return (default 30)
	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(30)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Filter by whether the agent result matches INEC's figure
	var matchesINEC *bool
	if raw := q.Get("matches_inec"); raw == "true" {
		v := true
		matchesINEC = &v
	} else if raw == "false" {
		v := false
		matchesINEC = &v
	}

	// Show only disputed results when flagged=true
	var resultStatus *string
	if q.Get("flagged") == "true" {
		s := "disputed"
		resultStatus = &s
	}

	// Filter by polling unit outcome (concluded or disrupted)
	var puOutcome *string
	if raw := strings.TrimSpace(q.Get("pu_outcome")); raw == "concluded" || raw == "disrupted" {
		puOutcome = &raw
	}

	var disputeCode *string
	if raw := strings.TrimSpace(q.Get("dispute_code")); raw != "" {
		disputeCode = &raw
	}

	// Keep the area filters inside the user's allowed area
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Get this page of final uploaded results
	page, err := h.service.ListFinalResults(r.Context(), controlcenterservice.ListFinalResultsParams{
		ElectionID:   *electionID,
		PartyID:      access.EffectiveDataPartyID(),
		Geo:          geo,
		MatchesINEC:  matchesINEC,
		ResultStatus: resultStatus,
		PUOutcome:    puOutcome,
		DisputeCode:  disputeCode,
		Cursor:       cursor,
		Limit:        limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch uploaded results")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Uploaded results fetched", page)
}

// GetInecUploadedResults returns INEC uploaded result sheets for the control-center results view.
func (h *Handler) GetInecUploadedResults(w http.ResponseWriter, r *http.Request) {
	// Check what this user is allowed to see
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, page cursor, and page size from the link
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}
	// Read page cursor and size
	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(30)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Filter to disputed sheets if flagged=true
	var statuses []string
	if q.Get("flagged") == "true" {
		statuses = []string{"disputed"}
	}

	// Read optional dispute code filter
	var disputeCode *string
	if raw := strings.TrimSpace(q.Get("dispute_code")); raw != "" {
		disputeCode = &raw
	}

	// Keep the area filters inside the user's allowed area
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Get this page of INEC uploaded results
	page, err := h.service.ListInecUploadedResults(r.Context(), controlcenterservice.ListInecUploadedResultsParams{
		ElectionID:  *electionID,
		PartyID:     access.EffectiveDataPartyID(),
		Geo:         geo,
		Statuses:    statuses,
		DisputeCode: disputeCode,
		Cursor:      cursor,
		Limit:       limit,
	})

	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch INEC uploaded results")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "INEC uploaded results fetched", page)
}

// GetInecNotUploadedPollingUnits returns polling units where INEC has not uploaded results yet.
func (h *Handler) GetInecNotUploadedPollingUnits(w http.ResponseWriter, r *http.Request) {
	// Check what this user is allowed to see
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, page cursor, and page size from the link
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}
	cursor := utils.ParsePositiveQueryIntPtr[int32](q, "cursor")
	limit := int32(30)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Keep the area filters inside the user's allowed area
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	page, err := h.service.ListInecNotUploadedPollingUnits(r.Context(), controlcenterservice.ListInecNotUploadedPollingUnitsParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Geo:        geo,
		Cursor:     cursor,
		Limit:      limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch polling units without INEC results")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Polling units without INEC results fetched", page)
}

// GetAgentsNotUploaded returns polling units with assigned party agents that have not uploaded results yet.
func (h *Handler) GetAgentsNotUploaded(w http.ResponseWriter, r *http.Request) {
	// Check what this user is allowed to see
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, page cursor, and page size from the link
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}
	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(30)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Keep the area filters inside the user's allowed area
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	page, err := h.service.ListAgentsNotUploaded(r.Context(), controlcenterservice.ListAgentsNotUploadedParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Geo:        geo,
		Cursor:     cursor,
		Limit:      limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch agents who have not uploaded results")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Agents without uploaded results fetched", page)
}

// GetPollingUnitResultDetails returns assigned party agents (and their uploads) plus INEC result for one polling unit.
func (h *Handler) GetPollingUnitResultDetails(w http.ResponseWriter, r *http.Request) {
	// Check which party this user belongs to
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read the election, group, and polling unit IDs from the link
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	electionGroupID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	pollingUnitID := utils.ParsePositiveQueryIntPtr[int32](q, "polling_unit_id")
	if electionID == nil || electionGroupID == nil || pollingUnitID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id, election_group_id, and polling_unit_id are required")
		return
	}

	// Check if the caller also wants INEC or final results
	includeINEC := q.Get("include_inec") == "true"
	includeFinal := q.Get("include_final") == "true"

	// Get the agents and results for this polling unit
	details, err := h.service.GetPollingUnitDetails(r.Context(), controlcenterservice.GetPollingUnitDetailsParams{
		ElectionID:      *electionID,
		ElectionGroupID: *electionGroupID,
		PartyID:         access.EffectiveDataPartyID(),
		PollingUnitID:   *pollingUnitID,
		IncludeINEC:     includeINEC,
		IncludeFinal:    includeFinal,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch polling unit details")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Polling unit details fetched", details)
}

// GetPollingUnitAgents returns assigned polling unit agents and ward supervisors for one polling unit.
func (h *Handler) GetPollingUnitAgents(w http.ResponseWriter, r *http.Request) {
	// Get the user's party info from the request context
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Read and check election_group_id and polling_unit_id from the URL
	q := r.URL.Query()
	electionGroupID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	pollingUnitID := utils.ParsePositiveQueryIntPtr[int32](q, "polling_unit_id")
	if electionGroupID == nil || pollingUnitID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id and polling_unit_id are required")
		return
	}

	// Load the agents and ward supervisors for this polling unit
	data, err := h.service.GetPUAgentsAndWardSupervisors(r.Context(), *electionGroupID, access.EffectiveDataPartyID(), *pollingUnitID)
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch polling unit agents")
		return
	}

	// Send the agents and supervisors back as JSON
	h.utils.RespondSuccessData(w, http.StatusOK, "Polling unit agents fetched", data)
}

// GetPollingUnitUpdatesFeed returns paginated live field updates and media for the control-center timeline feed.
func (h *Handler) GetPollingUnitUpdatesFeed(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionGroupID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	if electionGroupID == nil {
		if access.ElectionGroupID > 0 {
			eg := access.ElectionGroupID
			electionGroupID = &eg
		} else {
			h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
			return
		}
	}

	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(20)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	var roleType *string
	if raw := strings.TrimSpace(q.Get("role_type")); raw != "" {
		roleType = &raw
	}
	userID := utils.ParsePositiveQueryIntPtr[int64](q, "user_id")

	var hasIssues *bool
	if raw := q.Get("has_issues"); raw == "true" {
		v := true
		hasIssues = &v
	} else if raw == "false" {
		v := false
		hasIssues = &v
	}

	var hasMedia *bool
	if raw := q.Get("has_media"); raw == "true" {
		v := true
		hasMedia = &v
	} else if raw == "false" {
		v := false
		hasMedia = &v
	}

	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	page, err := h.service.ListPollingUnitUpdatesFeed(r.Context(), controlcenterservice.ListPollingUnitUpdatesFeedParams{
		ElectionGroupID: *electionGroupID,
		PartyID:         access.EffectiveDataPartyID(),
		Geo:             geo,
		RoleType:        roleType,
		UserID:          userID,
		HasIssues:       hasIssues,
		HasMedia:        hasMedia,
		Cursor:          cursor,
		Limit:           limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch live field updates")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Live field updates fetched", page)
}

// GetIncidents returns paginated polling unit incidents and summary metrics for the control-center incidents view.
func (h *Handler) GetIncidents(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionGroupID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	if electionGroupID == nil {
		if access.ElectionGroupID > 0 {
			eg := access.ElectionGroupID
			electionGroupID = &eg
		} else {
			h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
			return
		}
	}

	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(20)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	var isActive *bool
	if raw := q.Get("is_active"); raw == "true" {
		v := true
		isActive = &v
	} else if raw == "false" {
		v := false
		isActive = &v
	}

	var severity *string
	if raw := strings.TrimSpace(strings.ToLower(q.Get("severity"))); raw != "" && raw != "all" {
		severity = &raw
	}

	var issueOptionIDs []int16
	if raw := strings.TrimSpace(q.Get("issue_option_ids")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 16); err == nil && id > 0 {
				issueOptionIDs = append(issueOptionIDs, int16(id))
			}
		}
	}

	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	page, err := h.service.ListIncidents(r.Context(), controlcenterservice.ListIncidentsParams{
		ElectionGroupID: *electionGroupID,
		PartyID:         access.EffectiveDataPartyID(),
		Geo:             geo,
		IsActive:        isActive,
		Severity:        severity,
		IssueOptionIDs:  issueOptionIDs,
		Cursor:          cursor,
		Limit:           limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch incidents")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Incidents fetched", page)
}

// GetResultsUploadedPartyTotals returns aggregated party vote totals from either agent final results or INEC results.
func (h *Handler) GetResultsUploadedPartyTotals(w http.ResponseWriter, r *http.Request) {
	// Get the user's party and access info from the request
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Check that election_id is provided and valid
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Make sure source is either "agents" or "inec"
	source := strings.ToLower(strings.TrimSpace(q.Get("source")))
	if source != controlcenterservice.ResultSourceAgents && source != controlcenterservice.ResultSourceINEC {
		h.utils.RespondError(w, http.StatusBadRequest, "source must be 'agents' or 'inec'")
		return
	}

	// Default to top 5 parties unless a custom limit is given
	limit := int32(5)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Apply any location filters (state, LGA, ward, etc.) the user is allowed to see
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Fetch the total votes per party from the database
	res, err := h.service.GetResultsUploadedPartyTotals(r.Context(), controlcenterservice.PartyVoteTotalsParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Source:     source,
		Geo:        geo,
		Limit:      limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch party vote totals")
		return
	}

	// Send the party totals back as JSON
	h.utils.RespondSuccessData(w, http.StatusOK, "Party vote totals fetched", res)
}

// GetResultFiguresOverview returns pre-aggregated race overview totals and per-party won-unit counts from rollup tables.
func (h *Handler) GetResultFiguresOverview(w http.ResponseWriter, r *http.Request) {
	// Get the user's party and access info from the request
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	// Check that election_id is provided and valid
	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Default to "agents" when omitted; reject any value other than "agents" or "inec"
	source := strings.ToLower(strings.TrimSpace(q.Get("source")))
	if source == "" {
		source = controlcenterservice.ResultSourceAgents
	} else if source != controlcenterservice.ResultSourceAgents && source != controlcenterservice.ResultSourceINEC {
		h.utils.RespondError(w, http.StatusBadRequest, "source must be 'agents' or 'inec'")
		return
	}

	// Apply any location filters (state, LGA, ward, etc.) the user is allowed to see
	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Fetch pre-aggregated race overview totals from the rollup table
	res, err := h.service.GetResultFiguresOverview(r.Context(), controlcenterservice.ResultFiguresOverviewParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Source:     source,
		Geo:        geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch result figures overview")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Result figures overview fetched", res)
}

// GetCollationResultsSummary returns EC8A–EC8D progress counts for the control-center collation header cards.
func (h *Handler) GetCollationResultsSummary(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Fetch the result summary counts for this election and area.
	res, err := h.service.GetCollationResultsSummary(r.Context(), controlcenterservice.CollationResultsSummaryParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Geo:        geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation results summary")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Collation results summary fetched", res)
}

// GetCollationStateBreakdown returns per-state EC8A–EC8D upload progress for the collation overview table.
func (h *Handler) GetCollationStateBreakdown(w http.ResponseWriter, r *http.Request) {
	// Get the logged-in user's access info.
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Fetch upload progress for each state.
	items, err := h.service.GetCollationStateBreakdown(r.Context(), controlcenterservice.CollationStateBreakdownParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		Geo:        geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation state breakdown")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Collation state breakdown fetched", items)
}

// GetCollationResults returns cursor-paginated EC8B/EC8C/EC8D collation sheets for the control-center tabs.
func (h *Handler) GetCollationResults(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())

	q := r.URL.Query()
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Check that form_type is EC8B, EC8C, or EC8D.
	formType := strings.ToUpper(strings.TrimSpace(q.Get("form_type")))
	if formType != "EC8B" && formType != "EC8C" && formType != "EC8D" {
		h.utils.RespondError(w, http.StatusBadRequest, "form_type must be EC8B, EC8C, or EC8D")
		return
	}

	// Read page cursor and how many rows to return (default 20).
	cursor := utils.ParsePositiveQueryIntPtr[int64](q, "cursor")
	limit := int32(20)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Filter by status if a valid one was sent.
	var status *string
	if raw := strings.TrimSpace(q.Get("status")); raw == "submitted" || raw == "disputed" {
		status = &raw
	}

	// Filter by whether it matches the agent result.
	var matchesAgent *bool
	if raw := q.Get("matches_agent"); raw == "true" {
		v := true
		matchesAgent = &v
	} else if raw == "false" {
		v := false
		matchesAgent = &v
	}

	// Filter by whether it matches the INEC result.
	var matchesINEC *bool
	if raw := q.Get("matches_inec"); raw == "true" {
		v := true
		matchesINEC = &v
	} else if raw == "false" {
		v := false
		matchesINEC = &v
	}

	// Get the area filters the user is allowed to see.
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Fetch the list of collation results.
	page, err := h.service.ListCollationResults(r.Context(), controlcenterservice.ListCollationResultsParams{
		ElectionID:   *electionID,
		PartyID:      access.EffectiveDataPartyID(),
		FormType:     formType,
		Geo:          geo,
		Status:       status,
		MatchesAgent: matchesAgent,
		MatchesINEC:  matchesINEC,
		Cursor:       cursor,
		Limit:        limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation results")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Collation results fetched", page)
}

// GetCollationRollupComparison returns pre-aggregated agent and INEC rollups for a single EC8B/EC8C/EC8D scope
// so the collation preview dialog can compare them side-by-side against the uploaded sheet.
func (h *Handler) GetCollationRollupComparison(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())
	q := r.URL.Query()

	// Read the election ID
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Read the form type (EC8B, EC8C, or EC8D)
	formType := strings.ToUpper(strings.TrimSpace(q.Get("form_type")))
	if formType != "EC8B" && formType != "EC8C" && formType != "EC8D" {
		h.utils.RespondError(w, http.StatusBadRequest, "form_type must be EC8B, EC8C, or EC8D")
		return
	}

	// Read the ward, LGA, or state ID
	scopeID := utils.ParsePositiveQueryIntPtr[int32](q, "scope_id")
	if scopeID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "scope_id is required")
		return
	}

	// Load saved agent and INEC totals to compare
	result, err := h.service.GetCollationRollupComparison(r.Context(), controlcenterservice.CollationRollupComparisonParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		FormType:   formType,
		ScopeID:    *scopeID,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch collation rollup comparison")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Collation rollup comparison fetched", result)
}

// GetCollationAreasNotUploaded returns cursor-paginated wards, LGAs, or states without an uploaded collation sheet.
func (h *Handler) GetCollationAreasNotUploaded(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())
	q := r.URL.Query()

	// Read the election ID
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Read the form type (EC8B, EC8C, or EC8D)
	formType := strings.ToUpper(strings.TrimSpace(q.Get("form_type")))
	if formType != "EC8B" && formType != "EC8C" && formType != "EC8D" {
		h.utils.RespondError(w, http.StatusBadRequest, "form_type must be EC8B, EC8C, or EC8D")
		return
	}

	// Read page cursor and size
	cursor := utils.ParsePositiveQueryIntPtr[int32](q, "cursor")
	limit := int32(30)
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "limit"); l != nil {
		limit = *l
	}

	// Apply the user's area filters
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Find areas that have not uploaded yet
	page, err := h.service.ListCollationAreasNotUploaded(r.Context(), controlcenterservice.ListCollationAreasNotUploadedParams{
		ElectionID: *electionID,
		PartyID:    access.EffectiveDataPartyID(),
		FormType:   formType,
		Geo:        geo,
		Cursor:     cursor,
		Limit:      limit,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch areas not uploaded")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Areas not uploaded fetched", page)
}

// GetCollationSupervisors returns assigned supervisors (and next-tier escalation supervisors) for a ward, LGA, or state.
func (h *Handler) GetCollationSupervisors(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())
	q := r.URL.Query()

	// Read the election group ID
	electionGroupID := utils.ParsePositiveQueryIntPtr[int32](q, "election_group_id")
	if electionGroupID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_group_id is required")
		return
	}

	// Read the form type (EC8B, EC8C, or EC8D)
	formType := strings.ToUpper(strings.TrimSpace(q.Get("form_type")))
	if formType != "EC8B" && formType != "EC8C" && formType != "EC8D" {
		h.utils.RespondError(w, http.StatusBadRequest, "form_type must be EC8B, EC8C, or EC8D")
		return
	}

	// Read the ward, LGA, or state ID
	scopeID := utils.ParsePositiveQueryIntPtr[int32](q, "scope_id")
	if scopeID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "scope_id is required")
		return
	}

	// Read optional state and LGA IDs
	var stateID int16
	if s := utils.ParsePositiveQueryIntPtr[int16](q, "state_id"); s != nil {
		stateID = *s
	}
	var lgaID int32
	if l := utils.ParsePositiveQueryIntPtr[int32](q, "lga_id"); l != nil {
		lgaID = *l
	}

	// Load the supervisors for this area
	data, err := h.service.GetCollationSupervisors(r.Context(), controlcenterservice.CollationSupervisorsParams{
		ElectionGroupID: *electionGroupID,
		PartyID:         access.EffectiveDataPartyID(),
		FormType:        formType,
		ScopeID:         *scopeID,
		StateID:         stateID,
		LgaID:           lgaID,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch supervisors")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Supervisors fetched", data)
}

// GetFlaggedSummary returns pre-aggregated flagged counts and per-code breakdown from rollup tables.
func (h *Handler) GetFlaggedSummary(w http.ResponseWriter, r *http.Request) {
	access, _ := apimiddleware.GetControlCenterAccessFromContext(r.Context())
	q := r.URL.Query()

	// Read the election ID
	electionID := utils.ParsePositiveQueryIntPtr[int32](q, "election_id")
	if electionID == nil {
		h.utils.RespondError(w, http.StatusBadRequest, "election_id is required")
		return
	}

	// Read source (inec or agent)
	source := strings.ToLower(strings.TrimSpace(q.Get("source")))
	if source == "" {
		source = "inec"
	}
	if source != "inec" && source != "agent" {
		h.utils.RespondError(w, http.StatusBadRequest, "source must be inec or agent")
		return
	}

	// Apply the user's area filters
	geo := h.resolveScopedFilters(r.Context(), access, q)

	// Load flagged counts from the service
	res, err := h.service.GetFlaggedSummary(r.Context(), controlcenterservice.FlaggedSummaryParams{
		ElectionGroupID: access.ElectionGroupID,
		ElectionID:      *electionID,
		PartyID:         access.EffectiveDataPartyID(),
		Source:          source,
		Geo:             geo,
	})
	if err != nil {
		h.utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch flagged summary")
		return
	}

	h.utils.RespondSuccessData(w, http.StatusOK, "Flagged summary fetched", res)
}
