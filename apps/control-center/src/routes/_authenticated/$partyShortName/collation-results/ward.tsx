import { createFileRoute } from "@tanstack/react-router";
import { CollationResultsTabView } from "#/components/collation-results/CollationResultsTabView";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/ward")({
  head: () => getPageHeader({ title: "Ward Collation (EC8B)" }),
  component: WardCollationPage,
});

function WardCollationPage() {
  return (
    <CollationResultsTabView
      formType="EC8B"
      title="Ward Collation (EC8B)"
      description="Ward collation result sheets uploaded by ward supervisors"
    />
  );
}
