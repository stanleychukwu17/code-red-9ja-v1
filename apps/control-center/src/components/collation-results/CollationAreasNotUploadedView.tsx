import { useEffect, type ReactNode } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { useIntersectionObserver } from "usehooks-ts";
import { FileSpreadsheet } from "lucide-react";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getCollationAreasNotUploaded, type CollationAreaNotUploadedRow } from "#/lib/server/election-results";
import { CollationAreaNotUploadedCard } from "./CollationAreaNotUploadedCard";
import type { CollationFormType } from "./CollationResultsTabView";

type CollationAreasNotUploadedPageResponse = {
  success?: boolean;
  message?: string;
  data?: {
    total?: number;
    results: CollationAreaNotUploadedRow[];
    next_cursor?: number;
    has_more: boolean;
  };
};

type CollationAreasNotUploadedViewProps = {
  formType: CollationFormType;
  title: string;
  description: string;
  filterBar: ReactNode;
};

// Displays paginated wards, LGAs, or states that have not uploaded a collation sheet yet.
export function CollationAreasNotUploadedView({ formType, title, description, filterBar }: CollationAreasNotUploadedViewProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { activeLocationLabel, stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId } = useOperationalFilters();

  const areaNoun = formType === "EC8B" ? "wards" : formType === "EC8C" ? "LGAs" : "states";

  const queryFilters = {
    formType,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    stateId,
    selectorType,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
  };

  // Load missing areas page by page
  const fetchNotUploaded = useServerFn(getCollationAreasNotUploaded);
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } = useInfiniteQuery<CollationAreasNotUploadedPageResponse>({
    queryKey: [...QUERY_KEYS.collationResults.areasNotUploaded, queryFilters],
    queryFn: ({ pageParam }) => fetchNotUploaded({
      data: {
        ...queryFilters,
        partyId: party?.id as number,
        cursor: pageParam ? Number(pageParam) : undefined,
        limit: 30,
      },
    }),
    initialPageParam: 0,
    getNextPageParam: (lastPage) => (lastPage?.data?.has_more ? lastPage.data.next_cursor : undefined),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  // Load the next page when you scroll down
  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({ threshold: 0.1 });
  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Join all loaded pages into one list
  const rows = data ? data.pages.flatMap((page) => page?.data?.results ?? []) : [];
  const totalCount = data?.pages?.[0]?.data?.total ?? rows.length;

  return (
    <div className="space-y-6">
      {/* Page title and count */}
      <ResultsPageHeader
        title={`${title} (${activeLocationLabel})`}
        description={description}
        shownCount={rows.length}
        totalCount={totalCount}
      />

      {/* Filter buttons */}
      {filterBar}

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view {formType} collation results.
        </div>
      ) : isLoading && rows.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          Loading {areaNoun} without {formType} sheets...
        </div>
      ) : rows.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground rounded-2xl bg-card border border-border">
          <FileSpreadsheet className="size-8 mx-auto mb-2 text-muted-foreground/50" />
          All {areaNoun} in this filter have uploaded {formType} sheets.
        </div>
      ) : (
        // Grid of missing area cards
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {rows.map((item) => (
            <CollationAreaNotUploadedCard
              key={item.scope_id}
              item={item}
              formType={formType}
            />
          ))}
        </div>
      )}

      {/* Infinite scroll sentinel */}
      <div ref={sentinelRef} className="h-4" />
      {isFetchingNextPage && (
        <div className="py-4 text-center text-xs text-muted-foreground">
          Loading more {areaNoun}...
        </div>
      )}
    </div>
  );
}
