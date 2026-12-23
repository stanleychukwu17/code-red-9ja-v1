/**
 * @file Situation Room Master Overview
 * @description Real-time command dashboard showing live collation progress, agent check-in telemetry,
 * vote aggregates, and high-priority field incidents for the selected party.
 * Supports both Light and Dark themes.
 */

import { useState, useEffect } from "react";
import { createFileRoute, Link, useParams } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";
import { APP_URL } from "#/lib/config";
import { ArrowRight, Flame } from "lucide-react";

export const Route = createFileRoute("/_authenticated/$partyShortName/home")({
  head: () => getPageHeader({
    title: "Situation Room Command",
  }),
  component: SituationRoomHome,
});

type StatItem = {
  label: string;
  value: string;
  percent?: string;
};

const OVERVIEW_STATS: StatItem[] = [
  { label: "Total PUs", value: "0" },
  { label: "Total PUs with Agents", value: "0", percent: "(0%)" },
  { label: "Election started in", value: "0", percent: "(0%)" },
  { label: "Avg. Election Start Time", value: "-" },
  { label: "Election ended in", value: "0", percent: "(0%)" },
  { label: "Avg. Election End Time", value: "-" },
  { label: "Total Final Result Expected", value: "0" },
  { label: "Total Final Result Uploaded", value: "0", percent: "(0%)" },
  { label: "PU with 1 or more Uploaded Result", value: "0", percent: "(0%)" },
  { label: "PU with Complete Result", value: "0", percent: "(0%)" },
  { label: "Total Agents", value: "0" },
  { label: "Agents in Attendance", value: "0", percent: "(0%)" },
];

function StatCard({ stat }: { stat: StatItem }) {
  return (
    <div className="p-4 rounded-2xl bg-card border border-border flex flex-col justify-between gap-2 shadow-xs">
      <span className="text-xs font-medium text-muted-foreground">{stat.label}</span>
      <div className="flex items-baseline gap-1.5">
        <span className="text-2xl font-black text-foreground tabular-nums">{stat.value}</span>
        {stat.percent && (
          <span className="text-xs font-medium text-muted-foreground tabular-nums">
            {stat.percent}
          </span>
        )}
      </div>
    </div>
  );
}

function SituationRoomHome() {
  const { partyShortName } = useParams({ from: "/_authenticated/$partyShortName/home" });
  const { party } = useUserParty();
  const [seconds, setSeconds] = useState(0);

  useEffect(() => {
    const interval = setInterval(() => setSeconds((s) => s + 1), 1000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="space-y-6">
      {/* Election Operations Overview Stats */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
        {OVERVIEW_STATS.map((stat) => (
          <StatCard key={stat.label} stat={stat} />
        ))}
      </div>

      {/* Main Grid: Waterfall Progression & Priority Incidents */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Waterfall Progression Summary (2 cols) */}
        <div className="lg:col-span-2 rounded-2xl bg-card border border-border p-5 space-y-5 shadow-xs">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-base font-bold text-foreground">Collation Waterfall Progress</h2>
              <p className="text-xs text-muted-foreground">Form tier aggregation status across administrative levels</p>
            </div>
            <Link
              to={APP_URL.controlCenter.collationResults(partyShortName)}
              className="text-xs font-semibold text-primary hover:underline flex items-center gap-1"
            >
              <span>View Waterfall Details</span>
              <ArrowRight className="size-3.5" />
            </Link>
          </div>

          <div className="space-y-3">
            {/* PU (EC8A) */}
            <div className="p-3.5 rounded-xl bg-muted/40 border border-border flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <span className="font-mono text-xs px-2 py-1 rounded bg-muted text-emerald-700 dark:text-emerald-400 font-bold border border-border">
                  EC8A
                </span>
                <div>
                  <h4 className="text-xs font-bold text-foreground">Polling Unit Results</h4>
                  <p className="text-[11px] text-muted-foreground">120,962 of 176,846 collected</p>
                </div>
              </div>
              <div className="text-right">
                <span className="text-xs font-mono font-bold text-emerald-600 dark:text-emerald-400">68.4%</span>
                <span className="text-[10px] text-muted-foreground block">Uploaded by PU Agents</span>
              </div>
            </div>

            {/* Ward (EC8B) */}
            <div className="p-3.5 rounded-xl bg-muted/40 border border-border flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <span className="font-mono text-xs px-2 py-1 rounded bg-muted text-sky-700 dark:text-sky-400 font-bold border border-border">
                  EC8B
                </span>
                <div>
                  <h4 className="text-xs font-bold text-foreground">Ward Collation Totals</h4>
                  <p className="text-[11px] text-muted-foreground">5,810 of 8,809 wards reconciled</p>
                </div>
              </div>
              <div className="text-right">
                <span className="text-xs font-mono font-bold text-sky-600 dark:text-sky-400">65.9%</span>
                <span className="text-[10px] text-muted-foreground block">Verified by Ward Agents</span>
              </div>
            </div>

            {/* LGA (EC8C) */}
            <div className="p-3.5 rounded-xl bg-muted/40 border border-border flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <span className="font-mono text-xs px-2 py-1 rounded bg-muted text-indigo-700 dark:text-indigo-400 font-bold border border-border">
                  EC8C
                </span>
                <div>
                  <h4 className="text-xs font-bold text-foreground">LGA Collation Totals</h4>
                  <p className="text-[11px] text-muted-foreground">412 of 774 LGAs reconciled</p>
                </div>
              </div>
              <div className="text-right">
                <span className="text-xs font-mono font-bold text-indigo-600 dark:text-indigo-400">53.2%</span>
                <span className="text-[10px] text-muted-foreground block">In Progress</span>
              </div>
            </div>

            {/* State (EC8D) */}
            <div className="p-3.5 rounded-xl bg-muted/40 border border-border flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <span className="font-mono text-xs px-2 py-1 rounded bg-muted text-amber-700 dark:text-amber-400 font-bold border border-border">
                  EC8D
                </span>
                <div>
                  <h4 className="text-xs font-bold text-foreground">State Collation Totals</h4>
                  <p className="text-[11px] text-muted-foreground">11 of 37 States declared</p>
                </div>
              </div>
              <div className="text-right">
                <span className="text-xs font-mono font-bold text-amber-600 dark:text-amber-400">29.7%</span>
                <span className="text-[10px] text-muted-foreground block">State Returning Officers</span>
              </div>
            </div>

            {/* Final Declaration (EC8E) */}
            <div className="p-3.5 rounded-xl bg-muted/40 border border-border flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <span className="font-mono text-xs px-2 py-1 rounded bg-muted text-purple-700 dark:text-purple-400 font-bold border border-border">
                  EC8E
                </span>
                <div>
                  <h4 className="text-xs font-bold text-foreground">Final Declaration &amp; Certificate</h4>
                  <p className="text-[11px] text-muted-foreground">Awaiting national collation convergence</p>
                </div>
              </div>
              <div className="text-right">
                <span className="text-xs font-mono font-bold text-muted-foreground">Pending</span>
                <span className="text-[10px] text-muted-foreground block">Chief Electoral Officer</span>
              </div>
            </div>
          </div>
        </div>

        {/* Live Incident & SOS Feed (1 col) */}
        <div className="rounded-2xl bg-card border border-border p-5 space-y-4 flex flex-col justify-between shadow-xs">
          <div>
            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center gap-2">
                <Flame className="size-4 text-red-500 animate-bounce" />
                <h2 className="text-base font-bold text-foreground">Incident Stream</h2>
              </div>
              <Link
                to={APP_URL.controlCenter.incidents(partyShortName)}
                className="text-xs font-semibold text-muted-foreground hover:text-foreground"
              >
                All (23)
              </Link>
            </div>

            <div className="space-y-3">
              <div className="p-3 rounded-xl bg-red-500/10 border border-red-500/20 space-y-1">
                <div className="flex items-center justify-between">
                  <span className="text-[10px] font-bold text-red-600 dark:text-red-400 uppercase tracking-wide">
                    CRITICAL &bull; BVAS Failure
                  </span>
                  <span className="text-[10px] font-mono text-muted-foreground">10m ago</span>
                </div>
                <p className="text-xs font-semibold text-foreground">Kano &bull; Fagge &bull; Ward 03 &bull; PU 012</p>
                <p className="text-[11px] text-muted-foreground">
                  BVAS camera failing to verify fingerprints; PO refusing manual backup.
                </p>
              </div>

              <div className="p-3 rounded-xl bg-amber-500/10 border border-amber-500/20 space-y-1">
                <div className="flex items-center justify-between">
                  <span className="text-[10px] font-bold text-amber-600 dark:text-amber-400 uppercase tracking-wide">
                    WARNING &bull; Delayed Materials
                  </span>
                  <span className="text-[10px] font-mono text-muted-foreground">24m ago</span>
                </div>
                <p className="text-xs font-semibold text-foreground">Lagos &bull; Alimosho &bull; Ward 05 &bull; PU 008</p>
                <p className="text-[11px] text-muted-foreground">
                  INEC officials arrived 2 hours late; party agents on ground awaiting ballot delivery.
                </p>
              </div>

              <div className="p-3 rounded-xl bg-muted/60 border border-border space-y-1">
                <div className="flex items-center justify-between">
                  <span className="text-[10px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wide">
                    AUDIT &bull; Result Sheet Flag
                  </span>
                  <span className="text-[10px] font-mono text-muted-foreground">38m ago</span>
                </div>
                <p className="text-xs font-semibold text-foreground">Rivers &bull; Port Harcourt &bull; Ward 02 &bull; PU 004</p>
                <p className="text-[11px] text-muted-foreground">
                  Agent uploaded EC8A copy has smudge on APC/PDP totals; awaiting high-res photo.
                </p>
              </div>
            </div>
          </div>

          <div className="pt-2">
            <Link
              to={APP_URL.controlCenter.incidents(partyShortName)}
              className="w-full py-2.5 rounded-xl bg-muted hover:bg-muted/80 text-foreground text-xs font-bold text-center block transition-colors border border-border"
            >
              Open Incident Triage Desk
            </Link>
          </div>
        </div>
      </div>

      {/* Top War Room Ticker */}
      <div className="bg-card border border-border rounded-2xl p-4 flex flex-col md:flex-row items-center justify-between gap-4 shadow-xs">
        <div className="flex items-center gap-3">
          <div className="size-3 rounded-full bg-emerald-500 animate-ping" />
          <span className="font-mono text-xs font-bold text-emerald-700 dark:text-emerald-400 uppercase tracking-widest">
            HEADQUARTERS SITUATION ROOM &bull; {party?.short_name || partyShortName.toUpperCase()} COMMAND WALL
          </span>
        </div>

        <div className="flex items-center gap-6 font-mono text-xs text-muted-foreground">
          <div>
            POLLING STATUS: <span className="text-foreground font-bold">CLOSE OF POLL / COLLATION ACTIVE</span>
          </div>
          <div>
            UPTIME: <span className="text-emerald-600 dark:text-emerald-400 font-bold">{Math.floor(seconds / 60)}m {seconds % 60}s</span>
          </div>
        </div>
      </div>

      {/* Giant Wall Display Metric Tiles */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div className="p-6 rounded-3xl bg-card border border-border text-center space-y-1 shadow-xs">
          <span className="text-xs uppercase tracking-wider text-muted-foreground font-bold block">
            National PU Reporting
          </span>
          <p className="text-5xl lg:text-6xl font-black text-emerald-600 dark:text-emerald-400 tracking-tight font-mono">
            68.4%
          </p>
          <span className="text-xs text-muted-foreground font-mono">120,962 / 176,846 Units</span>
        </div>

        <div className="p-6 rounded-3xl bg-card border border-border text-center space-y-1 shadow-xs">
          <span className="text-xs uppercase tracking-wider text-muted-foreground font-bold block">
            Agent Coverage Active
          </span>
          <p className="text-5xl lg:text-6xl font-black text-sky-600 dark:text-sky-400 tracking-tight font-mono">
            94.1%
          </p>
          <span className="text-xs text-muted-foreground font-mono">166,412 Agents on Ground</span>
        </div>

        <div className="p-6 rounded-3xl bg-card border border-border text-center space-y-1 shadow-xs">
          <span className="text-xs uppercase tracking-wider text-muted-foreground font-bold block">
            Discrepancy Audit Queue
          </span>
          <p className="text-5xl lg:text-6xl font-black text-amber-600 dark:text-amber-400 tracking-tight font-mono">
            142
          </p>
          <span className="text-xs text-muted-foreground font-mono">INEC vs EC8A Divergences</span>
        </div>

        <div className="p-6 rounded-3xl bg-card border border-border text-center space-y-1 shadow-xs">
          <span className="text-xs uppercase tracking-wider text-muted-foreground font-bold block">
            Active Incidents
          </span>
          <p className="text-5xl lg:text-6xl font-black text-red-600 dark:text-red-400 tracking-tight font-mono">
            23
          </p>
          <span className="text-xs text-muted-foreground font-mono">4 Critical BVAS/Security</span>
        </div>
      </div>

      {/* Battleground State Heatmap / Tallies */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {[
          { state: "Lagos", pus: "11,200 / 13,325", pct: 84, lead: "Leading (+82k)", color: "emerald" },
          { state: "Kano", pus: "9,840 / 11,222", pct: 87, lead: "Tight Contest (-12k)", color: "amber" },
          { state: "Rivers", pus: "4,210 / 6,866", pct: 61, lead: "Leading (+44k)", color: "emerald" },
          { state: "Kaduna", pus: "6,940 / 8,012", pct: 86, lead: "Leading (+18k)", color: "emerald" },
          { state: "Oyo", pus: "5,800 / 6,390", pct: 90, lead: "Leading (+65k)", color: "emerald" },
          { state: "FCT Abuja", pus: "2,822 / 2,822", pct: 100, lead: "Declared Won (+120k)", color: "emerald" },
        ].map((item) => (
          <div key={item.state} className="p-5 rounded-2xl bg-card border border-border space-y-3 shadow-xs">
            <div className="flex items-center justify-between">
              <span className="text-lg font-extrabold text-foreground">{item.state}</span>
              <span className="font-mono text-xs font-bold text-emerald-600 dark:text-emerald-400">{item.pct}%</span>
            </div>
            <div className="w-full bg-muted rounded-full h-2 overflow-hidden">
              <div className="bg-emerald-500 h-2 rounded-full" style={{ width: `${item.pct}%` }} />
            </div>
            <div className="flex justify-between items-center text-xs text-muted-foreground font-mono">
              <span>{item.pus} PUs</span>
              <span className="font-bold text-foreground">{item.lead}</span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
