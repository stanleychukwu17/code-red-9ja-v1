import { createFileRoute } from "@tanstack/react-router";
import { CollationRollupSumsTabView } from "#/components/collation-results/CollationRollupSumsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/state-sum")({
  head: () => getPageHeader({ title: "Agent State Sum" }),
  component: StateSumPage,
});

function StateSumPage() {
  return (
    <CollationRollupSumsTabView
      scopeType="state"
      title="Agent State Sum"
      description="Pre-aggregated state totals comparing agent PU rollups against INEC rollups"
    />
  );
}
