import { createServerFn } from "@tanstack/react-start";
import { API_URL } from "#/lib/config";
import { apiFetch } from "./fetch";

export type AgentPerformanceItem = {
  id: number;
  user_id: number;
  party_id?: number;
  election_group_id?: number;
  state_id?: number;
  lga_id?: number;
  ward_id?: number;
  polling_unit_id?: number;
  user_name: string;
  avatar_url?: string;
  role_type: string;
  readiness_pct: number;
  arrived_at?: string;
  election_started_at?: string;
  election_ended_at?: string;
  updates_given: number;
  reports_given: number;
  results_uploaded: string;
  earnings_kobo: number;
  earnings_formatted: string;
  completion_status: boolean;
  requested_payout: boolean;
  paid: boolean;
  state_name: string;
  lga_name?: string;
  ward_name?: string;
  polling_unit_name?: string;
  polling_unit_code?: string;
  agents_at_post?: string;
  pu_coverage?: string;
  pu_agent_coverage?: string;
  avg_arrival_time?: string;
  election_started_in?: string;
  election_ended_in?: string;
  reported_pus?: number;
};

export const getAgentPerformanceStats = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
            roleType: "polling_agent" | "ward_supervisor" | "lga_supervisor" | "state_supervisor";
            partyId?: number;
            electionGroupId?: number;
            electionId?: number;
            stateId?: number;
            lgaId?: number;
            wardId?: number;
            search?: string;
            limit?: number;
            cursor?: string;
          }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.roleType) params.append("role_type", data.roleType);
      if (data?.partyId) params.append("party_id", String(data.partyId));
      if (data?.electionGroupId) params.append("election_group_id", String(data.electionGroupId));
      if (data?.electionId) params.append("election_id", String(data.electionId));
      if (data?.stateId) params.append("state_id", String(data.stateId));
      if (data?.lgaId) params.append("lga_id", String(data.lgaId));
      if (data?.wardId) params.append("ward_id", String(data.wardId));
      if (data?.search) params.append("search", data.search);
      if (data?.limit) params.append("limit", String(data.limit));
      if (data?.cursor) params.append("cursor", data.cursor);

      const response = await apiFetch(API_URL.agentPerformance(params));
      const resData = await response.json();
      if (!response.ok) {
        console.error("agent-performance error:", resData);
        return { success: false, data: [] };
      }
      return resData;
    } catch (error) {
      return { success: false, data: [] };
    }
  });

type ControlCenterPUAgentsInput = {
  partyId: number;
  electionGroupId: number;
  pollingUnitId: number;
};

export const getControlCenterPUAgents = createServerFn({ method: "GET" })
  .inputValidator((data: ControlCenterPUAgentsInput) => data)
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({
        election_group_id: String(data.electionGroupId),
        polling_unit_id: String(data.pollingUnitId),
      });
      const response = await apiFetch(API_URL.controlCenterPUAgents(data.partyId, params));
      return response.json();
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch polling unit agents: " + (error as Error).message,
      };
    }
  });
