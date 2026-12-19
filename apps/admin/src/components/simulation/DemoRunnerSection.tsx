import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  getSimulationJobStatus,
  runFullDayDemoSimulation,
  type SimulationJobStatus,
} from "#/lib/server/simulation";
import { QUERY_KEYS } from "#/lib/config";
import { SimulationScopeCoverage } from "#/components/simulation/SimulationScopeCoverage";
import {
  AlertTriangle,
  CheckCircle2,
  Loader2,
  Play,
  ShieldAlert,
  Sparkles,
  XCircle,
} from "lucide-react";
import { toast } from "sonner";

type DemoRunnerSectionProps = {
  electionGroupId: number;
  partyId: number;
  onRunningChange: (running: boolean) => void;
};

const PHASE_LABELS: Record<string, string> = {
  queued: "Queued in background worker...",
  starting: "Initializing simulation job...",
  resetting: "Clearing previous scope updates...",
  loading_scope: "Loading 30k scripts & R2 media index...",
  planning: "Generating chronological storylines...",
  persisting: "Writing updates, media & issues to Postgres...",
  completed: "Full-Day Simulation Completed",
  failed: "Simulation Failed",
};

/**
 * Configures script mix percentages, enqueues the full-day Asynq job, and polls live progress.
 */
export function DemoRunnerSection({
  electionGroupId,
  partyId,
  onRunningChange,
}: DemoRunnerSectionProps) {
  const queryClient = useQueryClient();

  const [disruptionRatePct, setDisruptionRatePct] = useState<number>(15);
  const [rescuedSharePct, setRescuedSharePct] = useState<number>(50);
  const [supervisorIncidentPct, setSupervisorIncidentPct] = useState<number>(25);
  const [resetBeforeRun, setResetBeforeRun] = useState<boolean>(false);

  // Only allow running/polling when a valid election group and party are selected
  const scopeEnabled = electionGroupId > 0 && partyId > 0;

  // Poll Redis-backed job status while queued or running
  const statusQuery = useQuery({
    queryKey: QUERY_KEYS.simulation.jobStatus(electionGroupId, partyId),
    enabled: scopeEnabled,
    queryFn: async () => {
      const res = await getSimulationJobStatus({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
        },
      });
      if (!res?.success) {
        throw new Error(res?.message || "Failed to load simulation status");
      }
      return (res.data ?? null) as SimulationJobStatus | null;
    },
    refetchInterval: (query) => {
      const s = query.state.data?.status;
      return s === "queued" || s === "running" ? 1500 : false;
    },
  });

  const jobStatus = statusQuery.data ?? null;
  const isJobActive = jobStatus?.status === "queued" || jobStatus?.status === "running";

  // Notify parent when background job starts/stops, and refresh coverage on completion
  const prevStatusRef = useRef<string | undefined>(undefined);
  useEffect(() => {
    onRunningChange(isJobActive);

    const prev = prevStatusRef.current;
    const curr = jobStatus?.status;
    if ((prev === "queued" || prev === "running") && jobStatus?.status === "completed") {
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.statsAll });
      toast.success(
        `Simulated ${(jobStatus.agents_simulated + jobStatus.supervisors_simulated).toLocaleString()} units (${jobStatus.updates_created.toLocaleString()} updates) in ${(jobStatus.duration_ms / 1000).toFixed(2)}s`,
      );
    } else if ((prev === "queued" || prev === "running") && jobStatus?.status === "failed") {
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.simulation.statsAll });
      toast.error(jobStatus.error || "Simulation job failed");
    }
    prevStatusRef.current = curr;
  }, [isJobActive, jobStatus, onRunningChange, queryClient]);

  // Enqueue full-day scripted demo simulation on the Asynq worker
  const runMutation = useMutation({
    mutationFn: async () => {
      const res = await runFullDayDemoSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          disruption_rate_pct: disruptionRatePct,
          rescued_share_pct: rescuedSharePct,
          supervisor_incident_pct: supervisorIncidentPct,
          reset_before_run: resetBeforeRun,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to enqueue simulation");
      }
      return res.data;
    },
    onSuccess: (queuedStatus) => {
      queryClient.setQueryData(
        QUERY_KEYS.simulation.jobStatus(electionGroupId, partyId),
        queuedStatus,
      );
      toast.info("Full-day simulation queued in background worker.");
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to queue full-day demo simulation");
    },
  });

  const progressPct =
    jobStatus && jobStatus.updates_planned > 0
      ? Math.min(
        100,
        Math.round(
          (jobStatus.updates_created / jobStatus.updates_planned) * 100,
        ),
      )
      : 0;

  return (
    <div className="rounded-xl border border-c-15 bg-white p-6 space-y-6">
      <SimulationScopeCoverage
        electionGroupId={electionGroupId}
        partyId={partyId}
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

      {/* Action Bar */}
      <div className="flex flex-wrap items-center justify-between gap-4 pt-3 border-t border-c-15">
        <label className="inline-flex items-center gap-2 text-[13px] font-medium text-c-80 cursor-pointer">
          <input
            type="checkbox"
            checked={resetBeforeRun}
            disabled={isJobActive}
            onChange={(e) => setResetBeforeRun(e.target.checked)}
            className="size-4 rounded border-c-20"
          />
          <span>Reset existing scope updates first (clean replay)</span>
        </label>

        <button
          type="button"
          disabled={!scopeEnabled || isJobActive || runMutation.isPending}
          onClick={() => runMutation.mutate()}
          className="inline-flex items-center gap-2 rounded-lg bg-c-100 px-5 py-2.5 text-[13px] font-semibold text-white hover:opacity-90 disabled:opacity-50 cursor-pointer"
        >
          {isJobActive || runMutation.isPending ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Play className="size-4" />
          )}
          <span>
            {runMutation.isPending
              ? "Queueing Job..."
              : isJobActive
                ? "Running in Background..."
                : "Run Full-Day Demo"}
          </span>
        </button>
      </div>

      {/* Live Job Progress (queued / running) */}
      {jobStatus && isJobActive && (
        <div className="rounded-lg border border-sky-200 bg-sky-50/70 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-[13px] font-semibold text-sky-950">
              <Loader2 className="size-4 animate-spin text-sky-700" />
              <span>
                {PHASE_LABELS[jobStatus.phase || jobStatus.status] ||
                  "Running background simulation..."}
              </span>
            </div>
            {jobStatus.updates_planned > 0 && (
              <span className="text-[12px] font-semibold text-sky-900 tabular-nums">
                {jobStatus.updates_created.toLocaleString()} /{" "}
                {jobStatus.updates_planned.toLocaleString()} updates ({progressPct}%)
              </span>
            )}
          </div>

          <div className="h-2 w-full overflow-hidden rounded-full bg-sky-100">
            <div
              className="h-full bg-sky-600 transition-all duration-300"
              style={{
                width: `${jobStatus.updates_planned > 0 ? progressPct : 12}%`,
              }}
            />
          </div>

          {jobStatus.total_units > 0 && (
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[12px]">
              <div className="rounded bg-white/80 px-3 py-2 border border-sky-200">
                <div className="text-c-50">Units Planned</div>
                <div className="text-[14px] font-semibold text-c-100 tabular-nums">
                  {jobStatus.total_units.toLocaleString()}
                </div>
              </div>
              <div className="rounded bg-white/80 px-3 py-2 border border-sky-200">
                <div className="text-c-50">Updates Written</div>
                <div className="text-[14px] font-semibold text-c-100 tabular-nums">
                  {jobStatus.updates_created.toLocaleString()}
                </div>
              </div>
              <div className="rounded bg-white/80 px-3 py-2 border border-sky-200">
                <div className="text-c-50">Media Attached</div>
                <div className="text-[14px] font-semibold text-c-100 tabular-nums">
                  {jobStatus.media_attached.toLocaleString()}
                </div>
              </div>
              <div className="rounded bg-white/80 px-3 py-2 border border-sky-200">
                <div className="text-c-50">Issues Opened</div>
                <div className="text-[14px] font-semibold text-c-100 tabular-nums">
                  {jobStatus.issues_opened.toLocaleString()}
                </div>
              </div>
            </div>
          )}
        </div>
      )}

      {/* Failed Job Alert */}
      {jobStatus && jobStatus.status === "failed" && (
        <div className="rounded-lg border border-red-200 bg-red-50/70 p-4 flex items-start gap-2.5 text-[13px] text-red-900">
          <XCircle className="size-4 shrink-0 mt-0.5 text-red-600" />
          <div>
            <div className="font-semibold">Simulation job failed</div>
            <div className="text-red-700 mt-0.5">{jobStatus.error}</div>
          </div>
        </div>
      )}

      {/* Completed Job Summary */}
      {jobStatus && jobStatus.status === "completed" && (
        <div className="rounded-lg border border-emerald-200 bg-emerald-50/60 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-[13px] font-semibold text-emerald-900">
              <Sparkles className="size-4" />
              <span>Full-Day Simulation Completed</span>
            </div>
            <span className="text-[12px] font-medium text-emerald-800">
              {(jobStatus.duration_ms / 1000).toFixed(2)}s
            </span>
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[12px]">
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Updates Created</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {jobStatus.updates_created.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Media Attached</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {jobStatus.media_attached.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Issues Opened</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {jobStatus.issues_opened.toLocaleString()}
              </div>
            </div>
            <div className="rounded bg-white/80 px-3 py-2 border border-emerald-200">
              <div className="text-c-50">Issues Rescued / Resolved</div>
              <div className="text-[15px] font-semibold text-c-100 tabular-nums">
                {jobStatus.issues_resolved.toLocaleString()}
              </div>
            </div>
          </div>

          <div className="flex flex-wrap gap-2 text-[11px]">
            <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2.5 py-1 font-medium text-emerald-900">
              <CheckCircle2 className="size-3" />
              Agent Smooth: {jobStatus.agent_good_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-1 font-medium text-amber-900">
              <ShieldAlert className="size-3" />
              Disrupted &amp; Rescued:{" "}
              {jobStatus.agent_rescued_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-red-100 px-2.5 py-1 font-medium text-red-900">
              <AlertTriangle className="size-3" />
              Disrupted &amp; Abandoned:{" "}
              {jobStatus.agent_abandoned_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-sky-100 px-2.5 py-1 font-medium text-sky-900">
              Supervisor Routine:{" "}
              {jobStatus.supervisor_good_count.toLocaleString()}
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-purple-100 px-2.5 py-1 font-medium text-purple-900">
              Supervisor Incident:{" "}
              {jobStatus.supervisor_incident_count.toLocaleString()}
            </span>
          </div>
        </div>
      )}
    </div>
  );
}
