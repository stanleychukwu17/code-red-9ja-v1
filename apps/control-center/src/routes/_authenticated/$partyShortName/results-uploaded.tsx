/**
 * @file Results Uploaded Layout Route
 * @description Shared layout for Results Uploaded subroutes.
 */

import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity } from "lucide-react";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";
import { ResultsUploadSummaryHeader } from "#/components/results-uploaded/ResultsUploadSummaryHeader";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded")({
  head: () => getPageHeader({ title: "Results Uploaded" }),
  component: ResultsUploadedLayout,
});

// Sub-navigation tabs under /$partyShortName/results-uploaded (empty slug maps to the index route)
const RESULT_SUB_LINKS = [
  { label: "Pu Agents uploaded", slug: "" },
  { label: "Agents not uploaded", slug: "agents-not-uploaded" },
  { label: "Agent upload & Inec mismatch", slug: "mismatch" },
  { label: "Agent uploads Flagged", slug: "agents-flagged" },
  { label: "Polling unit canceled", slug: "canceled" },
  { label: "Inec uploaded", slug: "inec-uploaded" },
  { label: "inec not uploaded", slug: "inec-not-uploaded" },
  { label: "Inec uploads Flagged", slug: "inec-flagged" },
];

function ResultsUploadedLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();
  const displayParty = party?.short_name || "Party";
  const basePath = `/${party?.short_name?.toLowerCase()}/results-uploaded`;

  // Strip trailing slash so route matching stays consistent
  const normalizedPath = pathname.replace(/\/$/, "");

  // Build scrollable sub-navigation tabs and highlight the active route
  const tabs: ScrollableTabItem[] = RESULT_SUB_LINKS.map((tab) => {
    const href = tab.slug ? `${basePath}/${tab.slug}` : basePath;
    const isActive = normalizedPath === href || (tab.slug !== "" && normalizedPath.endsWith(`/${tab.slug}`));

    return {
      id: tab.slug || "pu-agents-uploaded",
      path: tab.slug || undefined,
      label: tab.label,
      href,
      isActive,
      icon: isActive ? Activity : undefined,
    };
  });

  return (
    <div className="space-y-6 max-w-500 mx-auto pb-30">
      <ResultsUploadSummaryHeader displayParty={displayParty} />

      {/* Navbar */}
      <div className="flex flex-wrap items-center justify-between gap-3 mt-17 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Results uploaded views"
        />
      </div>

      <Outlet />
    </div >
  );
}
