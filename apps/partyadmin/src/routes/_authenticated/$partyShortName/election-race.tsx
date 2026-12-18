import { createFileRoute, Outlet } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/election-race")({
  head: () => getPageHeader({ title: "Electoral Race In Nigeria" }),
  component: ElectionRaceRoute,
});

function ElectionRaceRoute() {
  return <Outlet />;
}
