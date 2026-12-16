import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/mismatches")({
  head: () => getPageHeader({
    title: "INEC Mismatches | Result Analysis",
  }),
  component: MismatchesAnalysisPage,
});

function MismatchesAnalysisPage() {
  return (
    <ResultAnalysisTabShell
      title="INEC Mismatches & Vote Swing"
      description="Polling units where agent EC8A differs from INEC IReV, highlighting where the party lost"
      emptyPrompt="Please select an election from the filter bar above to view INEC mismatch analysis."
      placeholderText="Mismatch vote-delta ranking, losses caused by INEC variance, and missing IReV uploads will appear here."
    />
  );
}
