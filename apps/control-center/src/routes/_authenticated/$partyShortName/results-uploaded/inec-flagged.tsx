import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-flagged")({
  head: () =>
    getPageHeader({
      title: "INEC Uploads Flagged | Results Uploaded",
    }),
  component: InecFlaggedPage,
});

function InecFlaggedPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        INEC uploads flagged view.
      </div>
    </div>
  );
}
