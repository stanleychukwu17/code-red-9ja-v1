/**
 * @file Live Field Updates Layout Route
 * @description Shared layout with view switcher for News and Timeline Feed subroutes.
 */

import { createFileRoute, Link, Outlet } from "@tanstack/react-router";
import { Newspaper, Rss } from "lucide-react";
import { APP_URL } from "#/lib/config";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates")({
  head: () =>
    getPageHeader({
      title: "Live Field Updates | Free9ja Control Center",
    }),
  component: LiveFieldUpdatesLayout,
});

function LiveFieldUpdatesLayout() {
  const { partyShortName } = Route.useParams();

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2 border-b border-border pb-3">
        <Link
          to={APP_URL.controlCenter.liveFieldUpdates(partyShortName)}
          activeOptions={{ exact: true }}
          activeProps={{
            className:
              "inline-flex items-center gap-2 rounded-lg bg-primary px-3 py-1.5 text-xs font-semibold text-primary-foreground",
          }}
          inactiveProps={{
            className:
              "inline-flex items-center gap-2 rounded-lg px-3 py-1.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground transition-colors",
          }}
        >
          <Newspaper className="size-3.5" />
          News
        </Link>

        <Link
          to={APP_URL.controlCenter.liveFieldUpdatesFeed(partyShortName)}
          activeOptions={{ exact: true }}
          activeProps={{
            className:
              "inline-flex items-center gap-2 rounded-lg bg-primary px-3 py-1.5 text-xs font-semibold text-primary-foreground",
          }}
          inactiveProps={{
            className:
              "inline-flex items-center gap-2 rounded-lg px-3 py-1.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground transition-colors",
          }}
        >
          <Rss className="size-3.5" />
          Feed
        </Link>
      </div>

      <Outlet />
    </div>
  );
}
