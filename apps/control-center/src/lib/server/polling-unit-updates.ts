import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "#/lib/config";
import { buildOperationalQueryParams, type OperationalQueryInput } from "./query-params";

type NewsLeadInput = OperationalQueryInput & {
  partyId: number;
  stateAssemblyConstituencyId?: number;
};

export const getLiveFieldNewsLead = createServerFn({ method: "GET" })
  .inputValidator((data: NewsLeadInput) => data)
  .handler(async ({ data }) => {
    try {
      const queryParams = buildOperationalQueryParams({
        ...data,
        stateConstituencyId: data.stateConstituencyId ?? data.stateAssemblyConstituencyId,
      });

      const url = API_URL.pollingUnitUpdatesNewsLead(data.partyId, queryParams);
      const res = await apiFetch(url, { method: "GET" });

      if (!res.ok) {
        const errorData = await res.json().catch(() => ({}));
        throw new Error(errorData.message || "Failed to fetch news lead");
      }

      return await res.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch news lead: " + (error as Error).message,
      };
    }
  });

type UpdatesFeedInput = OperationalQueryInput & {
  partyId: number;
  electionGroupId?: number;
  roleType?: string;
  userId?: number;
  hasIssues?: boolean;
  hasMedia?: boolean;
  cursor?: number;
  limit?: number;
};

export const getPollingUnitUpdatesFeed = createServerFn({ method: "GET" })
  .inputValidator((data: UpdatesFeedInput) => data)
  .handler(async ({ data }) => {
    try {
      const queryParams = buildOperationalQueryParams(data);
      if (data.electionGroupId) queryParams.set("election_group_id", String(data.electionGroupId));
      if (data.roleType) queryParams.set("role_type", data.roleType);
      if (data.userId) queryParams.set("user_id", String(data.userId));
      if (data.hasIssues !== undefined) queryParams.set("has_issues", String(data.hasIssues));
      if (data.hasMedia !== undefined) queryParams.set("has_media", String(data.hasMedia));
      if (data.cursor) queryParams.set("cursor", String(data.cursor));
      if (data.limit) queryParams.set("limit", String(data.limit));

      const url = API_URL.pollingUnitUpdatesFeed(data.partyId, queryParams);
      const res = await apiFetch(url, { method: "GET" });

      if (!res.ok) {
        const errorData = await res.json().catch(() => ({}));
        throw new Error(errorData.message || "Failed to fetch live field updates");
      }

      return await res.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch live field updates: " + (error as Error).message,
      };
    }
  });
