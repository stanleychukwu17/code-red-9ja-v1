import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { InecResultSheetCard } from "#/components/results-uploaded/InecResultSheetCard";
import { ResultSheetPreviewDialog, type ResultSheetPreviewData } from "#/components/results-uploaded/ResultSheetPreviewDialog";
import { UploadSummaryCard } from "#/components/results-uploaded/UploadSummaryCard";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
import { getInecUploadedResults } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-uploaded")({
  head: () => getPageHeader({ title: "INEC Uploaded | Results Uploaded" }),
  component: InecUploadedPage,
});

// Page that shows INEC uploaded result sheets
function InecUploadedPage() {
  const [previewSheet, setPreviewSheet] = useState<ResultSheetPreviewData | null>(null);
  const { party } = useUserParty();
  const { partyColorMap } = useActiveParties();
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
  };
  const fetchInecResults = useServerFn(getInecUploadedResults);

  // Load INEC result sheets page by page when party and election group are ready.
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.inecResults, filters],
    initialPageParam: undefined as number | undefined,
    queryFn: async ({ pageParam }) => ensureQuerySuccess(
      await fetchInecResults({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 15,
        },
      }),
      "Failed to load INEC uploaded results",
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

  // Join all loaded pages into one list of results
  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];
  const totalCount = (data?.pages?.[0] as any)?.data?.total;
  const inecElectionIdForThatYear = (data?.pages?.[0] as any)?.data?.inec_election_id_for_that_year;

  return (
    <div className="space-y-4">
      <ResultsPageHeader
        title="INEC Uploaded Results"
        description="List of all INEC uploaded result sheets"
        shownCount={results.length}
        totalCount={totalCount}
      />
      <div className="flex flex-col lg:flex-row items-start gap-6">
        {/* Left column: INEC uploaded result sheet cards */}
        <div className="w-full lg:max-w-[80%] flex-1 min-w-0">
          {!selectedElection?.id ? (
            <div className="py-12 text-center text-sm text-red-600">
              Please select an election from the filter bar above to view INEC uploaded results.
            </div>
          ) : isLoading ? (
            <div className="py-12 flex justify-center">
              <Loader2 className="size-6 animate-spin text-muted-foreground" />
            </div>
          ) : isError ? (
            <div className="py-12 text-center text-sm text-red-600">
              {(error as Error)?.message || "Failed to load INEC uploaded results."}
            </div>
          ) : results.length === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              No INEC uploaded results found for the selected filters.
            </div>
          ) : (
            <div className="flex flex-wrap gap-6">
              {results.map((item: any) => (
                <InecResultSheetCard
                  key={item.id}
                  item={item}
                  partyColorMap={partyColorMap}
                  onPreview={setPreviewSheet}
                  inecElectionIdForThatYear={inecElectionIdForThatYear}
                />
              ))}
            </div>
          )}

          {/* Bottom scroll trigger to load more results */}
          <div ref={sentinelRef} className="py-4 flex justify-center">
            {isFetchingNextPage && (
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            )}
          </div>
        </div>

        {/* Right column: summary card */}
        <div className="w-full lg:w-[25%] shrink-0">
          <UploadSummaryCard
            source="inec"
            title={`From INEC uploads (${activeLocationLabel})`}
          />
        </div>
      </div>

      {/* Large EC8A Sheet Preview Modal */}
      {previewSheet && (
        <ResultSheetPreviewDialog
          data={previewSheet}
          onOpenChange={(open) => !open && setPreviewSheet(null)}
        />
      )}
    </div>
  );
}
