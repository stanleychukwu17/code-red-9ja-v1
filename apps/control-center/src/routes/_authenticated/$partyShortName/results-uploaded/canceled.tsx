import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { CanceledPollingUnitCard } from "#/components/results-uploaded/CanceledPollingUnitCard";
import { ResultSheetPreviewDialog, type ResultSheetPreviewData } from "#/components/results-uploaded/ResultSheetPreviewDialog";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
import { getFinalUploadedResults } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/canceled")({
  head: () => getPageHeader({
    title: "Polling Unit Canceled | Results Uploaded",
  }),
  component: PollingUnitCanceledPage,
});

function PollingUnitCanceledPage() {
  const [previewSheet, setPreviewSheet] = useState<ResultSheetPreviewData | null>(null);
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();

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
    puOutcome: "disrupted" as const,
  };
  const fetchFinalResults = useServerFn(getFinalUploadedResults);

  // Load disrupted/canceled polling unit results page by page
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.finalResults, filters],
    initialPageParam: undefined as number | undefined,
    queryFn: async ({ pageParam }) => ensureQuerySuccess(
      await fetchFinalResults({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 20,
        },
      }),
      "Failed to load canceled polling units",
    ),
    getNextPageParam: (lastPage) => (lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
    refetchInterval: RESULTS_REFETCH_INTERVAL_MS,
  });

  // Watch the bottom of the list to trigger infinite pagination
  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Combine all loaded pages into one list of results
  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];
  const totalCount = (data?.pages?.[0] as any)?.data?.total; // Total number of matching results from the first page
  const inecElectionIdForThatYear = (data?.pages?.[0] as any)?.data?.inec_election_id_for_that_year ?? "";

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Polling Unit Canceled (${activeLocationLabel})`}
        description="Polling units reported as disrupted or canceled"
        shownCount={results.length}
        totalCount={totalCount}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view canceled polling units.
        </div>
      ) : isLoading ? (
        <div className="py-12 flex justify-center">
          <Loader2 className="size-6 animate-spin text-muted-foreground" />
        </div>
      ) : isError ? (
        <div className="py-12 text-center text-sm text-red-600">
          {(error as Error)?.message || "Failed to load canceled polling units."}
        </div>
      ) : results.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          No canceled or disrupted polling units found for the selected filters.
        </div>
      ) : (
        <div className="space-y-4">
          {results.map((item: any) => (
            <CanceledPollingUnitCard
              key={item.id}
              item={item}
              inecElectionIdForThatYear={inecElectionIdForThatYear}
              onPreview={setPreviewSheet}
            />
          ))}
        </div>
      )}

      <div ref={sentinelRef} className="py-4 flex justify-center">
        {isFetchingNextPage && (
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        )}
      </div>

      {/* Large Sheet Preview Modal */}
      {previewSheet && (
        <ResultSheetPreviewDialog
          data={previewSheet}
          onOpenChange={(open) => !open && setPreviewSheet(null)}
        />
      )}
    </div>
  );
}
