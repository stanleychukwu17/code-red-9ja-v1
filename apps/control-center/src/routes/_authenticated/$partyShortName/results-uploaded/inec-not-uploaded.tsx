import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-not-uploaded")({
  head: () =>
    getPageHeader({
      title: "INEC Not Uploaded | Results Uploaded",
    }),
  component: InecNotUploadedPage,
});

function InecNotUploadedPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        INEC not uploaded view.
      </div>
    </div>
  );
}
