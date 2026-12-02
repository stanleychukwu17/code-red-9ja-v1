import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { TargetScopeSection, TWO_PER_ZONE_STATE_IDS } from "#/components/simulation/TargetScopeSection";
import { previewUpdatesSimulation, resetUpdatesSimulation, runUpdatesSimulation, type RunUpdatesWaveResponse } from "#/lib/server/simulation";
import { Play, RefreshCw, Square, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { useDebounceValue } from "usehooks-ts";

export const Route = createFileRoute("/_authenticated/simulation")({
  head: () => getPageHeader({ title: "Election Simulation" }),
  component: SimulationPage,
});

type ActivityEntry = RunUpdatesWaveResponse & {
  id: string;
  mode: "wave" | "drip";
  timestamp: string;
};

const WAVE_BUTTONS: {
  wave: string;
  label: string;
  subtitle: string;
  accent?: string;
}[] = [
    { wave: "arrival", label: "1. Arrival", subtitle: "Agent check-ins" },
    { wave: "setup", label: "2. Setup", subtitle: "INEC & RAC prep" },
    { wave: "active", label: "3. Active Voting", subtitle: "Queues & BVAS" },
    {
      wave: "issues_surge",
      label: "4. Issues & Emergencies",
      subtitle: "Boosted incidents",
      accent: "border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-900",
    },
    {
      wave: "counting",
      label: "5. Counting & Sorting",
      subtitle: "Concluded & tallying",
    },
    {
      wave: "results_declared",
      label: "6. Results Declared",
      subtitle: "EC8A pasted & signed",
    },
    {
      wave: "collation",
      label: "7. Supervisor Collation",
      subtitle: "EC8B / EC8C / EC8D centres",
      accent: "border-purple-200 bg-purple-50 hover:bg-purple-100 text-purple-900",
    },
  ];

function SimulationPage() {
  // Scope state
  const [electionGroupId, setElectionGroupId] = useState<number>(0);
  const [partyId, setPartyId] = useState<number>(0);
  const [selectedStateIds, setSelectedStateIds] = useState<number[]>(
    TWO_PER_ZONE_STATE_IDS,
  );
  const [maxPerState, setMaxPerState] = useState<number>(250);
  const [mediaRootPrefix, setMediaRootPrefix] = useState<string>("demo");
  const [includeAgents, setIncludeAgents] = useState<boolean>(true);
  const [includeSupervisors, setIncludeSupervisors] = useState<boolean>(true);

  // Rates
  const [issueRate, setIssueRate] = useState<number>(10);
  const [emergencyRate, setEmergencyRate] = useState<number>(3);
  const [mediaAttachRate, setMediaAttachRate] = useState<number>(60);

  // Live Drip state
  const [dripBatchSize, setDripBatchSize] = useState<number>(25);
  const [dripIntervalSec, setDripIntervalSec] = useState<number>(3);
  const [dripWave, setDripWave] = useState<string>("mixed");
  const [isDripping, setIsDripping] = useState<boolean>(false);
  const [dripTotals, setDripTotals] = useState({
    batches: 0,
    updates: 0,
    media: 0,
    issues: 0,
    emergencies: 0,
  });
  const dripInFlightRef = useRef(false);

  // UI helpers
  const [confirmReset, setConfirmReset] = useState<boolean>(false);
  const [activityLog, setActivityLog] = useState<ActivityEntry[]>([]);

  // Debounce prefix edits by 1s so previewQuery doesn't refetch on every keystroke
  const [debouncedMediaRootPrefix] = useDebounceValue(mediaRootPrefix, 1000);

  // Live Coverage & Folder Preview Query
  const previewQuery = useQuery({
    queryKey: ["simulation", "preview", electionGroupId, partyId, selectedStateIds, maxPerState, debouncedMediaRootPrefix],
    queryFn: async () => {
      const res = await previewUpdatesSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          state_ids: selectedStateIds.length > 0 ? selectedStateIds : undefined,
          max_per_state: maxPerState,
          media_root_prefix: debouncedMediaRootPrefix,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to load coverage preview");
      }
      return res.data;
    },
    enabled: electionGroupId > 0 && partyId > 0,
  });

  const appendActivity = (
    data: RunUpdatesWaveResponse,
    mode: "wave" | "drip",
  ) => {
    setActivityLog((prev) => [
      {
        ...data,
        id: `${Date.now()}_${Math.random().toString(36).slice(2, 7)}`,
        mode,
        timestamp: new Date().toLocaleTimeString(),
      },
      ...prev.slice(0, 29),
    ]);
  };

  // Instant Phase Wave Mutation
  const waveMutation = useMutation({
    mutationFn: async (wave: string) => {
      const res = await runUpdatesSimulation({
        data: {
          election_group_id: electionGroupId,
          party_id: partyId,
          state_ids: selectedStateIds.length > 0 ? selectedStateIds : undefined,
          max_per_state: maxPerState,
          wave,
          include_agents: includeAgents,
          include_supervisors: includeSupervisors,
          issue_rate: issueRate,
          emergency_rate: emergencyRate,
          media_attach_rate: mediaAttachRate,
          media_root_prefix: mediaRootPrefix,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Wave failed");
      }
      return res.data;
    },
    onSuccess: (data) => {
      toast.success(
        `Wave "${data.wave}" added ${data.updates_created} updates (${data.media_attached} media, ${data.issues_created} issues) in ${data.duration_ms}ms`,
      );
      appendActivity(data, "wave");
      previewQuery.refetch();
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to execute simulation wave");
    },
  });

  // Reset Mutation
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
      toast.success(
        `Wiped ${data.deleted_updates} updates and ${data.deleted_issues} issues in ${data.duration_ms}ms`,
      );
      setConfirmReset(false);
      previewQuery.refetch();
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to reset updates");
    },
  });

  // Live Drip Interval Effect (with overlap guard & automatic unmount cleanup)
  const latestScopeRef = useRef({
    electionGroupId,
    partyId,
    selectedStateIds,
    maxPerState,
    dripBatchSize,
    dripWave,
    includeAgents,
    includeSupervisors,
    issueRate,
    emergencyRate,
    mediaAttachRate,
    mediaRootPrefix,
  });
  latestScopeRef.current = {
    electionGroupId,
    partyId,
    selectedStateIds,
    maxPerState,
    dripBatchSize,
    dripWave,
    includeAgents,
    includeSupervisors,
    issueRate,
    emergencyRate,
    mediaAttachRate,
    mediaRootPrefix,
  };

  useEffect(() => {
    if (!isDripping || electionGroupId <= 0 || partyId <= 0) return;

    const runBatch = async () => {
      if (dripInFlightRef.current) return;
      dripInFlightRef.current = true;
      const cfg = latestScopeRef.current;
      try {
        const res = await runUpdatesSimulation({
          data: {
            election_group_id: cfg.electionGroupId,
            party_id: cfg.partyId,
            state_ids:
              cfg.selectedStateIds.length > 0
                ? cfg.selectedStateIds
                : undefined,
            max_per_state: cfg.maxPerState,
            limit: Math.max(1, cfg.dripBatchSize),
            wave: cfg.dripWave,
            include_agents: cfg.includeAgents,
            include_supervisors: cfg.includeSupervisors,
            issue_rate: cfg.issueRate,
            emergency_rate: cfg.emergencyRate,
            media_attach_rate: cfg.mediaAttachRate,
            media_root_prefix: cfg.mediaRootPrefix,
          },
        });
        if (res?.success && res.data) {
          const d = res.data;
          setDripTotals((prev) => ({
            batches: prev.batches + 1,
            updates: prev.updates + d.updates_created,
            media: prev.media + d.media_attached,
            issues: prev.issues + d.issues_created,
            emergencies: prev.emergencies + d.emergencies_created,
          }));
          appendActivity(d, "drip");
          if (d.updates_created === 0) {
            setIsDripping(false);
            toast.info("Drip stopped: no assigned agents/supervisors matched scope.");
          }
        } else {
          setIsDripping(false);
          toast.error(res?.message || "Live drip batch failed");
        }
      } catch (err: any) {
        setIsDripping(false);
        toast.error(err?.message || "Live drip error");
      } finally {
        dripInFlightRef.current = false;
      }
    };

    runBatch();
    const timer = setInterval(
      runBatch,
      Math.max(1, dripIntervalSec) * 1000,
    );
    return () => {
      clearInterval(timer);
    };
  }, [isDripping, dripIntervalSec, electionGroupId, partyId]);

  const preview = previewQuery.data;
  const totalSupervisors =
    (preview?.ward_supervisors ?? 0) +
    (preview?.lga_supervisors ?? 0) +
    (preview?.state_supervisors ?? 0);
  const hasNoTargets =
    preview !== undefined &&
    preview.assigned_polling_agents === 0 &&
    totalSupervisors === 0;

  return (
    <Layout>
      <PageHeader
        title="Give-Updates Simulation"
        activeTab=""
        rightComponent={
          <button
            type="button"
            onClick={() => previewQuery.refetch()}
            disabled={previewQuery.isFetching || electionGroupId <= 0 || partyId <= 0}
            className="flex h-10 items-center gap-2 rounded-xl bg-sidebar-softer px-4 text-sm font-medium text-c-80 transition hover:bg-sidebar-softer/80 hover:text-c-100 disabled:opacity-50 cursor-pointer"
          >
            <RefreshCw
              className={`size-4 ${previewQuery.isFetching ? "animate-spin" : ""}`}
            />
            <span>Refresh Coverage</span>
          </button>
        }
      />

      <div className="max-w-5xl space-y-6 py-6">
        {/* SECTION 1: Target Scope & Coverage Preview */}
        <TargetScopeSection
          electionGroupId={electionGroupId}
          setElectionGroupId={setElectionGroupId}
          partyId={partyId}
          setPartyId={setPartyId}
          selectedStateIds={selectedStateIds}
          setSelectedStateIds={setSelectedStateIds}
          maxPerState={maxPerState}
          setMaxPerState={setMaxPerState}
          mediaRootPrefix={mediaRootPrefix}
          setMediaRootPrefix={setMediaRootPrefix}
          includeAgents={includeAgents}
          setIncludeAgents={setIncludeAgents}
          includeSupervisors={includeSupervisors}
          setIncludeSupervisors={setIncludeSupervisors}
          preview={preview}
          totalSupervisors={totalSupervisors}
          hasNoTargets={hasNoTargets}
        />

        {/* SECTION 2: Instant Phase Waves & Live Drip Mode */}
        <div className="rounded-xl border border-c-15 bg-white p-6 space-y-6">
          <div>
            <h2 className="text-[16px] font-semibold text-c-100">
              2. Wave Triggers & Live Drip Mode
            </h2>
            <p className="text-[13px] text-c-50 mt-0.5">
              Fire full-phase waves across all targeted agents/supervisors, or
              drip smaller batches every few seconds to watch{" "}
              <code className="text-c-80">control-center</code> update live.
            </p>
          </div>

          {/* Probability Sliders / Inputs */}
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div>
              <label className="block text-[13px] font-medium text-c-80 mb-1">
                Issue Rate (%) — {issueRate}%
              </label>
              <input
                type="range"
                min={0}
                max={100}
                value={issueRate}
                onChange={(e) => setIssueRate(Number(e.target.value))}
                className="w-full"
              />
            </div>
            <div>
              <label className="block text-[13px] font-medium text-c-80 mb-1">
                Emergency Rate (%) — {emergencyRate}%
              </label>
              <input
                type="range"
                min={0}
                max={100}
                value={emergencyRate}
                onChange={(e) => setEmergencyRate(Number(e.target.value))}
                className="w-full"
              />
            </div>
            <div>
              <label className="block text-[13px] font-medium text-c-80 mb-1">
                Media Attach Rate (%) — {mediaAttachRate}%
              </label>
              <input
                type="range"
                min={0}
                max={100}
                value={mediaAttachRate}
                onChange={(e) => setMediaAttachRate(Number(e.target.value))}
                className="w-full"
              />
            </div>
          </div>

          {/* Instant Phase Wave Buttons */}
          <div className="space-y-2">
            <div className="text-[13px] font-medium text-c-80">
              Instant Phase Waves
            </div>
            <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
              {WAVE_BUTTONS.map((btn) => (
                <button
                  key={btn.wave}
                  type="button"
                  disabled={
                    waveMutation.isPending ||
                    electionGroupId <= 0 ||
                    partyId <= 0 ||
                    hasNoTargets ||
                    (!includeAgents && !includeSupervisors)
                  }
                  onClick={() => waveMutation.mutate(btn.wave)}
                  className={`rounded-xl border px-3.5 py-3 text-left transition disabled:opacity-50 cursor-pointer ${btn.accent ??
                    "border-c-20 bg-white hover:bg-c-5 text-c-100"
                    }`}
                >
                  <div className="text-[13px] font-semibold">{btn.label}</div>
                  <div className="text-[11px] opacity-75 mt-0.5">
                    {btn.subtitle}
                  </div>
                </button>
              ))}
            </div>
          </div>

          {/* Live Drip Controls */}
          <div className="pt-4 border-t border-c-15 space-y-3">
            <div className="flex items-center justify-between flex-wrap gap-2">
              <div>
                <div className="text-[13px] font-semibold text-c-90">
                  Live Drip Stream
                </div>
                <div className="text-[12px] text-c-50">
                  Continuously posts random batches without overlapping requests.
                </div>
              </div>
              {isDripping && (
                <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 border border-emerald-200 px-3 py-1 text-[12px] font-medium text-emerald-700">
                  <span className="size-2 rounded-full bg-emerald-500 animate-pulse" />
                  Dripping · {dripTotals.batches} batches ·{" "}
                  {dripTotals.updates} updates
                </span>
              )}
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-4 gap-3 items-end">
              <div>
                <label className="block text-[12px] font-medium text-c-70 mb-1">
                  Batch Size
                </label>
                <input
                  type="number"
                  min={1}
                  max={500}
                  value={dripBatchSize}
                  disabled={isDripping}
                  onChange={(e) =>
                    setDripBatchSize(Math.max(1, Number(e.target.value) || 25))
                  }
                  className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px]"
                />
              </div>

              <div>
                <label className="block text-[12px] font-medium text-c-70 mb-1">
                  Interval (seconds)
                </label>
                <input
                  type="number"
                  min={1}
                  max={60}
                  value={dripIntervalSec}
                  disabled={isDripping}
                  onChange={(e) =>
                    setDripIntervalSec(
                      Math.max(1, Number(e.target.value) || 3),
                    )
                  }
                  className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px]"
                />
              </div>

              <div>
                <label className="block text-[12px] font-medium text-c-70 mb-1">
                  Drip Wave
                </label>
                <select
                  value={dripWave}
                  disabled={isDripping}
                  onChange={(e) => setDripWave(e.target.value)}
                  className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[13px]"
                >
                  <option value="mixed">Mixed Election Day</option>
                  <option value="arrival">Arrival</option>
                  <option value="setup">Setup</option>
                  <option value="active">Active Voting</option>
                  <option value="issues_surge">Issues & Emergencies</option>
                  <option value="counting">Counting & Sorting</option>
                  <option value="results_declared">Results Declared</option>
                  <option value="collation">Supervisor Collation</option>
                </select>
              </div>

              <div>
                {!isDripping ? (
                  <button
                    type="button"
                    disabled={
                      electionGroupId <= 0 ||
                      partyId <= 0 ||
                      hasNoTargets ||
                      (!includeAgents && !includeSupervisors)
                    }
                    onClick={() => {
                      setDripTotals({
                        batches: 0,
                        updates: 0,
                        media: 0,
                        issues: 0,
                        emergencies: 0,
                      });
                      setIsDripping(true);
                    }}
                    className="w-full flex items-center justify-center gap-2 rounded-lg bg-c-100 px-4 py-2 text-[13px] font-semibold text-white hover:bg-c-90 disabled:opacity-50 cursor-pointer"
                  >
                    <Play className="size-3.5" />
                    <span>Start Live Drip</span>
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={() => {
                      setIsDripping(false);
                      previewQuery.refetch();
                    }}
                    className="w-full flex items-center justify-center gap-2 rounded-lg bg-red-600 px-4 py-2 text-[13px] font-semibold text-white hover:bg-red-700 cursor-pointer"
                  >
                    <Square className="size-3.5" />
                    <span>Stop Live Drip</span>
                  </button>
                )}
              </div>
            </div>
          </div>

          {/* Activity Log */}
          {activityLog.length > 0 && (
            <div className="pt-4 border-t border-c-15 space-y-2">
              <div className="text-[13px] font-medium text-c-80">
                Recent Simulation Activity
              </div>
              <div className="max-h-52 overflow-y-auto rounded-lg border border-c-15 divide-y divide-c-15 text-[12px]">
                {activityLog.map((entry) => (
                  <div
                    key={entry.id}
                    className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 bg-white"
                  >
                    <div className="flex items-center gap-2">
                      <span className="text-c-40 font-mono">
                        {entry.timestamp}
                      </span>
                      <span className="rounded bg-c-10 px-1.5 py-0.5 font-medium text-c-90">
                        {entry.mode === "drip" ? "DRIP" : "WAVE"} · {entry.wave}
                      </span>
                    </div>
                    <div className="flex items-center gap-3 text-c-70">
                      <span>
                        <strong className="text-c-100">
                          {entry.updates_created}
                        </strong>{" "}
                        updates
                      </span>
                      <span>
                        <strong className="text-c-100">
                          {entry.media_attached}
                        </strong>{" "}
                        media
                      </span>
                      <span>
                        <strong className="text-c-100">
                          {entry.issues_created}
                        </strong>{" "}
                        issues
                      </span>
                      <span>
                        <strong className="text-red-600">
                          {entry.emergencies_created}
                        </strong>{" "}
                        emergencies
                      </span>
                      <span className="text-c-40 font-mono">
                        {entry.duration_ms}ms
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* SECTION 3: Reset Demo Updates */}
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
              disabled={electionGroupId <= 0 || partyId <= 0 || isDripping}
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
      </div>
    </Layout>
  );
}
