import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { QUERY_KEYS } from "#/lib/config";
import { resetAgentsSimulation, resetUpdatesSimulation } from "#/lib/server/simulation";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";

type ResetUpdatesSectionProps = {
  electionGroupId: number;
  partyId: number;
  isRunning: boolean;
};

/**
 * Confirmation-gated action bar to wipe simulated updates and issues for the current scope.
 */
export function ResetUpdatesSection({
  electionGroupId,
  partyId,
  isRunning,
}: ResetUpdatesSectionProps) {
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
    <div className="rounded-xl border border-red-200 bg-red-50/40 p-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 className="text-[15px] font-semibold text-red-900">
          3. Reset Updates for Current Scope
        </h2>
        <p className="text-[13px] text-red-700 mt-0.5">
          Clears <code className="font-mono">polling_unit_with_issues_main</code>,{" "}
          <code className="font-mono">polling_unit_updates</code>, media, and
          resets assignment arrival/update timestamps for the selected
          election group and party.
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2">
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
              <span>
                {resetMutation.isPending ? "Wiping..." : "Confirm Wipe"}
              </span>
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
  );
}
