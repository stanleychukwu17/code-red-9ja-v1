import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/canceled")({
  head: () =>
    getPageHeader({
      title: "Polling Unit Canceled | Results Uploaded",
    }),
  component: PollingUnitCanceledPage,
});

function PollingUnitCanceledPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        Polling unit canceled view.
      </div>
    </div>
  );
}
