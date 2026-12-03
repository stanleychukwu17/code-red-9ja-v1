import { createServerFn } from "@tanstack/react-start";
import { API_URL } from "../config";
import { apiFetchJson } from "./fetch";

export type ResolvedMediaFolderSummary = {
  folder_id: number;
  r2_prefix: string;
  scenario_slug: string;
  zone_slug: string;
  media_type: string;
  asset_count: number;
};

export type SimulationStatsResponse = {
  assigned_agents: number;
  assigned_supervisors: number;
  simulated_units: number;
  existing_updates: number;
  script_counts: Record<string, number>;
  total_media_assets: number;
  media_folders: ResolvedMediaFolderSummary[];
};

export type RunFullDayDemoResponse = {
  agents_simulated: number;
  supervisors_simulated: number;
  agent_good_count: number;
  agent_abandoned_count: number;
  agent_rescued_count: number;
  supervisor_good_count: number;
  supervisor_incident_count: number;
  updates_created: number;
  media_attached: number;
  issues_opened: number;
  issues_resolved: number;
  reset_deleted_updates: number;
  duration_ms: number;
};

export type ResetUpdatesResponse = {
  deleted_issues: number;
  deleted_updates: number;
  deleted_runs: number;
  duration_ms: number;
};

export const getSimulationStats = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
      state_ids?: number[];
      media_root_prefix?: string;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{
        success: boolean;
        data?: SimulationStatsResponse;
        message?: string;
      }>(API_URL.simulation.stats, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to load simulation scope stats",
      };
    }
  });

export const runFullDayDemoSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
      state_ids?: number[];
      max_per_state?: number;
      include_agents: boolean;
      include_supervisors: boolean;
      disruption_rate_pct: number;
      rescued_share_pct: number;
      supervisor_incident_pct: number;
      media_root_prefix?: string;
      clock_mode?: "today" | "election_date";
      reset_before_run?: boolean;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{
        success: boolean;
        data?: RunFullDayDemoResponse;
        message?: string;
      }>(API_URL.simulation.runDemo, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to run full-day demo simulation",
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
