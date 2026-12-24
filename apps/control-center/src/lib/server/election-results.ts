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
  puOutcome?: "concluded" | "disrupted";
  cursor?: number;
  limit?: number;
};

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

export const getFinalUploadedResults = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedList, data, "Failed to fetch final uploaded results"));

export const getInecUploadedResults = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedInec, data, "Failed to fetch INEC uploaded results"));

export const getInecNotUploadedPollingUnits = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(({ data }) => fetchInecResultsEndpoint(API_URL.resultsUploadedInecNotUploaded, data, "Failed to fetch polling units without INEC results"));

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
  status?: "submitted" | "ai_verified" | "disputed";
  matchesAgent?: boolean;
  matchesInec?: boolean;
  cursor?: number;
  limit?: number;
};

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
      return {
        success: false,
        message: "Failed to fetch collation results: " + (error as Error).message,
      };
    }
  });

