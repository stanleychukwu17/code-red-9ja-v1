/**
 * @file Results Uploaded View
 * @description Tracks polling unit EC8A and collation result sheets uploaded from the field.
 */

import { useEffect, useMemo, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { FinalResultSheetCard, type FinalResultSheetPreview } from "#/components/results-uploaded/FinalResultSheetCard";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { UploadSummaryCard } from "#/components/results-uploaded/UploadSummaryCard";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getFinalUploadedResults } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/")({
  head: () => getPageHeader({
    title: "Results Uploaded",
  }),
  component: ResultsUploadedPage,
});

const DUMMY_SUMMARY_RESULTS = [
  {
    party: "APC",
    partyColor: "bg-emerald-600 text-white",
    barColor: "bg-emerald-500",
    votes: 450,
    candidate: "Atiku",
    isLeader: true,
  },
  {
    party: "NDC",
    partyColor: "bg-indigo-700 text-white",
    barColor: "bg-indigo-500",
    votes: 120,
    candidate: "Peter Obi",
  },
];

function ResultsUploadedPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { activeParties } = useActiveParties();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();
  const [previewSheet, setPreviewSheet] = useState<FinalResultSheetPreview | null>(null);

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

  // Load final uploaded results page by page when party, group, and election are ready
  const fetchFinalResults = useServerFn(getFinalUploadedResults);
  const { data, isLoading, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["final-uploaded-results", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) => fetchFinalResults({
      data: {
        ...filters,
        partyId: party?.id as number,
        cursor: pageParam,
        limit: 20,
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

  // Join all loaded pages into one list of results
  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];
  const totalCount = (data?.pages?.[0] as any)?.data?.total;

  // Save each party's color by its short name
  const partyColorMap = useMemo(() => {
    const map = new Map<string, string>();
    for (const p of activeParties) {
      if (p.short_name && p.color_hex) {
        map.set(p.short_name.toUpperCase(), p.color_hex);
      }
    }
    return map;
  }, [activeParties]);

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Results Uploaded (${activeLocationLabel})`}
        description="Polling unit EC8A and collation result sheets uploaded from the field"
        shownCount={results.length}
        totalCount={totalCount}
      />

      <div className="flex flex-col lg:flex-row items-start gap-6">
        <div className="w-full lg:max-w-[80%] flex-1 min-w-0">
          {!selectedElection?.id ? (
            <div className="py-12 text-center text-sm text-red-600">
              Please select an election from the filter bar above to view uploaded results.
            </div>
          ) : isLoading ? (
            <div className="py-12 flex justify-center">
              <Loader2 className="size-6 animate-spin text-muted-foreground" />
            </div>
          ) : results.length === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              No uploaded results found for the selected filters.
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
        </div>

        <div className="w-full lg:w-[25%] shrink-0 space-y-8">
          <UploadSummaryCard
            title="From agent uploads in Bwari"
            linkLabel="See agent figures"
            results={DUMMY_SUMMARY_RESULTS}
          />
          <UploadSummaryCard
            title="From inec uploads in Bwari"
            linkLabel="See inec figures"
            results={DUMMY_SUMMARY_RESULTS}
          />
        </div>
      </div>

      {/* Large EC8A Sheet Preview Modal */}
      <Dialog open={Boolean(previewSheet)} onOpenChange={(open) => !open && setPreviewSheet(null)}>
        <DialogContent className="max-w-4xl w-[95vw] p-4 rounded-2xl bg-card border border-border">
          <DialogHeader>
            <DialogTitle className="text-sm font-semibold">
              {previewSheet?.puName} ({previewSheet?.puCode})
            </DialogTitle>
          </DialogHeader>
          {previewSheet && (
            <div className="w-full flex justify-center bg-muted/40 rounded-xl overflow-hidden">
              <img
                src={previewSheet.imageUrl}
                alt={`Result sheet for PU ${previewSheet.puCode}`}
                className="max-h-[80vh] w-full object-contain"
              />
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}
