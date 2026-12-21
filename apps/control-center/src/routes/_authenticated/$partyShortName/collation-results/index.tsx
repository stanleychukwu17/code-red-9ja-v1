/**
 * @file Collation Results View
 * @description Tracks EC8B (ward), EC8C (LGA), and EC8D (state) collation result sheets uploaded by supervisors.
 */

import { createFileRoute } from "@tanstack/react-router";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/")({
  head: () => getPageHeader({
    title: "Collation Results",
  }),
  component: CollationResultsPage,
});

function CollationResultsPage() {
  const { selectedElection } = useElection();
  const { activeLocationLabel } = useOperationalFilters();

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Collation Results (${activeLocationLabel})`}
        description="Ward (EC8B), LGA (EC8C), and State (EC8D) collation result sheets uploaded by supervisors"
        shownCount={0}
        totalCount={0}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view collation results.
        </div>
      ) : (
        <div className="py-12 text-center text-sm text-muted-foreground">
          No collation results found for the selected filters.
        </div>
      )}
    </div>
  );
}
