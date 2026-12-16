import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/ai-outcome")({
  head: () => getPageHeader({
    title: "AI Outcome | Result Analysis",
  }),
  component: AIOutcomePage,
});

function AIOutcomePage() {
  return (
    <ResultAnalysisTabShell
      title="AI Outcome Forecast"
      description="AI-assisted projection of the most likely outcome, win paths, and disputed-vote recovery scenarios"
      emptyPrompt="Please select an election from the filter bar above to run AI outcome analysis."
      placeholderText="AI election outcome analysis and scenario simulator will appear here."
    />
  );
}
