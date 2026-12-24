import { createFileRoute } from "@tanstack/react-router";
import { CollationResultsTabView } from "#/components/collation-results/CollationResultsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/state")({
  head: () => getPageHeader({ title: "State Collation (EC8D)" }),
  component: StateCollationPage,
});

function StateCollationPage() {
  return (
    <CollationResultsTabView
      formType="EC8D"
      title="State Collation (EC8D)"
      description="State collation result sheets uploaded by state supervisors"
    />
  );
}
