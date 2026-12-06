import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/mismatch")({
  head: () =>
    getPageHeader({
      title: "Agent & INEC Mismatch | Results Uploaded",
    }),
  component: AgentInecMismatchPage,
});

function AgentInecMismatchPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        Agent upload &amp; INEC mismatch view.
      </div>
    </div>
  );
}
