import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/agents-flagged")({
  head: () =>
    getPageHeader({
      title: "Agent Uploads Flagged | Results Uploaded",
    }),
  component: AgentsFlaggedPage,
});

function AgentsFlaggedPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        Agent uploads flagged view.
      </div>
    </div>
  );
}
