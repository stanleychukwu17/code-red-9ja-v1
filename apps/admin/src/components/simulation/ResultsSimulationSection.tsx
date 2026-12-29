import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Play, RefreshCw, RotateCcw, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { ResponsiveSelect } from "@repo/ui/components/combobox/responsive-select";
import { useElectionGroups, useNigeriaStates, useParties } from "#/hooks";
import { QUERY_KEYS } from "#/lib/config";
import { getElectionsByGroup } from "#/lib/server/elections";
import { getResultsSimulationStats, rebuildResultsRollups, resetResultsSimulation, runResultsSimulation, truncateAllResultsSimulation, type ResultsSimulationMixPercentages, type RunResultsSimulationResponse } from "#/lib/server/simulation";

const DEFAULT_MIX: ResultsSimulationMixPercentages = {
  clean_match_pct: 61,
  inec_mismatch_pct: 15,
  agent_flagged_pct: 1,
  inec_flagged_pct: 5,
  over_voting_pct: 8,
  cancelled_pct: 5,
  inec_missing_pct: 5,
  agent_missing_pct: 0,
};

const MIX_FIELDS: { key: keyof ResultsSimulationMixPercentages; label: string; hint: string }[] = [
  { key: "clean_match_pct", label: "Clean Match %", hint: "Agent & INEC match" },
  { key: "inec_mismatch_pct", label: "INEC Mismatch %", hint: "INEC differs / swing" },
  { key: "agent_flagged_pct", label: "Agent Flagged %", hint: "Disputed agent EC8A" },
  { key: "inec_flagged_pct", label: "INEC Flagged %", hint: "Disputed INEC sheet" },
  { key: "over_voting_pct", label: "Over-Voting %", hint: "Votes > accredited / unsigned" },
  { key: "cancelled_pct", label: "Cancelled / Disrupted %", hint: "Disrupted PU" },
  { key: "inec_missing_pct", label: "Agent OK, INEC Missing %", hint: "inec-not-uploaded" },
  { key: "agent_missing_pct", label: "Agent Not Uploaded %", hint: "agents-not-uploaded" },
];

type ResultsSimulationSectionProps = {
  electionGroupId: number;
  setElectionGroupId: (id: number) => void;
  partyId: number;
  setPartyId: (id: number) => void;
};

export function ResultsSimulationSection({ electionGroupId, setElectionGroupId, partyId, setPartyId }: ResultsSimulationSectionProps) {
  const queryClient = useQueryClient();
  const [selectedOfficeId, setSelectedOfficeId] = useState<number>(0);
  const [electionId, setElectionId] = useState<number>(0);
  const [selectedStateIds, setSelectedStateIds] = useState<number[]>([]);
  const [maxPUsPerState, setMaxPUsPerState] = useState<number>(0);
  const [mix, setMix] = useState<ResultsSimulationMixPercentages>(DEFAULT_MIX);
  const [lastRun, setLastRun] = useState<RunResultsSimulationResponse | null>(null);
  const [confirmTruncate, setConfirmTruncate] = useState<boolean>(false);

  // Load reference lists for election groups, political parties, and Nigerian states
  const { data: electionGroups = [] } = useElectionGroups();
  const { data: parties = [] } = useParties();
  const { data: states = [] } = useNigeriaStates();

  // Default to the first election group once loaded
  useEffect(() => {
    if (electionGroupId === 0 && electionGroups.length > 0) {
      setElectionGroupId(electionGroups[0]!.id);
    }
  }, [electionGroupId, electionGroups, setElectionGroupId]);

  // Default to the first party once loaded
  useEffect(() => {
    if (partyId === 0 && parties.length > 0) {
      setPartyId(parties[0]!.id);
    }
  }, [partyId, parties, setPartyId]);

  // Fetch elections belonging to the selected election group
  const { data: elections = [] } = useQuery({
    queryKey: ["simulation-elections", electionGroupId],
    queryFn: async () => {
      const res = await getElectionsByGroup({ data: { electionGroupId } });
      return res?.data?.elections ?? [];
    },
    enabled: electionGroupId > 0,
    staleTime: Infinity,
  });

  // Derive unique offices present in the group's elections and filter the election list accordingly
  const officeOptions = useMemo(() => {
    const map = new Map<number, string>();

    for (const el of elections as any[]) {
      const id = Number(el.office_id);
      if (id > 0 && !map.has(id)) {
        map.set(id, el.office_name || `Office ${id}`);
      }
    }

    return Array.from(map.entries()).map(([id, name]) => ({ id, name }));
  }, [elections]);

  // Reset office filter to "All Offices" if the selected office is absent in the new group
  useEffect(() => {
    if (selectedOfficeId !== 0 && !officeOptions.some((o) => o.id === selectedOfficeId)) {
      setSelectedOfficeId(0);
    }
  }, [officeOptions, selectedOfficeId]);

  // Narrow elections down to the chosen office (or keep all when 0)
  const filteredElections = useMemo(() =>
    selectedOfficeId > 0
      ? (elections as any[]).filter((el) => Number(el.office_id) === selectedOfficeId)
      : (elections as any[]),
    [elections, selectedOfficeId],
  );

  // Auto-select the first matching election when the group/office changes or the current election is filtered out
  useEffect(() => {
    if (filteredElections.length > 0 && !filteredElections.some((e: any) => e.id === electionId)) {
      setElectionId(filteredElections[0].id);
    }
  }, [filteredElections, electionId]);

  // Lock state selection to the election's fixed state_id when the election is state-scoped
  const selectedElection = elections.find((e: any) => e.id === electionId);
  const electionFixedStateId = selectedElection?.state_id ? Number(selectedElection.state_id) : undefined;
  const effectiveStateIds = electionFixedStateId ? [electionFixedStateId] : selectedStateIds;

  // Fetch simulation readiness stats (agent/PU counts, media pool, existing results); kept fresh via manual invalidation on run/reset
  const { data: statsRes } = useQuery({
    queryKey: QUERY_KEYS.simulation.resultsStats(electionGroupId, electionId, partyId, effectiveStateIds),
    queryFn: () => getResultsSimulationStats({
      data: {
        election_group_id: electionGroupId,
        election_id: electionId,
        party_id: partyId,
        state_ids: effectiveStateIds.length > 0 ? effectiveStateIds : undefined,
      },
    }),
    enabled: electionGroupId > 0 && electionId > 0 && partyId > 0,
    staleTime: Infinity,
  });


  // Extract readiness stats payload and sum the outcome mix percentages (must equal 100 to run)
  const stats = statsRes?.data;
  const totalPct = Object.values(mix).reduce((acc, v) => acc + (Number(v) || 0), 0);

  // Trigger results simulation (runs inline or queues a background job) and refresh stats on completion
  const runMutation = useMutation({
    mutationFn: async () => {
      const res = await runResultsSimulation({
        data: {
          election_group_id: electionGroupId,
          election_id: electionId,
          party_id: partyId,
          state_ids: effectiveStateIds.length > 0 ? effectiveStateIds : undefined,
          max_pus_per_state: maxPUsPerState > 0 ? maxPUsPerState : undefined,
          mix,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to simulate results");
      }
      return res.data;
    },
    onSuccess: (data) => {
      if (data.queued) {
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });
        toast.success(data.message || "Results simulation queued in background. Refresh stats shortly.");
        return;
      }
      setLastRun(data);
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });
      toast.success(
        `Simulated ${(data.total_units_processed ?? 0).toLocaleString()} PUs for ${data.winning_party_short_name ?? "party"} in ${data.duration_ms ?? 0}ms`,
      );
    },
    onError: (err: any) => toast.error(err?.message || "Simulation failed"),
  });

  // Delete simulated agent, final, and INEC results for the current election/party/state scope
  const resetMutation = useMutation({
    mutationFn: async () => {
      const res = await resetResultsSimulation({
        data: {
          election_id: electionId,
          party_id: partyId,
          state_ids: effectiveStateIds.length > 0 ? effectiveStateIds : undefined,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to reset simulated results");
      }
      return res.data;
    },
    onSuccess: (data) => {
      if (data.queued) {
        setLastRun(null);
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });
        toast.success(data.message || "Results reset queued in background. Refresh stats shortly.");
        return;
      }
      setLastRun(null);
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });
      toast.success(
        `Reset ${data.deleted_agent_results ?? 0} agent, ${data.deleted_final_results ?? 0} final, ${data.deleted_inec_results ?? 0} INEC, ${data.deleted_collation_results ?? 0} collation, ${data.deleted_dirty_queue ?? 0} dirty-queue, and ${data.deleted_grabber_logs ?? 0} grabber log rows`,
      );
    },
    onError: (err: any) => toast.error(err?.message || "Reset failed"),
  });

  // Manually rebuild agent and shared INEC rollup tables for the selected election and party
  const rebuildRollupsMutation = useMutation({
    mutationFn: async () => {
      const res = await rebuildResultsRollups({
        data: {
          election_group_id: electionGroupId,
          election_id: electionId,
          party_id: partyId,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to rebuild election rollups");
      }
      return res.data;
    },
    onSuccess: (data) => {
      if (data.queued) {
        toast.success(data.message || "Election rollups rebuild queued in background.");
        return;
      }
      toast.success(`Rebuilt election rollups in ${(data.duration_ms ?? 0).toLocaleString()}ms`);
    },
    onError: (err: any) => toast.error(err?.message || "Rebuild rollups failed"),
  });

  // Dev-only instant wipe of all result, collation, rollup, and grabber log tables across every election
  const truncateAllMutation = useMutation({
    mutationFn: async () => {
      const res = await truncateAllResultsSimulation();
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to truncate all results");
      }
      return res.data;
    },
    onSuccess: (data) => {
      setLastRun(null);
      setConfirmTruncate(false);
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.resultsStatsAll });
      toast.success(
        `Truncated ${data.tables_truncated} result tables in ${data.duration_ms}ms (users & agents untouched)`,
      );
    },
    onError: (err: any) => toast.error(err?.message || "Truncate failed"),
  });

  // Toggle a state ID in the multi-state filter selection
  const toggleState = (id: number) => {
    setSelectedStateIds((prev) =>
      prev.includes(id) ? prev.filter((s) => s !== id) : [...prev, id],
    );
  };

  return (
    <div className="space-y-6">
      {/* Scope & Election Selection */}
      <section className="rounded-2xl border border-border bg-card p-5 space-y-4">
        <h2 className="text-sm font-bold text-foreground">1. Target Election & Winning Party</h2>
        <div className="grid grid-cols-6 gap-4">
          <label className="space-y-1.5 text-xs">
            <span className="font-semibold text-muted-foreground">Election Group</span>
            <select
              value={electionGroupId}
              onChange={(e) => setElectionGroupId(Number(e.target.value))}
              className="w-full h-9 rounded-lg border border-border bg-background px-3 text-xs"
            >
              {electionGroups.map((g) => (
                <option key={g.id} value={g.id}>
                  {g.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1.5 text-xs">
            <span className="font-semibold text-muted-foreground">Office</span>
            <select
              value={selectedOfficeId}
              onChange={(e) => setSelectedOfficeId(Number(e.target.value))}
              className="w-full h-9 rounded-lg border border-border bg-background px-3 text-xs"
            >
              <option value={0}>All Offices ({elections.length})</option>
              {officeOptions.map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
            </select>
          </label>

          <div className="space-y-1.5 text-xs col-span-2">
            <span className="block font-semibold text-muted-foreground">Election Instance</span>
            <ResponsiveSelect
              options={
                filteredElections.map((el: any) => ({
                  value: String(el.id),
                  label: `${el.name} (${el.scope})`,
                }))
              }
              value={electionId > 0 ? String(electionId) : undefined
              }
              onChange={(val) => setElectionId(Number(val))}
              placeholder="Select election instance..."
              searchPlaceholder="Search elections..."
              emptyMessage="No elections found."
              triggerClassName="h-9 rounded-lg text-xs"
            />
          </div>

          <label className="space-y-1.5 text-xs">
            <span className="font-semibold text-muted-foreground">Winning Party</span>
            <select
              value={partyId}
              onChange={(e) => setPartyId(Number(e.target.value))}
              className="w-full h-9 rounded-lg border border-border bg-background px-3 text-xs"
            >
              {parties.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.short_name} — {p.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1.5 text-xs">
            <span className="font-semibold text-muted-foreground">Max PUs / State (0 = all)</span>
            <input
              type="number"
              min={0}
              value={maxPUsPerState}
              onChange={(e) => setMaxPUsPerState(Math.max(0, Number(e.target.value)))}
              className="w-full h-9 rounded-lg border border-border bg-background px-3 text-xs tabular-nums"
            />
          </label>
        </div>

        {/* State multi-select */}
        <div className="space-y-2 pt-2 border-t border-border">
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-semibold text-muted-foreground">
              {electionFixedStateId
                ? "State locked to election's state"
                : `States to simulate (${selectedStateIds.length === 0 ? "All in scope" : `${selectedStateIds.length} selected`})`}
            </span>
            {!electionFixedStateId && (
              <div className="flex gap-2 text-xs">
                <button
                  type="button"
                  onClick={() => setSelectedStateIds([])}
                  className="text-primary hover:underline cursor-pointer"
                >
                  All States
                </button>
              </div>
            )}
          </div>
          {!electionFixedStateId && (
            <div className="flex flex-wrap gap-1.5 max-h-36 overflow-y-auto">
              {states.map((st) => {
                const active = selectedStateIds.includes(st.id);
                return (
                  <button
                    key={st.id}
                    type="button"
                    onClick={() => toggleState(st.id)}
                    className={`px-2.5 py-1 rounded-full text-[11px] font-semibold border transition cursor-pointer ${active
                      ? "bg-primary text-primary-foreground border-primary"
                      : "bg-muted/40 text-muted-foreground border-border hover:text-foreground"
                      }`}
                  >
                    {st.name}
                  </button>
                );
              })}
            </div>
          )}
        </div>
      </section>

      {/* Stats */}
      {stats && (
        <section className="grid grid-cols-2 sm:grid-cols-6 gap-3">
          {[
            { label: "Assigned Agents", value: stats.assigned_agents },
            { label: "Agent Results", value: stats.existing_agent_results },
            { label: "Final Results", value: stats.existing_final_results },
            { label: "INEC Results", value: stats.existing_inec_results },
            { label: "results-images", value: stats.results_images_count },
            { label: "results-videos", value: stats.results_videos_count },
          ].map((c) => (
            <div key={c.label} className="rounded-xl border border-border bg-card p-3">
              <p className="text-[11px] text-muted-foreground truncate">{c.label}</p>
              <p className="text-lg font-bold text-foreground tabular-nums">
                {c.value.toLocaleString()}
              </p>
            </div>
          ))}
        </section>
      )}

      {/* Scenario Mix Percentages */}
      <section className="rounded-2xl border border-border bg-card p-5 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-sm font-bold text-foreground">2. Result Outcome Mix</h2>
          <span
            className={`text-xs font-bold tabular-nums ${totalPct === 100 ? "text-emerald-600" : "text-amber-600"
              }`}
          >
            Total: {totalPct}%
          </span>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
          {MIX_FIELDS.map((field) => (
            <label key={field.key} className="space-y-1 text-xs">
              <span className="font-semibold text-foreground block">{field.label}</span>
              <input
                type="number"
                min={0}
                max={100}
                value={mix[field.key]}
                onChange={(e) =>
                  setMix((prev) => ({
                    ...prev,
                    [field.key]: Math.max(0, Math.min(100, Number(e.target.value))),
                  }))
                }
                className="w-full h-9 rounded-lg border border-border bg-background px-3 text-xs tabular-nums"
              />
              <span className="text-[11px] text-muted-foreground block">{field.hint}</span>
            </label>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-3 pt-2 border-t border-border">
          <button
            type="button"
            disabled={runMutation.isPending || electionId <= 0 || partyId <= 0}
            onClick={() => runMutation.mutate()}
            className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-xs font-bold text-primary-foreground hover:bg-primary/90 disabled:opacity-50 cursor-pointer"
          >
            {runMutation.isPending ? (
              <Loader2 className="size-3.5 animate-spin" />
            ) : (
              <Play className="size-3.5" />
            )}
            <span>Run Results Simulation</span>
          </button>

          <button
            type="button"
            disabled={rebuildRollupsMutation.isPending || electionGroupId <= 0 || electionId <= 0 || partyId <= 0}
            onClick={() => rebuildRollupsMutation.mutate()}
            className="inline-flex items-center gap-2 rounded-lg border border-border bg-background px-4 py-2 text-xs font-bold text-foreground hover:bg-muted disabled:opacity-50 cursor-pointer"
          >
            {rebuildRollupsMutation.isPending ? (
              <Loader2 className="size-3.5 animate-spin" />
            ) : (
              <RefreshCw className="size-3.5" />
            )}
            <span>Rebuild Rollups</span>
          </button>

          <button
            type="button"
            disabled={resetMutation.isPending || electionId <= 0 || partyId <= 0}
            onClick={() => resetMutation.mutate()}
            className="inline-flex items-center gap-2 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2 text-xs font-bold text-destructive hover:bg-destructive/15 disabled:opacity-50 cursor-pointer"
          >
            {resetMutation.isPending ? (
              <Loader2 className="size-3.5 animate-spin" />
            ) : (
              <RotateCcw className="size-3.5" />
            )}
            <span>Reset Simulated Results</span>
          </button>

          {!confirmTruncate ? (
            <button
              type="button"
              disabled={truncateAllMutation.isPending}
              onClick={() => setConfirmTruncate(true)}
              className="inline-flex items-center gap-2 rounded-lg border border-red-300 bg-white px-4 py-2 text-xs font-bold text-red-700 hover:bg-red-50 disabled:opacity-50 cursor-pointer"
            >
              <Trash2 className="size-3.5" />
              <span>Truncate All Results (Dev)</span>
            </button>
          ) : (
            <div className="inline-flex items-center gap-2">
              <button
                type="button"
                disabled={truncateAllMutation.isPending}
                onClick={() => truncateAllMutation.mutate()}
                className="inline-flex items-center gap-2 rounded-lg bg-red-600 px-4 py-2 text-xs font-bold text-white hover:bg-red-700 disabled:opacity-50 cursor-pointer"
              >
                {truncateAllMutation.isPending ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <Trash2 className="size-3.5" />
                )}
                <span>Confirm Wipe All Elections</span>
              </button>
              <button
                type="button"
                disabled={truncateAllMutation.isPending}
                onClick={() => setConfirmTruncate(false)}
                className="inline-flex items-center rounded-lg border border-border bg-background px-3 py-2 text-xs font-semibold text-foreground hover:bg-muted cursor-pointer"
              >
                Cancel
              </button>
            </div>
          )}
        </div>

        <p className="text-[11px] text-muted-foreground">
          <span className="font-semibold text-red-700">Truncate All Results (Dev)</span> runs{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-[10px]">TRUNCATE ... RESTART IDENTITY</code>{" "}
          across all 12 result, collation, rollup, and grabber log tables in milliseconds (dev environment only). Users, polling units, and assigned agents are preserved.
        </p>

        {lastRun && (
          <div className="rounded-xl bg-muted/50 p-4 text-xs space-y-1">
            <p className="font-bold text-foreground">
              Last Run Summary — {(lastRun.total_units_processed ?? 0).toLocaleString()} PUs ({lastRun.duration_ms ?? 0}ms)
            </p>
            <p className="text-muted-foreground">
              Clean: {lastRun.clean_match_count} · Mismatch: {lastRun.inec_mismatch_count} · Agent Flagged:{" "}
              {lastRun.agent_flagged_count} · INEC Flagged: {lastRun.inec_flagged_count} · Over-Voting:{" "}
              {lastRun.over_voting_count} · Cancelled: {lastRun.cancelled_count} · INEC Missing:{" "}
              {lastRun.inec_missing_count} · Agent Missing: {lastRun.agent_missing_count}
            </p>
            <p className="text-muted-foreground">
              Constitutional Spread: {lastRun.states_with_25_pct} state(s) ≥ 25% · {lastRun.lgas_with_25_pct} LGA(s) ≥ 25%
            </p>
          </div>
        )}
      </section>
    </div>
  );
}
