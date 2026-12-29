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
  queued?: boolean;
  message?: string;
  party_id?: number;
  election_group_id?: number;
  state_ids?: number[];
  agents_assigned?: number;
  supervisors_assigned?: number;
  target_count?: number;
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

export type ResultsSimulationStatsResponse = {
  assigned_agents: number;
  existing_agent_results: number;
  existing_final_results: number;
  existing_inec_results: number;
  results_images_count: number;
  results_videos_count: number;
};

export type ResultsSimulationMixPercentages = {
  clean_match_pct: number;
  inec_mismatch_pct: number;
  agent_flagged_pct: number;
  inec_flagged_pct: number;
  over_voting_pct: number;
  cancelled_pct: number;
  inec_missing_pct: number;
  agent_missing_pct: number;
};

export type RunResultsSimulationResponse = {
  queued?: boolean;
  message?: string;
  total_units_processed?: number;
  clean_match_count?: number;
  inec_mismatch_count?: number;
  agent_flagged_count?: number;
  inec_flagged_count?: number;
  over_voting_count?: number;
  cancelled_count?: number;
  inec_missing_count?: number;
  agent_missing_count?: number;
  states_with_25_pct?: number;
  lgas_with_25_pct?: number;
  winning_party_short_name?: string;
  duration_ms?: number;
};

export type ResetResultsSimulationResponse = {
  queued?: boolean;
  message?: string;
  deleted_agent_results?: number;
  deleted_final_results?: number;
  deleted_inec_results?: number;
  deleted_collation_results?: number;
  deleted_dirty_queue?: number;
  deleted_grabber_logs?: number;
};

export type RebuildRollupsResponse = {
  queued?: boolean;
  message?: string;
  election_id?: number;
  party_id?: number;
  duration_ms?: number;
};

export type ResetAgentsResponse = {
  deleted_assignments: number;
  deleted_ward_supervisors: number;
  deleted_lga_supervisors: number;
  deleted_state_supervisors: number;
  duration_ms: number;
};

export type TruncateAllResultsResponse = {
  tables_truncated: number;
  duration_ms: number;
};

async function postSimulationJson<T>(
  url: string,
  body: unknown,
  fallbackError: string,
): Promise<{ success: boolean; data?: T; message?: string }> {
  try {
    return await apiFetchJson<{ success: boolean; data?: T; message?: string }>(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
  } catch (error: any) {
    return {
      success: false,
      message: error?.message || fallbackError,
    };
  }
}

export const getResultsSimulationStats = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { election_group_id: number; election_id: number; party_id: number; state_ids?: number[] }) => data,
  )
  .handler(({ data }) =>
    postSimulationJson<ResultsSimulationStatsResponse>(
      API_URL.simulation.resultsStats,
      data,
      "Failed to load results simulation stats",
    ),
  );

export const runResultsSimulation = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      election_group_id: number;
      election_id: number;
      party_id: number;
      state_ids?: number[];
      max_pus_per_state?: number;
      mix: ResultsSimulationMixPercentages;
    }) => data,
  )
  .handler(({ data }) =>
    postSimulationJson<RunResultsSimulationResponse>(
      API_URL.simulation.runResults,
      data,
      "Failed to run results simulation",
    ),
  );

export const resetResultsSimulation = createServerFn({ method: "POST" })
  .inputValidator((data: { election_id: number; party_id: number; state_ids?: number[] }) => data)
  .handler(({ data }) =>
    postSimulationJson<ResetResultsSimulationResponse>(
      API_URL.simulation.resetResults,
      data,
      "Failed to reset simulated results",
    ),
  );

export const rebuildResultsRollups = createServerFn({ method: "POST" })
  .inputValidator((data: { election_group_id: number; election_id: number; party_id: number }) => data)
  .handler(({ data }) =>
    postSimulationJson<RebuildRollupsResponse>(
      API_URL.simulation.rebuildRollups,
      data,
      "Failed to rebuild election rollups",
    ),
  );

export const resetAgentsSimulation = createServerFn({ method: "POST" }).handler(() =>
  postSimulationJson<ResetAgentsResponse>(
    API_URL.simulation.resetAgents,
    {},
    "Failed to delete all agents and supervisors",
  ),
);

export const truncateAllResultsSimulation = createServerFn({ method: "POST" }).handler(() =>
  postSimulationJson<TruncateAllResultsResponse>(
    API_URL.simulation.truncateAllResults,
    {},
    "Failed to truncate all results",
  ),
);
