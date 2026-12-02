import { createServerFn } from "@tanstack/react-start";
import { API_URL } from "../config";
import { apiFetchJson } from "./fetch";

export type RunUpdatesWaveResponse = {
  wave: string;
  target_agents: number;
  target_supervisors: number;
  updates_created: number;
  media_attached: number;
  issues_created: number;
  emergencies_created: number;
  duration_ms: number;
};

export type ResetUpdatesResponse = {
  deleted_issues: number;
  deleted_updates: number;
  duration_ms: number;
};

export const runUpdatesSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
      state_ids?: number[];
      max_per_state?: number;
      limit?: number;
      wave: string;
      include_agents?: boolean;
      include_supervisors?: boolean;
      issue_rate: number;
      emergency_rate: number;
      media_attach_rate: number;
      media_root_prefix?: string;
      simulated_time?: string;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: RunUpdatesWaveResponse; message?: string }>(API_URL.simulation.runUpdates, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to run simulation wave",
      };
    }
  });

export const resetUpdatesSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
      state_ids?: number[];
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: ResetUpdatesResponse; message?: string }>(API_URL.simulation.resetUpdates, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to reset simulated updates",
      };
    }
  });

export type SeedApprovedPartyAgentsResponse = {
  party_id: number;
  election_group_id: number;
  state_ids: number[];
  agents_assigned: number;
  supervisors_assigned: number;
  target_count: number;
};

export const seedApprovedPartyAgents = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      party_id: number;
      state_ids?: number[];
      count?: number;
      election_group_id?: number;
      only_unassigned_pus?: boolean;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: SeedApprovedPartyAgentsResponse; message?: string }>(API_URL.seed.approvedPartyAgents, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to seed approved party agents",
      };
    }
  });
