import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/over-voting")({
  head: () => getPageHeader({
    title: "Over-Voting & Violations | Result Analysis",
  }),
  component: OverVotingPage,
});

function OverVotingPage() {
  return (
    <ResultAnalysisTabShell
      title="Over-Voting & Math Violations"
      description="BVAS breaches (votes cast > accredited), unsigned INEC sheets, and PU-to-collation drift"
      emptyPrompt="Please select an election from the filter bar above to view over-voting and math violations."
      placeholderText="Over-voting PUs, unsigned/invalid sheets, and collation drift breakdown will appear here."
    />
  );
}
