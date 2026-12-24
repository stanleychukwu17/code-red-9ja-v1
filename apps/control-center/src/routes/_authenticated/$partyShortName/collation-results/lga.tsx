import { createFileRoute } from "@tanstack/react-router";
import { CollationResultsTabView } from "#/components/collation-results/CollationResultsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/lga")({
  head: () => getPageHeader({ title: "LGA Collation (EC8C)" }),
  component: LGACollationPage,
});

function LGACollationPage() {
  return (
    <CollationResultsTabView
      formType="EC8C"
      title="LGA Collation (EC8C)"
      description="LGA collation result sheets uploaded by LGA supervisors"
    />
  );
}
