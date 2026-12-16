import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/")({
  head: () => getPageHeader({
    title: "Overview | Result Analysis",
  }),
  component: ResultAnalysisOverviewPage,
});

function ResultAnalysisOverviewPage() {
  return (
    <ResultAnalysisTabShell
      title="Result Analysis Overview"
      description="Executive scorecard of clean agent EC8As, INEC discrepancies, over-voting, and tribunal triggers"
      emptyPrompt="Please select an election from the filter bar above to view result analysis."
      placeholderText="Overview scorecard and margin-of-lead breakdown will appear here."
    />
  );
}
