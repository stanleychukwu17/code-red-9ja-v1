import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { FilterSelect } from "@repo/ui/components/selects/filter-select";
import { AgentFlaggedResultCard } from "#/components/results-uploaded/AgentFlaggedResultCard";
import { FLAG_CODE_LABELS, FlaggedSummarySidebar } from "#/components/results-uploaded/FlaggedSummarySidebar";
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

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/agents-flagged")({
  head: () => getPageHeader({ title: "Agent Uploads Flagged | Results Uploaded" }),
  component: AgentsFlaggedPage,
});

const AGENT_DISPUTE_OPTIONS = [
  { value: "all", label: "All disputes" },
  ...Object.entries(FLAG_CODE_LABELS)
    .filter(([code]) =>
      !["inec_result_disputed", "disrupted_pu_has_inec_result", "ballot_accounting_mismatch", "vote_totals_mismatch", "party_votes_mismatch", "violence_thugs", "materials_snatched", "bvas_failure", "officials_absent", "inec_official_cancelled_election", "other", "invalid_collation_form"].includes(code),
    )
    .map(([value, label]) => ({ value, label })),
];

function AgentsFlaggedPage() {
  const [previewSheet, setPreviewSheet] = useState<ResultSheetPreviewData | null>(null);
  const [selectedDisputeCode, setSelectedDisputeCode] = useState<string>("all");
  const { party } = useUserParty();
  const { partyColorMap, partyLogoMap } = useActiveParties();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();

  const activeDisputeCode = selectedDisputeCode === "all" ? undefined : selectedDisputeCode;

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
    flagged: true,
    disputeCode: activeDisputeCode,
  };
  const fetchFinalResults = useServerFn(getFinalUploadedResults);

  // Load flagged agent result sheets page by page when party, group, and election are ready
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
            limit: 15,
          },
        }),
        "Failed to load flagged agent results",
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
        title={`Agent Uploads Flagged (${activeLocationLabel})`}
        description="Polling unit agent result sheets flagged as disputed"
        shownCount={results.length}
        totalCount={totalCount}
      />

      <div className="flex flex-wrap items-end gap-3">
        <FilterSelect
          label="Dispute reason"
          value={selectedDisputeCode}
          onValueChange={setSelectedDisputeCode}
          searchable
          placeholder="All disputes"
          options={AGENT_DISPUTE_OPTIONS}
          className="h-9 text-xs rounded-lg min-w-56"
        />
        {activeDisputeCode && (
          <button
            type="button"
            onClick={() => setSelectedDisputeCode("all")}
            className="h-9 px-3 rounded-lg border border-border bg-card text-xs font-medium text-muted-foreground hover:text-foreground cursor-pointer"
          >
            Clear filter
          </button>
        )}
      </div>

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view flagged agent results.
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-6 items-start">
          <div className="min-w-0 space-y-4">
            {isLoading ? (
              <div className="py-12 flex justify-center">
                <Loader2 className="size-6 animate-spin text-muted-foreground" />
              </div>
            ) : isError ? (
              <div className="py-12 text-center text-sm text-red-600">
                {(error as Error)?.message || "Failed to load flagged agent results."}
              </div>
            ) : results.length === 0 ? (
              <div className="py-12 text-center text-sm text-muted-foreground">
                No flagged agent results found for the selected filters.
              </div>
            ) : (
              <div className="space-y-4">
                {results.map((item: any) => (
                  <AgentFlaggedResultCard
                    key={item.id}
                    item={item}
                    partyColorMap={partyColorMap}
                    partyLogoMap={partyLogoMap}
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

          <FlaggedSummarySidebar
            source="agent"
            category="dispute"
            title="Agent Flagged Summary"
            selectedCode={activeDisputeCode}
            onSelectCode={(code) => setSelectedDisputeCode(code ?? "all")}
          />
        </div>
      )}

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
