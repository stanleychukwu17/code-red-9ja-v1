/**
 * @file Result Figures Layout Route
 * @description Shared layout for Result Figures subroutes (Overview, Candidates, Electoral units, Operations).
 */

import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity, BarChart3 } from "lucide-react";
import { useUserParty } from "#/hooks/useUserParty";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-figures")({
  head: () => getPageHeader({
    title: "Result Figures",
  }),
  component: ResultFiguresLayout,
});

const RESULT_FIGURES_TABS = [
  { label: "Overview", slug: "" },
  { label: "Candidates", slug: "candidates" },
  { label: "Electoral units", slug: "electoral-units" },
  { label: "Operations", slug: "operations" },
];

function ResultFiguresLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();
  const displayParty = party?.short_name || "Party";
  const basePath = `/${party?.short_name?.toLowerCase()}/result-figures`;

  const normalizedPath = pathname.replace(/\/$/, "");

  const tabs: ScrollableTabItem[] = RESULT_FIGURES_TABS.map((tab) => {
    const href = tab.slug ? `${basePath}/${tab.slug}` : basePath;
    const isActive =
      normalizedPath === href || (tab.slug !== "" && normalizedPath.endsWith(`/${tab.slug}`));

    return {
      id: tab.slug || "overview",
      path: tab.slug || undefined,
      label: tab.label,
      href,
      isActive,
      icon: isActive ? Activity : undefined,
    };
  });

  return (
    <div className="space-y-6 max-w-500 mx-auto pb-30">
      <div className="bg-card border border-border rounded-2xl p-6 shadow-xs">
        <div className="flex items-center gap-3">
          <div className="p-2.5 rounded-xl bg-primary/10 text-primary">
            <BarChart3 className="size-5" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-foreground">Result Figures</h1>
            <p className="text-sm text-muted-foreground">
              {displayParty} &bull; Vote tallies, electoral unit breakdowns, and collation figures.
            </p>
          </div>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 mt-10 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Result figures views"
        />
      </div>

      <Outlet />
    </div>
  );
}
