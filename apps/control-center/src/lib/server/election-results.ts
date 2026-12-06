import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "../config";

type PaginationInput = {
  limit?: number;
  cursor?: string;
};

export const getStatesWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsStates(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch states with results: " + (error as Error).message };
    }
  });

export const getSenatorialDistrictsWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number; stateId: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      params.append("state_id", String(data.stateId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsSenatorialDistricts(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch senatorial districts with results: " + (error as Error).message };
    }
  });

export const getFederalConstituenciesWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number; senatorialDistrictId: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      params.append("senatorial_district_id", String(data.senatorialDistrictId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsFederalConstituencies(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch federal constituencies with results: " + (error as Error).message };
    }
  });

export const getStateConstituenciesWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data: {
        electionId: number;
        stateId?: number;
        federalConstituencyId?: number;
        senatorialDistrictId?: number;
        lgaId?: number;
      } & PaginationInput,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      if (data.stateId) params.append("state_id", String(data.stateId));
      if (data.federalConstituencyId)
        params.append("federal_constituency_id", String(data.federalConstituencyId));
      if (data.senatorialDistrictId)
        params.append("senatorial_district_id", String(data.senatorialDistrictId));
      if (data.lgaId) params.append("lga_id", String(data.lgaId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsStateConstituencies(params),
      );
      return response.json();
    } catch (error) {
      return {
        success: false,
        message:
          "Failed to fetch state constituencies with results: " +
          (error as Error).message,
      };
    }
  });

export const getLGAsWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number; federalConstituencyId: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      params.append("federal_constituency_id", String(data.federalConstituencyId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsLGAs(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch LGAs with results: " + (error as Error).message };
    }
  });

export const getWardsWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number; lgaId?: number; stateAssemblyConstituencyId?: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      if (data.lgaId) params.append("lga_id", String(data.lgaId));
      if (data.stateAssemblyConstituencyId) params.append("state_assembly_constituency_id", String(data.stateAssemblyConstituencyId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsWards(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch wards with results: " + (error as Error).message };
    }
  });

export const getPollingUnitsWithResults = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { electionId: number; wardId: number } & PaginationInput) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      params.append("ward_id", String(data.wardId));
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));
      const response = await apiFetch(
        API_URL.electionResultsPollingUnits(params),
      );
      return response.json();
    } catch (error) {
      return { success: false, message: "Failed to fetch polling units with results: " + (error as Error).message };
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
      const params = new URLSearchParams();
      params.append("election_id", String(data.electionId));
      if (data.pollingUnitId)
        params.append("polling_unit_id", String(data.pollingUnitId));
      if (data.stateId) params.append("state_id", String(data.stateId));
      if (data.senatorialDistrictId)
        params.append("senatorial_district_id", String(data.senatorialDistrictId));
      if (data.federalConstituencyId)
        params.append("federal_constituency_id", String(data.federalConstituencyId));
      if (data.stateConstituencyId)
        params.append("state_constituency_id", String(data.stateConstituencyId));
      if (data.lgaId) params.append("lga_id", String(data.lgaId));
      if (data.wardId) params.append("ward_id", String(data.wardId));
      if (data.unitType) params.append("unit_type", data.unitType);
      if (data.limit) params.append("limit", String(data.limit));
      if (data.cursor) params.append("cursor", String(data.cursor));

      const response = await apiFetch(
        API_URL.electionResultsBreakdown(params),
      );
      return response.json();
    } catch (error) {
      return {
        success: false,
        message:
          "Failed to fetch electoral units breakdown: " + (error as Error).message,
      };
    }
  });

type ResultsUploadedSummaryInput = {
  partyId: number;
  electionGroupId?: number;
  electionId?: number;
  officeId?: number;
  resultType?: string;
  stateId?: number;
  selectorType?: string;
  senatorialDistrictId?: number;
  federalConstituencyId?: number;
  stateConstituencyId?: number;
  lgaId?: number;
  wardId?: number;
  pollingUnitId?: number;
};

export const getResultsUploadedSummary = createServerFn({ method: "GET" })
  .inputValidator((data: ResultsUploadedSummaryInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data.electionGroupId) params.append("election_group_id", String(data.electionGroupId));
      if (data.electionId) params.append("election_id", String(data.electionId));
      if (data.officeId) params.append("office_id", String(data.officeId));
      if (data.resultType) params.append("result_type", data.resultType);
      if (data.stateId) params.append("state_id", String(data.stateId));
      if (data.selectorType) params.append("selector_type", data.selectorType);
      if (data.senatorialDistrictId)
        params.append("senatorial_district_id", String(data.senatorialDistrictId));
      if (data.federalConstituencyId)
        params.append("federal_constituency_id", String(data.federalConstituencyId));
      if (data.stateConstituencyId)
        params.append("state_constituency_id", String(data.stateConstituencyId));
      if (data.lgaId) params.append("lga_id", String(data.lgaId));
      if (data.wardId) params.append("ward_id", String(data.wardId));
      if (data.pollingUnitId) params.append("polling_unit_id", String(data.pollingUnitId));

      const response = await apiFetch(
        API_URL.resultsUploadedSummary(data.partyId, params),
      );
      return response.json();
    } catch (error) {
      return {
        success: false,
        message:
          "Failed to fetch results uploaded summary: " + (error as Error).message,
      };
    }
  });

