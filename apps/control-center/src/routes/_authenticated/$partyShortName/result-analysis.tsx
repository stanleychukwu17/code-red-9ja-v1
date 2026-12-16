import { createFileRoute, Outlet, useLocation } from "@tanstack/react-router";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { Activity } from "lucide-react";
import { ResultAnalysisSummaryHeader } from "#/components/result-analysis/ResultAnalysisSummaryHeader";
import { useElection } from "#/hooks/useElection";
import { useUserParty } from "#/hooks/useUserParty";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis")({
  head: () => getPageHeader({
    title: "Result Analysis | Free9ja Control Center",
  }),
  component: ResultAnalysisLayout,
});

function ResultAnalysisLayout() {
  const { pathname } = useLocation();
  const { party } = useUserParty();
  const { selectedElection } = useElection();
  const displayParty = party?.short_name || "Party";
  const basePath = `/${party?.short_name?.toLowerCase()}/result-analysis`;

  const spreadTabLabel =
    selectedElection?.scope === "nationwide"
      ? "25% in 24 States"
      : selectedElection?.scope === "state"
        ? "25% in 2/3 LGAs"
        : null;

  const analysisLinks = [
    { label: "Overview", slug: "" },
    ...(spreadTabLabel ? [{ label: spreadTabLabel, slug: "spread-threshold" }] : []),
    { label: "Flagged & Lost", slug: "flagged-lost" },
    { label: "INEC Mismatches", slug: "mismatches" },
    { label: "Over-Voting & Violations", slug: "over-voting" },
    { label: "Issues & Suppression", slug: "issues-lost" },
    { label: "AI Outcome", slug: "ai-outcome" },
  ];

  const normalizedPath = pathname.replace(/\/$/, "");
  const tabs: ScrollableTabItem[] = analysisLinks.map((tab) => {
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
      <ResultAnalysisSummaryHeader displayParty={displayParty} />

      <div className="flex flex-wrap items-center justify-between gap-3 mt-10 mb-7">
        <ScrollableNavTabs
          tabs={tabs}
          ariaLabel="Result analysis views"
        />
      </div>

      <Outlet />
    </div>
  );
}
