import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/issues-lost")({
  head: () => getPageHeader({
    title: "Issues & Suppression | Result Analysis",
  }),
  component: IssuesLostPage,
});

function IssuesLostPage() {
  return (
    <ResultAnalysisTabShell
      title="Issues & Suppression"
      description="Polling units with reported field issues where the party lost, plus cancelled PUs in strongholds"
      emptyPrompt="Please select an election from the filter bar above to view issue-linked losses."
      placeholderText="Field incidents correlated with lost PUs and cancelled stronghold PUs will appear here."
    />
  );
}
