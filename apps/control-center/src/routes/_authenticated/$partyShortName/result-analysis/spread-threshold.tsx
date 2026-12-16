import { createFileRoute } from "@tanstack/react-router";
import { ResultAnalysisTabShell } from "#/components/result-analysis/ResultAnalysisTabShell";
import { useElection } from "#/hooks/useElection";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-analysis/spread-threshold")({
  head: () => getPageHeader({
    title: "25% Spread Tracker | Result Analysis",
  }),
  component: SpreadThresholdPage,
});

function SpreadThresholdPage() {
  const { selectedElection } = useElection();
  const isPresidential = selectedElection?.scope === "nationwide";

  return (
    <ResultAnalysisTabShell
      title={isPresidential ? "25% in 24 States" : "25% in 2/3 LGAs"}
      description={
        isPresidential
          ? "States (and FCT) where the party reached 25% of valid votes, plus near-miss states"
          : "LGAs in the state where the party reached 25% of valid votes, plus near-miss LGAs"
      }
      emptyPrompt="Please select a Presidential or Governorship election to view the 25% spread tracker."
      placeholderText={
        isPresidential
          ? "36 States + FCT 25% spread table and disputed-vote recovery path will appear here."
          : "LGA 25% spread table and disputed-vote recovery path will appear here."
      }
    />
  );
}
