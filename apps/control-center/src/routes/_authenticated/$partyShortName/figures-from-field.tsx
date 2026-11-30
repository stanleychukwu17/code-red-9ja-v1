/**
 * @file Figures from Field View
 * @description Aggregated vote counts and field tallies submitted by party agents.
 */

import { createFileRoute, useParams } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";
import { BarChart3 } from "lucide-react";

export const Route = createFileRoute("/_authenticated/$partyShortName/figures-from-field")({
  head: () =>
    getPageHeader({
      title: "Figures from Field | Free9ja Control Center",
    }),
  component: FiguresFromFieldPage,
});

function FiguresFromFieldPage() {
  const { partyShortName } = useParams({
    from: "/_authenticated/$partyShortName/figures-from-field",
  });
  const { party } = useUserParty();
  const displayParty = party?.short_name || partyShortName.toUpperCase();

  return (
    <div className="space-y-6">
      <div className="bg-card border border-border rounded-2xl p-6 shadow-xs">
        <div className="flex items-center gap-3 mb-2">
          <div className="p-2.5 rounded-xl bg-primary/10 text-primary">
            <BarChart3 className="size-5" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-foreground">Figures from Field</h1>
            <p className="text-sm text-muted-foreground">
              {displayParty} &bull; Vote tallies and collation figures reported from the field.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
