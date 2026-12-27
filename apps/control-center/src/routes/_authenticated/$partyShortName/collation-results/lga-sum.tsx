import { createFileRoute } from "@tanstack/react-router";
import { CollationRollupSumsTabView } from "#/components/collation-results/CollationRollupSumsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/lga-sum")({
  head: () => getPageHeader({ title: "Agent LGA Sum" }),
  component: LGASumPage,
});

function LGASumPage() {
  return (
    <CollationRollupSumsTabView
      scopeType="lga"
      title="Agent LGA Sum"
      description="Pre-aggregated LGA totals comparing agent PU rollups against INEC rollups"
    />
  );
}
