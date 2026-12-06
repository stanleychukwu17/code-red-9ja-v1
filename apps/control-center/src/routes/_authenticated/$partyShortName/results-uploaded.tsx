/**
 * @file Results Uploaded Layout Route
 * @description Shared layout for Results Uploaded subroutes.
 */

import { createFileRoute, Outlet } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded")({
  head: () =>
    getPageHeader({
      title: "Results Uploaded | Free9ja Control Center",
    }),
  component: ResultsUploadedLayout,
});

function ResultsUploadedLayout() {
  return (
    <div className="space-y-6">
      <Outlet />
    </div>
  );
}
