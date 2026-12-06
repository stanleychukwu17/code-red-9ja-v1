import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-uploaded")({
  head: () =>
    getPageHeader({
      title: "INEC Uploaded | Results Uploaded",
    }),
  component: InecUploadedPage,
});

function InecUploadedPage() {
  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        INEC uploaded results view.
      </div>
    </div>
  );
}
