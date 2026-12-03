import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { resetUpdatesSimulation } from "#/lib/server/simulation";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";

type ResetUpdatesSectionProps = {
  electionGroupId: number;
  partyId: number;
  selectedStateIds: number[];
  isRunning: boolean;
};

/**
 * Confirmation-gated action bar to wipe simulated updates and issues for the current scope.
 */
export function ResetUpdatesSection({
  electionGroupId,
  partyId,
  selectedStateIds,
  isRunning,
}: ResetUpdatesSectionProps) {
  const queryClient = useQueryClient();
  const [confirmReset, setConfirmReset] = useState<boolean>(false);

  const resetMutation = useMutation({
    mutationFn: async () => {
      const res = await resetUpdatesSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          state_ids: selectedStateIds.length > 0 ? selectedStateIds : undefined,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Reset failed");
      }
      return res.data;
    },
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ["simulationStats"] });
      toast.success(
        `Wiped ${data.deleted_updates} updates, ${data.deleted_issues} issues, and ${data.deleted_runs} script runs in ${data.duration_ms}ms`,
      );
      setConfirmReset(false);
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to reset updates");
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
          election group, party, and states.
        </p>
      </div>

      {!confirmReset ? (
        <button
          type="button"
          disabled={electionGroupId <= 0 || partyId <= 0 || isRunning}
          onClick={() => setConfirmReset(true)}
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
    </div>
  );
}
