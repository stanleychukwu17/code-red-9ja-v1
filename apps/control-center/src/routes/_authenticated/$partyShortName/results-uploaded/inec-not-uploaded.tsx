import { useEffect } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { InecNotUploadedCard } from "#/components/results-uploaded/InecNotUploadedCard";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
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
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();

  // Collect all chosen filters to send to the server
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

  // Load polling units page by page when party, group, and election are ready
  const fetchInecNotUploaded = useServerFn(getInecNotUploadedPollingUnits);
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.inecNotUploaded, filters],
    initialPageParam: undefined as number | undefined,
    queryFn: async ({ pageParam }) => ensureQuerySuccess(
      await fetchInecNotUploaded({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 15,
        },
      }),
      "Failed to load polling units without INEC results",
    ),
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
    refetchInterval: RESULTS_REFETCH_INTERVAL_MS,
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
  const inecElectionIdForThatYear = (data?.pages?.[0] as any)?.data?.inec_election_id_for_that_year ?? "";
  const totalCount = (data?.pages?.[0] as any)?.data?.total;

  return (
    <div className="space-y-4">
      <ResultsPageHeader
        title={`Polling Units Without INEC Results (${activeLocationLabel})`}
        description="Polling units where INEC has not uploaded results yet"
        shownCount={results.length}
        totalCount={totalCount}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-500">
          Please select an election from the filter bar above to view polling units without INEC results.
        </div>
      ) : isLoading ? (
        <div className="py-12 flex justify-center">
          <Loader2 className="size-6 animate-spin text-muted-foreground" />
        </div>
      ) : isError ? (
        <div className="py-12 text-center text-sm text-red-600">
          {(error as Error)?.message || "Failed to load polling units without INEC results."}
        </div>
      ) : results.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          No polling units without INEC results found for the selected filters.
        </div>
      ) : (
        <div className="flex flex-wrap gap-6">
          {results.map((item: any) => (
            <InecNotUploadedCard key={item.id} item={item} inecElectionIdForThatYear={inecElectionIdForThatYear} />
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
