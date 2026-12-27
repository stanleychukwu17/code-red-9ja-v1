import { createFileRoute } from "@tanstack/react-router";
import { CollationRollupSumsTabView } from "#/components/collation-results/CollationRollupSumsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/ward-sum")({
  head: () => getPageHeader({ title: "Agents Ward Sum" }),
  component: WardSumPage,
});

function WardSumPage() {
  return (
    <CollationRollupSumsTabView
      scopeType="ward"
      title="Agents Ward Sum"
      description="Pre-aggregated ward totals comparing agent PU rollups against INEC rollups"
    />
  );
}
