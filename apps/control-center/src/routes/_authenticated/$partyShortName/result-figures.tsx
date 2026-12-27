/**
 * @file Result Figures Layout Route
 * @description Shared layout for Result Figures subroutes (Overview, Candidates, Electoral units, Operations).
 */

import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { Button } from "@repo/ui/components/button";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity, BarChart3, RefreshCw } from "lucide-react";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS } from "#/lib/config";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-figures")({
  head: () => getPageHeader({
    title: "Result Figures",
  }),
  component: ResultFiguresLayout,
});

// Tabs at the top of Result Figures
const RESULT_FIGURES_TABS = [
  { label: "Overview", slug: "" },
  { label: "Candidates", slug: "candidates" },
  { label: "Electoral units", slug: "electoral-units" },
  { label: "Operations", slug: "operations" },
];

// Shared page shell for Result Figures
function ResultFiguresLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();
  const queryClient = useQueryClient();
  const [isRefreshing, setIsRefreshing] = useState(false);
  const displayParty = party?.short_name || "Party";
  const basePath = `/${party?.short_name?.toLowerCase()}/result-figures`;

  // Mark all result-figures queries stale and refetch only the currently active view
  const handleRefresh = async () => {
    if (isRefreshing) return;
    setIsRefreshing(true);

    try {
      await Promise.all(
        Object.values(QUERY_KEYS.resultFigures).map((queryKey) =>
          queryClient.invalidateQueries({ queryKey, refetchType: "active" }),
        ),
      );
    } finally {
      setIsRefreshing(false);
    }
  };

  // Strip trailing slash so route matching stays consistent
  const normalizedPath = pathname.replace(/\/$/, "");

  // Check if the URL is currently on candidates, electoral-units, or operations (if not, Overview will be active)
  const hasActiveSubTab = RESULT_FIGURES_TABS.some(
    (tab) => tab.slug !== "" && normalizedPath.endsWith(`/${tab.slug}`),
  );

  // Build tab items with full URLs and active state for the tab bar
  const tabs: ScrollableTabItem[] = RESULT_FIGURES_TABS.map((tab) => {
    const href = tab.slug ? `${basePath}/${tab.slug}` : basePath;
    // Highlight Overview when no sub-tab is active; otherwise highlight the matching sub-tab
    const isActive = tab.slug === "" ? !hasActiveSubTab : normalizedPath.endsWith(`/${tab.slug}`);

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
      {/* Page header banner (hidden for now) */}
      <div className="hidden bg-card border border-border rounded-2xl p-6 shadow-xs">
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

      {/* Tabs bar and refresh button */}
      <div className="flex flex-wrap items-center justify-between gap-3 mt5 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Result figures views"
        />

        <Button
          type="button"
          variant="black"
          onClick={handleRefresh}
          disabled={isRefreshing}
          className="gap-1.5 rounded-lg h-8 px-3 text-xs"
        >
          <RefreshCw className={`size-3.5 ${isRefreshing ? "animate-spin" : ""}`} />
          <span>Refresh Results</span>
        </Button>
      </div>

      {/* Render the active tab page */}
      <Outlet />
    </div>
  );
}
