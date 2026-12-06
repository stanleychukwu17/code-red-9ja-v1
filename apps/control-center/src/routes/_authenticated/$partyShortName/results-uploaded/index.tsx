/**
 * @file Results Uploaded View
 * @description Tracks polling unit EC8A and collation result sheets uploaded from the field.
 */

import { createFileRoute, useParams } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useUserParty } from "#/hooks/useUserParty";
import { FileCheck } from "lucide-react";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/")({
  head: () =>
    getPageHeader({
      title: "Results Uploaded | Free9ja Control Center",
    }),
  component: ResultsUploadedPage,
});

function ResultsUploadedPage() {
  const { partyShortName } = useParams({
    from: "/_authenticated/$partyShortName/results-uploaded/",
  });
  const { party } = useUserParty();
  const displayParty = party?.short_name || partyShortName.toUpperCase();

  return (
    <div className="space-y-6">
      <div className="bg-card border border-border rounded-2xl p-6 shadow-xs">
        <div className="flex items-center gap-3 mb-2">
          <div className="p-2.5 rounded-xl bg-primary/10 text-primary">
            <FileCheck className="size-5" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-foreground">Results Uploaded</h1>
            <p className="text-sm text-muted-foreground">
              {displayParty} &bull; Uploaded polling unit result sheets and verification queue.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
