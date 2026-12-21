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
