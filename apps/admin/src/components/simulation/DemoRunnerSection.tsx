import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { runFullDayDemoSimulation, type RunFullDayDemoResponse } from "#/lib/server/simulation";
import { SimulationScopeCoverage } from "#/components/simulation/SimulationScopeCoverage";
import { AlertTriangle, CheckCircle2, Play, ShieldAlert, Sparkles } from "lucide-react";
import { toast } from "sonner";

type DemoRunnerSectionProps = {
  electionGroupId: number;
  partyId: number;
  maxPerState: number;
  onRunningChange: (running: boolean) => void;
};

/**
 * Configures script mix percentages and runs a full-day scripted demo simulation.
 */
export function DemoRunnerSection({
  electionGroupId,
  partyId,
  maxPerState,
  onRunningChange,
}: DemoRunnerSectionProps) {
  const queryClient = useQueryClient();

  const [disruptionRatePct, setDisruptionRatePct] = useState<number>(15);
  const [rescuedSharePct, setRescuedSharePct] = useState<number>(50);
  const [supervisorIncidentPct, setSupervisorIncidentPct] = useState<number>(25);
  const [mediaRootPrefix, setMediaRootPrefix] = useState<string>("election-demo");
  const [clockMode, setClockMode] = useState<"today" | "election_date">("today");
  const [resetBeforeRun, setResetBeforeRun] = useState<boolean>(false);
  const [lastResult, setLastResult] = useState<RunFullDayDemoResponse | null>(null);

  // Only allow running when a valid election group and party are selected
  const scopeEnabled = electionGroupId > 0 && partyId > 0;

  // Trigger full-day scripted demo simulation across the selected scope and parameters
  const runMutation = useMutation({
    mutationFn: async () => {
      onRunningChange(true);
      const res = await runFullDayDemoSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          max_per_state: maxPerState,
          disruption_rate_pct: disruptionRatePct,
          rescued_share_pct: rescuedSharePct,
          supervisor_incident_pct: supervisorIncidentPct,
          media_root_prefix: mediaRootPrefix.trim() || "election-demo",
          clock_mode: clockMode,
          reset_before_run: resetBeforeRun,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Simulation failed");
      }
      return res.data;
    },
    onSuccess: (data) => {
      // Save run summary, refresh cached scope stats, and notify the admin
      setLastResult(data);
      queryClient.invalidateQueries({ queryKey: ["simulationStats"] });
      toast.success(
        `Simulated ${(data.agents_simulated + data.supervisors_simulated).toLocaleString()} units (${data.updates_created.toLocaleString()} updates) in ${(data.duration_ms / 1000).toFixed(2)}s`,
      );
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to run full-day demo simulation");
    },
    onSettled: () => {
      // Always release parent running lock when mutation finishes
      onRunningChange(false);
    },
  });

  return (
    <div className="rounded-xl border border-c-15 bg-white p-6 space-y-6">
      <SimulationScopeCoverage
        electionGroupId={electionGroupId}
        partyId={partyId}
        mediaRootPrefix={mediaRootPrefix}
      />

      {/* Script Mix Controls */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-5 pt-2 border-t border-c-15">
        {/* 1. PU Disruption Rate slider: smooth vs disrupted polling units */}
        <div className="space-y-2">
          <div className="flex items-center justify-between text-[13px]">
            <label className="font-medium text-c-80">PU Disruption Rate</label>
            <span className="font-semibold text-c-100 tabular-nums">
              {disruptionRatePct}%
            </span>
          </div>
          <input
            type="range"
            min={0}
            max={100}
            value={disruptionRatePct}
            onChange={(e) => setDisruptionRatePct(Number(e.target.value))}
            className="w-full accent-c-100 cursor-pointer"
          />
          <p className="text-[11px] text-c-50">
            {100 - disruptionRatePct}% get{" "}
            <code className="text-c-70">agent_good</code> smooth-day scripts;{" "}
            {disruptionRatePct}% face severe disruptions.
          </p>
        </div>

        {/* 2. Rescued Share slider: split between rescued vs abandoned disrupted PUs */}
        <div className="space-y-2">
          <div className="flex items-center justify-between text-[13px]">
            <label className="font-medium text-c-80">
              Rescued Share of Disrupted PUs
            </label>
            <span className="font-semibold text-c-100 tabular-nums">
              {rescuedSharePct}%
            </span>
          </div>
          <input
            type="range"
            min={0}
            max={100}
            disabled={disruptionRatePct === 0}
            value={rescuedSharePct}
            onChange={(e) => setRescuedSharePct(Number(e.target.value))}
            className="w-full accent-c-100 cursor-pointer disabled:opacity-40"
          />
          <p className="text-[11px] text-c-50">
            Split between Ward Supervisor + task force rescues vs abandoned
            units (no results declared).
          </p>
        </div>

        {/* 3. Supervisor Incident Rate slider: share of supervisors encountering incidents */}
        <div className="space-y-2">
          <div className="flex items-center justify-between text-[13px]">
            <label className="font-medium text-c-80">
              Supervisor Incident Rate
            </label>
            <span className="font-semibold text-c-100 tabular-nums">
              {supervisorIncidentPct}%
            </span>
          </div>
          <input
            type="range"
            min={0}
            max={100}
            value={supervisorIncidentPct}
            onChange={(e) => setSupervisorIncidentPct(Number(e.target.value))}
            className="w-full accent-c-100 cursor-pointer"
          />
          <p className="text-[11px] text-c-50">
            Share of Ward/LGA/State supervisors encountering security/collation
            incidents.
          </p>
        </div>
      </div>

      {/* Media Prefix & Clock Base */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-c-15">
        <div>
          <label className="block text-[13px] font-medium text-c-80 mb-1.5">
            R2 Media Root Prefix
          </label>
          <input
            type="text"
            value={mediaRootPrefix}
            onChange={(e) => setMediaRootPrefix(e.target.value)}
            placeholder="election-demo"
            className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px] text-c-100"
          />
        </div>

        <div>
          <label className="block text-[13px] font-medium text-c-80 mb-1.5">
            Simulated Election-Day Clock (07:30–17:30 WAT)
          </label>
          <select
            value={clockMode}
            onChange={(e) => setClockMode(e.target.value as "today" | "election_date")}
            className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px] text-c-100"
          >
            <option value="today">
              Today&apos;s Date (recommended for live Control Center demos)
            </option>
            <option value="election_date">
              Election Group&apos;s Scheduled Date
            </option>
          </select>
        </div>
      </div>

      {/* Action Bar */}
      <div className="flex flex-wrap items-center justify-between gap-4 pt-3 border-t border-c-15">
        <label className="inline-flex items-center gap-2 text-[13px] font-medium text-c-80 cursor-pointer">
          <input
            type="checkbox"
            checked={resetBeforeRun}
            onChange={(e) => setResetBeforeRun(e.target.checked)}
            className="size-4 rounded border-c-20"
          />
          <span>Reset existing scope updates first (clean replay)</span>
        </label>

        <button
          type="button"
          disabled={!scopeEnabled || runMutation.isPending}
          onClick={() => runMutation.mutate()}
          className="inline-flex items-center gap-2 rounded-lg bg-c-100 px-5 py-2.5 text-[13px] font-semibold text-white hover:opacity-90 disabled:opacity-50 cursor-pointer"
        >
          <Play className="size-4" />
          <span>
            {runMutation.isPending ? "Playing Full-Day Scripts..." : "Run Full-Day Demo"}
          </span>
        </button>
      </div>

      {/* Last Run Summary */}
      {lastResult && (
        <div className="rounded-lg border border-emerald-200 bg-emerald-50/60 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-[13px] font-semibold text-emerald-900">
              <Sparkles className="size-4" />
              <span>Full-Day Simulation Completed</span>
            </div>
            <span className="text-[12px] font-medium text-emerald-800">
              {(lastResult.duration_ms / 1000).toFixed(2)}s
            </span>
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[12px]">
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Updates Created</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {lastResult.updates_created.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Media Attached</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {lastResult.media_attached.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Issues Opened</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {lastResult.issues_opened.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Issues Rescued / Resolved</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {lastResult.issues_resolved.toLocaleString()}
              </div>
            </div>
          </div>

          <div className="flex flex-wrap gap-2 text-[11px]">
            <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2.5 py-1 font-medium text-emerald-900">
              <CheckCircle2 className="size-3" />
              Agent Smooth: {lastResult.agent_good_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-1 font-medium text-amber-900">
              <ShieldAlert className="size-3" />
              Disrupted &amp; Rescued:{" "}
              {lastResult.agent_rescued_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-red-100 px-2.5 py-1 font-medium text-red-900">
              <AlertTriangle className="size-3" />
              Disrupted &amp; Abandoned:{" "}
              {lastResult.agent_abandoned_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-sky-100 px-2.5 py-1 font-medium text-sky-900">
              Supervisor Routine:{" "}
              {lastResult.supervisor_good_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-purple-100 px-2.5 py-1 font-medium text-purple-900">
              Supervisor Incident:{" "}
              {lastResult.supervisor_incident_count.toLocaleString()}
            </span>
          </div>
        </div>
      )}
    </div>
  );
}
