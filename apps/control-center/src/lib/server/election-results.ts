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

      const response = await apiFetch(
        API_URL.resultsUploadedSummary(data.partyId, params),
      );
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
};

export const getInecUploadedResults = createServerFn({ method: "GET" })
  .inputValidator((data: InecUploadedResultsInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = buildOperationalQueryParams(data, {
        election_id: data.electionId,
      });

      const response = await apiFetch(
        API_URL.resultsUploadedInec(data.partyId, params),
      );
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch INEC uploaded results: " + (error as Error).message,
      };
    }
  });

