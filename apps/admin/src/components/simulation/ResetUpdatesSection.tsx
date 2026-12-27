import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { QUERY_KEYS } from "#/lib/config";
import { resetAgentsSimulation, resetUpdatesSimulation } from "#/lib/server/simulation";
import { RotateCcw, Trash2 } from "lucide-react";
import { toast } from "sonner";

type ResetUpdatesSectionProps = {
  electionGroupId: number;
  partyId: number;
  isRunning: boolean;
};

const DELETED_TABLES = [
  { name: "polling_unit_with_issues_main", note: "Direct DELETE (first — ON DELETE RESTRICT on update_id)" },
  { name: "polling_unit_updates", note: "Direct DELETE" },
  { name: "polling_unit_update_media", note: "Cascade from polling_unit_updates" },
  { name: "polling_unit_with_issues_each", note: "Cascade from polling_unit_updates / issues_main" },
  { name: "simulation_script_runs", note: "Direct DELETE" },
];

const RESET_TIMESTAMP_TABLES = [
  { name: "polling_unit_assignments", columns: "arrived_at, election_started_at, election_ended_at, completed_at, last_update_at" },
  { name: "ward_election_supervisors", columns: "arrived_at, completed_at" },
  { name: "lga_election_supervisors", columns: "arrived_at, completed_at" },
  { name: "state_election_supervisors", columns: "arrived_at, completed_at" },
];

/**
 * Confirmation-gated action bar to wipe simulated updates and issues for the current scope,
 * displaying the exact tables deleted and reset.
 */
export function ResetUpdatesSection({ electionGroupId, partyId, isRunning }: ResetUpdatesSectionProps) {
  const queryClient = useQueryClient();
  const [confirmReset, setConfirmReset] = useState<boolean>(false);
  const [confirmResetAgents, setConfirmResetAgents] = useState<boolean>(false);

  // Wipe simulated updates, issues, and script runs for the selected election group and party (keeps agent assignments)
  const resetMutation = useMutation({
    mutationFn: async () => {
      const res = await resetUpdatesSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Reset failed");
      }
      return res.data;
    },
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.statsAll });
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.jobStatusAll });
      toast.success(
        `Wiped ${data.deleted_updates} updates, ${data.deleted_issues} issues, and ${data.deleted_runs} script runs in ${data.duration_ms}ms`,
      );
      setConfirmReset(false);
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to reset updates");
    },
  });

  // Delete all PU agent and supervisor assignments globally and reset their ID sequences back to 1
  const resetAgentsMutation = useMutation({
    mutationFn: async () => {
      const res = await resetAgentsSimulation();
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to delete all agents");
      }
      return res.data;
    },
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.statsAll });
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.jobStatusAll });
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });

      const totalSup =
        data.deleted_ward_supervisors +
        data.deleted_lga_supervisors +
        data.deleted_state_supervisors;

      toast.success(
        `Deleted ${data.deleted_assignments.toLocaleString()} PU agents and ${totalSup.toLocaleString()} supervisors (IDs reset to 1) in ${data.duration_ms}ms`,
      );

      setConfirmResetAgents(false);
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to delete all agents");
    },
  });

  return (
    <div className="rounded-xl border border-red-200 bg-red-50/40 p-6 space-y-5">
      {/* Header & actions */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 className="text-[15px] font-semibold text-red-900">
            3. Reset Updates for Current Scope
          </h2>
          <p className="text-[13px] text-red-700 mt-0.5">
            Applies only to the selected election group and party.{" "}
            <span className="font-medium">Delete All Agents &amp; Supervisors</span>{" "}
            runs globally across all scopes and resets ID sequences to 1.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 shrink-0">
          {!confirmReset ? (
            <button
              type="button"
              disabled={electionGroupId <= 0 || partyId <= 0 || isRunning}
              onClick={() => {
                setConfirmResetAgents(false);
                setConfirmReset(true);
              }}
              className="flex items-center gap-2 rounded-lg border border-red-300 bg-white px-4 py-2 text-[13px] font-semibold text-red-700 hover:bg-red-100 disabled:opacity-50 cursor-pointer"
            >
              <Trash2 className="size-4" />
              <span>Reset Updates</span>
            </button>
          ) : (
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => setConfirmReset(false)}
                className="rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px] font-medium text-c-80 hover:bg-c-5 cursor-pointer"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={resetMutation.isPending}
                onClick={() => resetMutation.mutate()}
                className="flex items-center gap-2 rounded-lg bg-red-600 px-4 py-2 text-[13px] font-semibold text-white hover:bg-red-700 disabled:opacity-50 cursor-pointer"
              >
                <Trash2 className="size-4" />
                <span>{resetMutation.isPending ? "Wiping..." : "Confirm Wipe"}</span>
              </button>
            </div>
          )}

          {!confirmResetAgents ? (
            <button
              type="button"
              disabled={isRunning}
              onClick={() => {
                setConfirmReset(false);
                setConfirmResetAgents(true);
              }}
              className="flex items-center gap-2 rounded-lg border border-red-400 bg-red-600 px-4 py-2 text-[13px] font-semibold text-white hover:bg-red-700 disabled:opacity-50 cursor-pointer"
            >
              <Trash2 className="size-4" />
              <span>Delete All Agents &amp; Supervisors</span>
            </button>
          ) : (
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => setConfirmResetAgents(false)}
                className="rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px] font-medium text-c-80 hover:bg-c-5 cursor-pointer"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={resetAgentsMutation.isPending}
                onClick={() => resetAgentsMutation.mutate()}
                className="flex items-center gap-2 rounded-lg bg-red-800 px-4 py-2 text-[13px] font-semibold text-white hover:bg-red-900 disabled:opacity-50 cursor-pointer"
              >
                <Trash2 className="size-4" />
                <span>{resetAgentsMutation.isPending ? "Deleting All..." : "Confirm Delete All Agents"}</span>
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Exact table impact breakdown for Reset Updates */}
      <div className="grid grid-cols-2 gap-4">
        <div className="rounded-lg border border-red-200/80 bg-white p-4 space-y-2.5">
          <div className="flex items-center gap-2 text-[12px] font-semibold uppercase tracking-wide text-red-800">
            <Trash2 className="size-3.5 shrink-0" />
            <span>Rows deleted</span>
            <span className="ml-auto text-[11px] font-medium text-red-600 tabular-nums">
              {DELETED_TABLES.length} tables
            </span>
          </div>
          <ul className="divide-y divide-red-100">
            {DELETED_TABLES.map((tbl) => (
              <li key={tbl.name} className="py-2 first:pt-0 last:pb-0 flex flex-col gap-0.5">
                <code className="font-mono text-[12.5px] font-semibold text-red-950">
                  {tbl.name}
                </code>
                <span className="text-[11.5px] text-red-700/80">{tbl.note}</span>
              </li>
            ))}
          </ul>
        </div>

        <div className="rounded-lg border border-amber-200/80 bg-white p-4 space-y-2.5">
          <div className="flex items-center gap-2 text-[12px] font-semibold uppercase tracking-wide text-amber-800">
            <RotateCcw className="size-3.5 shrink-0" />
            <span>Timestamps reset to NULL (rows kept)</span>
            <span className="ml-auto text-[11px] font-medium text-amber-700 tabular-nums">
              {RESET_TIMESTAMP_TABLES.length} tables
            </span>
          </div>
          <ul className="divide-y divide-amber-100">
            {RESET_TIMESTAMP_TABLES.map((tbl) => (
              <li key={tbl.name} className="py-2 first:pt-0 last:pb-0 flex flex-col gap-0.5">
                <code className="font-mono text-[12.5px] font-semibold text-amber-950">
                  {tbl.name}
                </code>
                <code className="font-mono text-[11px] text-amber-800/80 wrap-break-word">
                  {tbl.columns}
                </code>
              </li>
            ))}
          </ul>
        </div>
      </div>

      <p className="text-[11.5px] text-red-700/80">
        Also deletes the Redis simulation status key for this scope and runs async{" "}
        <code className="font-mono">VACUUM ANALYZE</code> on the 5 deleted tables when rows are removed.
      </p>
    </div>
  );
}
