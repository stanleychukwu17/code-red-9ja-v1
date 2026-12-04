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

export type SimulationJobStatus = {
  job_id: string;
  election_group_id: number;
  party_id: number;
  status: "queued" | "running" | "completed" | "failed";
  phase?: string;
  total_units: number;
  updates_planned: number;
  updates_created: number;
  media_attached: number;
  issues_opened: number;
  issues_resolved: number;
  agents_simulated: number;
  supervisors_simulated: number;
  agent_good_count: number;
  agent_abandoned_count: number;
  agent_rescued_count: number;
  supervisor_good_count: number;
  supervisor_incident_count: number;
  reset_deleted_updates: number;
  duration_ms: number;
  error?: string;
  started_at?: string;
  updated_at: string;
  completed_at?: string;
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
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: SimulationStatsResponse; message?: string }>(API_URL.simulation.stats, {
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

export const getSimulationJobStatus = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: SimulationJobStatus | null; message?: string }>(
        API_URL.simulation.jobStatus(data.election_group_id, data.party_id),
        { method: "GET" },
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to load simulation job status",
      };
    }
  });

export const runFullDayDemoSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
      disruption_rate_pct: number;
      rescued_share_pct: number;
      supervisor_incident_pct: number;
      reset_before_run?: boolean;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{ success: boolean; data?: SimulationJobStatus; message?: string }>(API_URL.simulation.runDemo, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to queue full-day demo simulation",
      };
    }
  });

export const resetUpdatesSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      party_id: number;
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
