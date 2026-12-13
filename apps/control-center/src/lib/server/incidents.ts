import { createServerFn } from "@tanstack/react-start";
import { API_URL } from "#/lib/config";
import { apiFetch } from "./fetch";
import { buildOperationalQueryParams, type OperationalQueryInput } from "./query-params";

type IncidentsInput = OperationalQueryInput & {
  partyId: number;
  electionGroupId?: number;
  isActive?: boolean;
  severity?: string;
  issueOptionIds?: number[];
  cursor?: number;
  limit?: number;
};

export const getControlCenterIncidents = createServerFn({ method: "GET" })
  .inputValidator((data: IncidentsInput) => data)
  .handler(async ({ data }) => {
    try {
      const queryParams = buildOperationalQueryParams(data);
      if (data.electionGroupId) queryParams.set("election_group_id", String(data.electionGroupId));
      if (data.isActive !== undefined) queryParams.set("is_active", String(data.isActive));
      if (data.severity) queryParams.set("severity", data.severity);
      if (data.issueOptionIds && data.issueOptionIds.length > 0) {
        queryParams.set("issue_option_ids", data.issueOptionIds.join(","));
      }
      if (data.cursor) queryParams.set("cursor", String(data.cursor));
      if (data.limit) queryParams.set("limit", String(data.limit));

      const url = API_URL.controlCenterIncidents(data.partyId, queryParams);
      const res = await apiFetch(url, { method: "GET" });

      if (!res.ok) {
        const errorData = await res.json().catch(() => ({}));
        throw new Error(errorData.message || "Failed to fetch incidents");
      }

      return await res.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch incidents: " + (error as Error).message,
      };
    }
  });
