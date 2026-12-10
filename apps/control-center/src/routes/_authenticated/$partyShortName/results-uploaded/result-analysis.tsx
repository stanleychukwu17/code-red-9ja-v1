import { createFileRoute } from "@tanstack/react-router";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/result-analysis")({
  head: () => getPageHeader({
    title: "Result Analysis | Results Uploaded",
  }),
  component: ResultAnalysisPage,
});

function ResultAnalysisPage() {
  const { selectedElection } = useElection();
  const { activeLocationLabel } = useOperationalFilters();

  return (
    <div className="space-y-4">
      <ResultsPageHeader
        title={`Result Analysis (${activeLocationLabel})`}
        description="Vote totals, party performance, and turnout breakdown for the selected scope"
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view result analysis.
        </div>
      ) : (
        <div className="rounded-2xl border border-dashed border-border p-12 text-center text-sm text-muted-foreground">
          Result analysis view coming soon.
        </div>
      )}
    </div>
  );
}
