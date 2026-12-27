/**
 * @file Collation Results Layout Route
 * @description Shared layout for Collation Results (EC8B, EC8C, EC8D) subroutes.
 */

import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity } from "lucide-react";
import { CollationSummaryCards } from "#/components/collation-results/CollationSummaryCards";
import { useUserParty } from "#/hooks/useUserParty";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results")({
  head: () => getPageHeader({ title: "Collation Results" }),
  component: CollationResultsLayout,
});

// Sub-navigation tabs under /$partyShortName/collation-results (empty slug maps to the index route)
const COLLATION_SUB_LINKS = [
  { label: "Overview", slug: "" },
  { label: "Ward (EC8B)", slug: "ward" },
  { label: "LGA (EC8C)", slug: "lga" },
  { label: "State (EC8D)", slug: "state" },
  { label: "Agents ward sum", slug: "ward-sum" },
  { label: "Agent lga sum", slug: "lga-sum" },
  { label: "Agent state sum", slug: "state-sum" },
];

// Shared page layout with summary cards and tabs for collation results.
function CollationResultsLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();

  // Main URL path for these collation tabs.
  const basePath = `/${party?.short_name?.toLowerCase()}/collation-results`;

  // Strip trailing slash so route matching stays consistent
  const normalizedPath = pathname.replace(/\/$/, "");

  // Check if the URL is currently on ward, lga, or state (if not, Overview will be active)
  const hasActiveSubTab = COLLATION_SUB_LINKS.some(
    (tab) => tab.slug !== "" && normalizedPath.endsWith(`/${tab.slug}`),
  );

  // Build tab items with full URLs and active state for the tab bar
  const tabs: ScrollableTabItem[] = COLLATION_SUB_LINKS.map((tab) => {
    const href = tab.slug ? `${basePath}/${tab.slug}` : basePath;

    // Highlight Overview when no sub-tab is active; otherwise highlight the matching sub-tab
    const isActive = tab.slug === "" ? !hasActiveSubTab : normalizedPath.endsWith(`/${tab.slug}`);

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
      <CollationSummaryCards />

      <div className="flex flex-wrap items-center justify-between gap-3 mt-12 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Collation results views"
        />
      </div>

      <Outlet />
    </div>
  );
}
