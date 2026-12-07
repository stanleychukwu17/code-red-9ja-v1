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
