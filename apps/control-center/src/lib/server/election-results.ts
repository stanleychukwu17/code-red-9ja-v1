import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "../config";
import { buildOperationalQueryParams, type OperationalQueryInput } from "./query-params";

type ResultsUploadedSummaryInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  officeId?: number;
  resultType?: string;
};

// Get total counts of uploaded results.
export const getResultsUploadedSummary = createServerFn({ method: "GET" })
  .inputValidator((data: ResultsUploadedSummaryInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        office_id: data.officeId,
        result_type: data.resultType,
      });

      const response = await apiFetch(API_URL.resultsUploadedSummary(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch results uploaded summary: " + (error as Error).message,
      };
    }
  });

type InecUploadedResultsInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  matchesInec?: boolean;
  flagged?: boolean;
  disputeCode?: string;
  puOutcome?: "concluded" | "disrupted";
  cursor?: number;
  limit?: number;
};

// Helper that calls a results list endpoint with the shared filters.
async function fetchInecResultsEndpoint(
  buildUrl: (partyId: number, params: URLSearchParams) => string,
  data: InecUploadedResultsInput,
  errorPrefix: string,
) {
  try {
    const params = buildOperationalQueryParams(data, {
      election_id: data.electionId,
      matches_inec: data.matchesInec,
      flagged: data.flagged,
      dispute_code: data.disputeCode,
      pu_outcome: data.puOutcome,
      cursor: data.cursor,
      limit: data.limit,
    });

    const response = await apiFetch(buildUrl(data.partyId, params));
    return response.json();
  } catch (error) {
    return {
      success: false,
      message: `${errorPrefix}: ${(error as Error).message}`,
    };
  }
}

// Get the list of final uploaded results.
export const getFinalUploadedResults = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedList, data, "Failed to fetch final uploaded results"));

// Get the list of results uploaded by INEC.
export const getInecUploadedResults = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedInec, data, "Failed to fetch INEC uploaded results"));

// Get polling units that do not have INEC results yet.
export const getInecNotUploadedPollingUnits = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedInecNotUploaded, data, "Failed to fetch polling units without INEC results"));

// Get polling units where agents have not uploaded results yet.
export const getAgentsNotUploadedPollingUnits = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedAgentsNotUploaded, data, "Failed to fetch agents who have not uploaded results"));

type PollingUnitResultDetailsInput = {
  partyId: number;
  electionId: number;
  electionGroupId: number;
  pollingUnitId: number;
  includeInec?: boolean;
  includeFinal?: boolean;
};
// Get full result details for one polling unit.
export const getPollingUnitResultDetails = createServerFn({ method: "GET" })
  .inputValidator((data: PollingUnitResultDetailsInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({
        election_id: String(data.electionId),
        election_group_id: String(data.electionGroupId),
        polling_unit_id: String(data.pollingUnitId),
      });
      if (data.includeInec) params.set("include_inec", "true");
      if (data.includeFinal) params.set("include_final", "true");
      const response = await apiFetch(API_URL.resultsUploadedPUDetails(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch polling unit details: " + (error as Error).message,
      };
    }
  });

type ResultsUploadedPartyTotalsInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  source: "agents" | "inec";
  limit?: number;
};

// Get total votes for each party.
export const getResultsUploadedPartyTotals = createServerFn({ method: "GET" })
  .inputValidator((data: ResultsUploadedPartyTotalsInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        source: data.source,
        limit: data.limit,
      });

      const response = await apiFetch(API_URL.resultsUploadedPartyTotals(data.partyId, params));
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch party vote totals: " + (error as Error).message };
    }
  });

type ResultFiguresOverviewInput = OperationalQueryInput & {
  partyId: number;
  electionId: number;
  source?: "agents" | "inec";
};

// Get the main vote and turnout numbers for the selected area.
export const getResultFiguresOverview = createServerFn({ method: "GET" })
  .inputValidator((data: ResultFiguresOverviewInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        source: data.source ?? "agents",
      });

      const response = await apiFetch(API_URL.resultFiguresOverview(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch result figures overview: " + (error as Error).message,
      };
    }
  });

// Old endpoint kept around so pages do not get a 404.
export const getScopedElectionResult = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      electionId: number;
      stateId?: number;
      senatorialDistrictId?: number;
      federalConstituencyId?: number;
      lgaId?: number;
      stateConstituencyId?: number;
      wardId?: number;
      pollingUnitId?: number;
    }) => data,
  )
  .handler(async () => {
    // Deprecated / under active redesign: Return clean empty result payload to avoid 404 errors
    return {
      success: true,
      data: {
        final_result: null,
      },
    };
  });

// Get result counts broken down by smaller areas.
export const getElectoralUnitsBreakdown = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      electionId: number;
      stateId?: number;
      senatorialDistrictId?: number;
      federalConstituencyId?: number;
      stateConstituencyId?: number;
      lgaId?: number;
      wardId?: number;
      pollingUnitId?: number;
      unitType?: string;
      limit?: number;
      cursor?: string;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        polling_unit_id: data.pollingUnitId,
        unit_type: data.unitType,
        limit: data.limit,
        cursor: data.cursor,
      });

      const response = await apiFetch(API_URL.electionResultsBreakdown(params));
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch electoral units breakdown: " + (error as Error).message };
    }
  });

type CollationResultsSummaryInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
};

// Get upload counts for each collation level (EC8A–EC8D).
export const getCollationResultsSummary = createServerFn({ method: "GET" })
  .inputValidator((data: CollationResultsSummaryInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
      });

      const response = await apiFetch(API_URL.collationResultsSummary(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch collation results summary: " + (error as Error).message,
      };
    }
  });

// Get collation upload progress for each state.
export const getCollationStateBreakdown = createServerFn({ method: "GET" })
  .inputValidator((data: CollationResultsSummaryInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
      });

      const response = await apiFetch(API_URL.collationStateBreakdown(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch collation state breakdown: " + (error as Error).message,
      };
    }
  });

type CollationResultsListInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  formType: "EC8B" | "EC8C" | "EC8D";
  status?: "submitted" | "disputed";
  matchesAgent?: boolean;
  matchesInec?: boolean;
  cursor?: number;
  limit?: number;
};

// Get the list of uploaded collation forms (EC8B, EC8C, or EC8D).
export const getCollationResults = createServerFn({ method: "GET" })
  .inputValidator((data: CollationResultsListInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        form_type: data.formType,
        status: data.status,
        matches_agent: data.matchesAgent,
        matches_inec: data.matchesInec,
        cursor: data.cursor,
        limit: data.limit,
      });

      const response = await apiFetch(API_URL.collationResultsList(data.partyId, params));
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch collation results: " + (error as Error).message };
    }
  });

export type CollationRollupPartyVote = {
  party_short_name: string;
  vote_count: number;
};

export type CollationRollupSnapshot = {
  uploaded_count: number;
  registered_voters: number;
  accredited_voters: number;
  votes_cast: number;
  valid_votes: number;
  rejected_votes: number;
  party_votes: CollationRollupPartyVote[];
};

export type CollationRollupComparisonData = {
  scope_type: "ward" | "lga" | "state";
  scope_id: number;
  agent: CollationRollupSnapshot | null;
  inec: CollationRollupSnapshot | null;
};

// Get pre-aggregated agent and INEC rollups for a single EC8B/EC8C/EC8D scope.
export const getCollationRollupComparison = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      partyId: number;
      electionGroupId: number;
      electionId: number;
      formType: "EC8B" | "EC8C" | "EC8D";
      scopeId: number;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({
        election_group_id: String(data.electionGroupId),
        election_id: String(data.electionId),
        form_type: data.formType,
        scope_id: String(data.scopeId),
      });

      const response = await apiFetch(API_URL.collationRollupComparison(data.partyId, params));
      return response.json() as Promise<{ success?: boolean; message?: string; data?: CollationRollupComparisonData }>;
    } catch (error) {
      return { success: false, message: "Failed to fetch collation rollup comparison: " + (error as Error).message };
    }
  });

export type FlagCodeSummaryItem = {
  flag_category: "dispute" | "inec_mismatch" | "disruption";
  flag_code: string;
  pu_count: number;
  lost_pu_count: number;
  won_pu_count: number;
};

export type FlaggedSummaryData = {
  source: "inec" | "agent";
  scope_type: string;
  uploaded_count: number;
  flagged_count: number;
  over_voting_count: number;
  party_outcomes_ready: boolean;
  codes: FlagCodeSummaryItem[];
};

type FlaggedSummaryInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  source: "inec" | "agent";
};

// Get pre-aggregated flagged counts and per-code breakdown from rollup tables.
export const getFlaggedSummary = createServerFn({ method: "GET" })
  .inputValidator((data: FlaggedSummaryInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        source: data.source,
      });

      const response = await apiFetch(API_URL.resultsUploadedFlaggedSummary(data.partyId, params));
      return response.json() as Promise<{ success?: boolean; message?: string; data?: FlaggedSummaryData }>;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch flagged summary: " + (error as Error).message,
      };
    }
  });

export type CollationAreaNotUploadedRow = {
  scope_id: number;
  state_id?: number;
  lga_id?: number;
  unit_name: string;
  state_name: string;
  lga_name: string;
  total_pus: number;
  agent_ec8a_uploaded: number;
  inec_ec8a_uploaded: number;
};

type CollationAreasNotUploadedInput = OperationalQueryInput & {
  partyId: number;
  electionId?: number;
  formType: "EC8B" | "EC8C" | "EC8D";
  cursor?: number;
  limit?: number;
};

// Get paginated wards, LGAs, or states that have not uploaded a collation sheet yet.
export const getCollationAreasNotUploaded = createServerFn({ method: "GET" })
  .inputValidator((data: CollationAreasNotUploadedInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
        form_type: data.formType,
        cursor: data.cursor,
        limit: data.limit,
      });

      const response = await apiFetch(API_URL.collationAreasNotUploaded(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch areas not uploaded: " + (error as Error).message,
      };
    }
  });

type CollationSupervisorsInput = {
  partyId: number;
  electionGroupId: number;
  formType: "EC8B" | "EC8C" | "EC8D";
  scopeId: number;
  stateId?: number;
  lgaId?: number;
};

// Get assigned supervisors (and next-tier escalation supervisors) for a ward, LGA, or state.
export const getCollationSupervisors = createServerFn({ method: "GET" })
  .inputValidator((data: CollationSupervisorsInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({
        election_group_id: String(data.electionGroupId),
        form_type: data.formType,
        scope_id: String(data.scopeId),
      });
      if (data.stateId) params.set("state_id", String(data.stateId));
      if (data.lgaId) params.set("lga_id", String(data.lgaId));

      const response = await apiFetch(API_URL.collationSupervisors(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch supervisors: " + (error as Error).message,
      };
    }
  });

