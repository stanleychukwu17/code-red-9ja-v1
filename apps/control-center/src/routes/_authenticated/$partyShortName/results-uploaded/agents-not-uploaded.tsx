import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/agents-not-uploaded")({
  head: () =>
    getPageHeader({
      title: "Agents Not Uploaded | Results Uploaded",
    }),
  component: AgentsNotUploadedPage,
});

function AgentsNotUploadedPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        Polling unit agents not uploaded view.
      </div>
    </div>
  );
}
