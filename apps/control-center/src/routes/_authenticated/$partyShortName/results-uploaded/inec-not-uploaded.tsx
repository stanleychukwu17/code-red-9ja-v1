import { useEffect } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2, MoveRight } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getInecNotUploadedPollingUnits } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-not-uploaded")({
  head: () => getPageHeader({
    title: "Polling Units Without INEC Results | Results Uploaded",
  }),
  component: InecNotUploadedPage,
});

function InecNotUploadedPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId } = useOperationalFilters();

  const filters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  };

  const fetchInecNotUploaded = useServerFn(getInecNotUploadedPollingUnits);
  const { data, isLoading, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["inec-not-uploaded-polling-units", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) =>
      fetchInecNotUploaded({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 30,
        },
      }),
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: 5 * 60 * 1000,
  });

  // Watch the bottom of the page so we know when the user scrolls down.
  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  // Load the next page when the user reaches the bottom.
  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Join all loaded pages into one list of polling units
  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-black text-foreground">Polling Units Without INEC Results</h1>
        <p className="text-xs text-muted-foreground mt-1">
          Polling units where INEC has not uploaded results yet
        </p>
      </div>

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-500">
          Please select an election from the filter bar above to view polling units without INEC results.
        </div>
      ) : isLoading ? (
        <div className="py-12 flex justify-center">
          <Loader2 className="size-6 animate-spin text-muted-foreground" />
        </div>
      ) : results.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          No polling units without INEC results found for the selected filters.
        </div>
      ) : (
        <div className="flex flex-wrap gap-6">
          {results.map((item: any) => (
            <article key={item.id} className="space-y-4 w-50">
              {/* Location Metadata Strip */}
              <div className="flex flex-col divide-y divide-red-500/15 rounded-2xl border border-red-500/20 bg-red-500/10 px-3 py-1">
                {[
                  { label: "State", value: item.state_name },
                  { label: "LGA", value: item.lga_name },
                  { label: "Ward", value: item.ward_name },
                  { label: "PU", value: item.polling_unit_name },
                  { label: "PU Code", value: item.polling_unit_code, tabular: true },
                ].map((row) => (
                  <div key={row.label} className="flex items-center justify-between gap-2 py-2">
                    <p className="text-[11px] text-muted-foreground">{row.label}</p>
                    <p
                      className={`text-xs font-semibold text-foreground truncate ${row.tabular ? "tabular-nums" : ""
                        }`}
                    >
                      {row.value}
                    </p>
                  </div>
                ))}
              </div>
              <div className="flex flex-col items-end gap-1.5 px-1">
                <Link
                  to="/"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group"
                >
                  <span>see it on irev</span>
                  <MoveRight className="size-3.5 transition-transform group-hover:translate-x-0.5" />
                </Link>
                <Link
                  to="/"
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group text-right"
                >
                  <span>see agent update</span>
                  <MoveRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
                </Link>
              </div>
            </article>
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
