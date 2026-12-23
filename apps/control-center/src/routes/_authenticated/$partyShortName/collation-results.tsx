/**
 * @file Collation Results Layout Route
 * @description Shared layout for Collation Results (EC8B, EC8C, EC8D) subroutes.
 */

import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity } from "lucide-react";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results")({
  head: () => getPageHeader({ title: "Collation Results" }),
  component: CollationResultsLayout,
});

// Sub-navigation tabs under /$partyShortName/collation-results (empty slug maps to the index route)
const COLLATION_SUB_LINKS = [
  { label: "All Collation Sheets", slug: "" },
  { label: "Ward (EC8B)", slug: "ward" },
  { label: "LGA (EC8C)", slug: "lga" },
  { label: "State (EC8D)", slug: "state" },
];

const COLLATION_TIERS = [
  {
    code: "EC8A",
    tier: "Polling Unit",
    total: 176846,
    processed: 120962,
    pending: 55884,
    pct: 68.4,
    officer: "Presiding Officer (PO)",
  },
  {
    code: "EC8B",
    tier: "Ward Collation",
    total: 8809,
    processed: 5810,
    pending: 2999,
    pct: 65.9,
    officer: "Ward Collation Officer (WCO)",
  },
  {
    code: "EC8C",
    tier: "LGA Collation",
    total: 774,
    processed: 412,
    pending: 362,
    pct: 53.2,
    officer: "LGA Collation Officer (LGACO)",
  },
  {
    code: "EC8D",
    tier: "State Collation",
    total: 37,
    processed: 11,
    pending: 26,
    pct: 29.7,
    officer: "State Returning Officer (SRO)",
  },
  {
    code: "EC8E",
    tier: "Final Declaration",
    total: 1,
    processed: 0,
    pending: 1,
    pct: 0,
    officer: "Chief Electoral Commissioner / Returning Officer",
  },
];

function CollationResultsLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();
  const basePath = `/${party?.short_name?.toLowerCase()}/collation-results`;

  // Strip trailing slash so route matching stays consistent
  const normalizedPath = pathname.replace(/\/$/, "");

  const tabs: ScrollableTabItem[] = COLLATION_SUB_LINKS.map((tab) => {
    const href = tab.slug ? `${basePath}/${tab.slug}` : basePath;
    const isActive = normalizedPath === href || (tab.slug !== "" && normalizedPath.endsWith(`/${tab.slug}`));

    return {
      id: tab.slug || "all-collation-results",
      path: tab.slug || undefined,
      label: tab.label,
      href,
      isActive,
      icon: isActive ? Activity : undefined,
    };
  });

  return (
    <div className="space-y-6 max-w-500 mx-auto pb-30">
      {/* Waterfall Cards */}
      <div className="grid grid-cols-1 md:grid-cols-5 gap-3">
        {COLLATION_TIERS.map((tier) => (
          <div
            key={tier.code}
            className="p-4 rounded-2xl bg-card border border-border space-y-3 shadow-xs"
          >
            <div className="flex items-center justify-between">
              <span className="font-mono text-sm font-black text-foreground px-2 py-0.5 rounded bg-muted border border-border">
                {tier.code}
              </span>
              <span className="text-xs font-mono font-bold text-emerald-600 dark:text-emerald-400">{tier.pct}%</span>
            </div>
            <div>
              <h3 className="text-sm font-bold text-foreground">{tier.tier}</h3>
              <p className="text-[10px] text-muted-foreground line-clamp-1">{tier.officer}</p>
            </div>
            <div className="w-full bg-muted rounded-full h-1.5 overflow-hidden">
              <div className="bg-emerald-500 h-1.5 rounded-full" style={{ width: `${tier.pct}%` }} />
            </div>
            <div className="flex justify-between text-[11px] text-muted-foreground font-mono">
              <span>{tier.processed.toLocaleString()} done</span>
              <span className="text-muted-foreground/80">{tier.pending.toLocaleString()} left</span>
            </div>
          </div>
        ))}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Collation results views"
        />
      </div>

      <Outlet />
    </div>
  );
}
