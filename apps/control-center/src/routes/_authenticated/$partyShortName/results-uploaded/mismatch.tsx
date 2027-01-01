import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { FinalResultSheetCard } from "#/components/results-uploaded/FinalResultSheetCard";
import { ResultSheetPreviewDialog, type ResultSheetPreviewData } from "#/components/results-uploaded/ResultSheetPreviewDialog";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
import { getFinalUploadedResults } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/mismatch")({
  head: () => getPageHeader({
    title: "Agent & INEC Mismatch | Results Uploaded",
  }),
  component: AgentInecMismatchPage,
});

function AgentInecMismatchPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { partyColorMap } = useActiveParties();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();
  const [previewSheet, setPreviewSheet] = useState<ResultSheetPreviewData | null>(null);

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
    matchesInec: false,
  };

  // Load mismatched final results page by page when party, group, and election are ready
  const fetchFinalResults = useServerFn(getFinalUploadedResults);
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.finalResults, filters],
    initialPageParam: undefined as number | undefined,
    queryFn: async ({ pageParam }) =>
      ensureQuerySuccess(
        await fetchFinalResults({
          data: {
            ...filters,
            partyId: party?.id as number,
            cursor: pageParam,
            limit: 20,
          },
        }),
        "Failed to load mismatched results",
      ),
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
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

  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];
  const totalCount = (data?.pages?.[0] as any)?.data?.total;

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Agent & INEC Mismatch (${activeLocationLabel})`}
        description="Polling units where party agent results differ from INEC uploaded sheets"
        shownCount={results.length}
        totalCount={totalCount}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view mismatched results.
        </div>
      ) : isLoading ? (
        <div className="py-12 flex justify-center">
          <Loader2 className="size-6 animate-spin text-muted-foreground" />
        </div>
      ) : isError ? (
        <div className="py-12 text-center text-sm text-red-600">
          {(error as Error)?.message || "Failed to load mismatched results."}
        </div>
      ) : results.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          No mismatched results found for the selected filters.
        </div>
      ) : (
        <div className="flex flex-wrap gap-6">
          {results.map((item: any) => (
            <FinalResultSheetCard
              key={item.id}
              item={item}
              partyColorMap={partyColorMap}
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

      {/* Large EC8A Sheet Preview Modal (side-by-side agent vs INEC comparison) */}
      {previewSheet && (
        <ResultSheetPreviewDialog
          data={previewSheet}
          onOpenChange={(open) => !open && setPreviewSheet(null)}
        />
      )}
    </div>
  );
}
