/**
 * @file Incident & SOS Triage Desk
 * @description Centralized emergency triage room for field irregularities, BVAS breakdowns,
 * voter intimidation reports, and agent SOS safety alerts.
 */

import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { IncidentCard, type IncidentItem } from "#/components/incidents/IncidentCard";
import {
  IncidentsSummaryRow,
  type IncidentsSummaryData,
  type TopIssueItem,
} from "#/components/incidents/IncidentsSummaryRow";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getControlCenterIncidents } from "#/lib/server/incidents";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/incidents")({
  head: () =>
    getPageHeader({
      title: "Incident & SOS Desk | Free9ja Control Center",
    }),
  component: IncidentTriageView,
});

function IncidentTriageView() {
  const [severityFilter, setSeverityFilter] = useState<"all" | "critical" | "high" | "medium" | "low">("all");
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const {
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
    activeLocationLabel,
  } = useOperationalFilters();

  const filters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
    severity: severityFilter === "all" ? undefined : severityFilter,
  };

  const fetchIncidents = useServerFn(getControlCenterIncidents);

  const { data, isLoading, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["control-center-incidents", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) =>
      fetchIncidents({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 20,
        },
      }),
    getNextPageParam: (lastPage: any) =>
      lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id),
    staleTime: 60 * 1000,
  });

  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  const firstPageData = (data?.pages?.[0] as any)?.data;
  const summary: IncidentsSummaryData | undefined = firstPageData?.summary;
  const topIssues: TopIssueItem[] = firstPageData?.top_issues ?? [];
  const incidents: IncidentItem[] =
    data?.pages.flatMap((page: any) => page?.data?.incidents ?? []) ?? [];

  if (!selectedGroup?.id) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        Please select an election group from the filter bar above to view incidents.
      </div>
    );
  }

  return (
    <div className="space-y-8">
      {/* Top 3-Column Summary */}
      <IncidentsSummaryRow
        locationLabel={activeLocationLabel}
        summary={summary}
        topIssues={topIssues}
      />

      {/* Quick Severity Filter */}
      <div className="flex flex-wrap items-center gap-2">
        {(["all", "critical", "high", "medium", "low"] as const).map((sev) => (
          <button
            key={sev}
            type="button"
            onClick={() => setSeverityFilter(sev)}
            className={`px-3 py-1 rounded-lg text-xs font-semibold uppercase tracking-wide transition-colors cursor-pointer ${
              severityFilter === sev
                ? "bg-foreground text-background"
                : "bg-muted text-muted-foreground hover:text-foreground border border-border"
            }`}
          >
            {sev}
          </button>
        ))}
      </div>

      {/* Incidents List */}
      {isLoading ? (
        <div className="py-12 flex justify-center">
          <Loader2 className="size-6 animate-spin text-muted-foreground" />
        </div>
      ) : incidents.length === 0 ? (
        <div className="rounded-2xl border border-border bg-card p-8 text-center text-sm text-muted-foreground">
          No incidents reported for the selected filters.
        </div>
      ) : (
        <div className="space-y-4 max-w-4xl">
          {incidents.map((incident) => (
            <IncidentCard key={incident.id} incident={incident} />
          ))}
        </div>
      )}

      <div ref={sentinelRef} className="py-4 flex justify-center">
        {isFetchingNextPage && (
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        )}
      </div>
    </div>
  );
}
