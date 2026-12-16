import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/flagged-lost")({
  head: () => getPageHeader({
    title: "Flagged & Lost | Result Analysis",
  }),
  component: FlaggedLostPage,
});

function FlaggedLostPage() {
  return (
    <ResultAnalysisTabShell
      title="Flagged & Lost Polling Units"
      description="Disputed or flagged polling units where the party lost, plus clean agent vs. flagged INEC counts"
      emptyPrompt="Please select an election from the filter bar above to view flagged & lost polling units."
      placeholderText="Flagged & lost polling units and clean-agent vs. flagged-INEC breakdown will appear here."
    />
  );
}
