/**
 * @file Live Field Updates View
 * @description Real-time stream of polling unit reports, agent check-ins, and field updates.
 */

import { createFileRoute, useParams } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";
import { Radio } from "lucide-react";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates")({
  head: () =>
    getPageHeader({
      title: "Live Field Updates | Free9ja Control Center",
    }),
  component: LiveFieldUpdatesPage,
});

function LiveFieldUpdatesPage() {
  const { partyShortName } = useParams({
    from: "/_authenticated/$partyShortName/live-field-updates",
  });
  const { party } = useUserParty();
  const displayParty = party?.short_name || partyShortName.toUpperCase();

  return (
    <div className="space-y-6">
      <div className="bg-card border border-border rounded-2xl p-6 shadow-xs">
        <div className="flex items-center gap-3 mb-2">
          <div className="p-2.5 rounded-xl bg-primary/10 text-primary">
            <Radio className="size-5" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-foreground">Live Field Updates</h1>
            <p className="text-sm text-muted-foreground">
              {displayParty} &bull; Real-time operational feed from agents across polling units.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
