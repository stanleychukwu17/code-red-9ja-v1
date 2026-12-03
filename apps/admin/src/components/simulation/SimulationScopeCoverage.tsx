import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { getSimulationStats } from "#/lib/server/simulation";
import { FolderOpen, RefreshCw } from "lucide-react";

type SimulationScopeCoverageProps = {
  electionGroupId: number;
  partyId: number;
  mediaRootPrefix: string;
};

/**
 * Displays live scope coverage counts, loaded script totals, and resolved R2 media folders.
 */
export function SimulationScopeCoverage({
  electionGroupId,
  partyId,
  mediaRootPrefix,
}: SimulationScopeCoverageProps) {
  const [showFolders, setShowFolders] = useState<boolean>(false);

  // Only fetch when a valid election group and party are selected
  const scopeEnabled = electionGroupId > 0 && partyId > 0;

  // Fetch assigned unit counts, script pool sizes, and resolved media folder stats for the current scope
  const statsQuery = useQuery({
    queryKey: ["simulationStats", electionGroupId, partyId, mediaRootPrefix],
    queryFn: async () => {
      const res = await getSimulationStats({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          media_root_prefix: mediaRootPrefix.trim() || undefined,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to load simulation scope stats");
      }
      return res.data;
    },
    enabled: scopeEnabled,
    staleTime: Infinity,
  });

  const stats = statsQuery.data;
  // Total pre-generated demo scripts loaded on the API (defaults to 30,000 before stats load)
  const totalLoadedScripts = stats?.script_counts
    ? Object.values(stats.script_counts).reduce((sum, n) => sum + n, 0)
    : 30000;

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 className="text-[16px] font-semibold text-c-100">
            2. Full-Day Scripted Demo Engine
          </h2>
          <p className="text-[13px] text-c-50 mt-0.5">
            Pairs each assigned Polling Agent and Supervisor with a chronological{" "}
            <span className="font-medium text-c-80">07:30–17:30</span> storyline
            script from the {totalLoadedScripts.toLocaleString()}-script library.
          </p>
        </div>

        <button
          type="button"
          disabled={!scopeEnabled || statsQuery.isFetching}
          onClick={() => statsQuery.refetch()}
          className="inline-flex items-center gap-1.5 rounded-lg border border-c-20 bg-white px-3 py-1.5 text-[12px] font-medium text-c-80 hover:bg-c-5 disabled:opacity-50 cursor-pointer"
        >
          <RefreshCw
            className={`size-3.5 ${statsQuery.isFetching ? "animate-spin" : ""}`}
          />
          <span>Refresh Coverage</span>
        </button>
      </div>

      {/* Live Coverage Metrics */}
      <div className="grid grid-cols-2 sm:grid-cols-5 gap-3">
        <div className="rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="text-[11px] font-medium text-c-50">
            Assigned Agents
          </div>
          <div className="text-[18px] font-semibold text-c-100 mt-0.5 tabular-nums">
            {stats ? stats.assigned_agents.toLocaleString() : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="text-[11px] font-medium text-c-50">Supervisors</div>
          <div className="text-[18px] font-semibold text-c-100 mt-0.5 tabular-nums">
            {stats ? stats.assigned_supervisors.toLocaleString() : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="text-[11px] font-medium text-c-50">
            Simulated Units
          </div>
          <div className="text-[18px] font-semibold text-c-100 mt-0.5 tabular-nums">
            {stats ? stats.simulated_units.toLocaleString() : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="text-[11px] font-medium text-c-50">
            Existing Updates
          </div>
          <div className="text-[18px] font-semibold text-c-100 mt-0.5 tabular-nums">
            {stats ? stats.existing_updates.toLocaleString() : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="flex items-center justify-between gap-1">
            <span className="text-[11px] font-medium text-c-50">
              Synced Media Assets
            </span>
            {stats && stats.media_folders.length > 0 && (
              <button
                type="button"
                onClick={() => setShowFolders((v) => !v)}
                className="inline-flex items-center gap-1 text-[11px] font-medium text-c-80 hover:text-c-100 cursor-pointer"
              >
                <FolderOpen className="size-3" />
                <span>{stats.media_folders.length}</span>
              </button>
            )}
          </div>
          <div className="text-[18px] font-semibold text-c-100 mt-0.5 tabular-nums">
            {stats ? stats.total_media_assets.toLocaleString() : "—"}
          </div>
        </div>
      </div>

      {/* Optional folder breakdown preview */}
      {showFolders && stats && stats.media_folders.length > 0 && (
        <div className="max-h-48 overflow-y-auto rounded-lg border border-c-15 bg-c-5/40 p-3">
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2 text-[11px]">
            {stats.media_folders.map((f) => (
              <div
                key={f.folder_id}
                className="flex items-center justify-between rounded bg-white border border-c-15 px-2.5 py-1.5"
              >
                <span className="truncate font-mono text-c-80">
                  {f.scenario_slug} / {f.zone_slug} / {f.media_type}
                </span>
                <span className="ml-2 shrink-0 font-semibold text-c-100">
                  {f.asset_count}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
