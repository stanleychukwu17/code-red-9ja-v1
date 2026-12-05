/**
 * @file Live Field Updates Timeline Feed
 * @description Chronological feed view of field agent updates, reports, and media.
 */

import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates/feed")({
  head: () =>
    getPageHeader({
      title: "Field Feed | Live Field Updates | Free9ja Control Center",
    }),
  component: LiveFieldUpdatesFeedPage,
});

function LiveFieldUpdatesFeedPage() {
  return (
    <div className="mx-auto max-w-2xl space-y-4">
      <div className="rounded-xl border border-border bg-card p-6 text-center text-sm text-muted-foreground">
        Timeline feed view coming soon.
      </div>
    </div>
  );
}
