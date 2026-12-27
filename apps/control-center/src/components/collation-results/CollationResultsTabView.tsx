import { useEffect, useState, type ReactNode } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { useIntersectionObserver } from "usehooks-ts";
import { FileSpreadsheet } from "lucide-react";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { CollationAreasNotUploadedView } from "./CollationAreasNotUploadedView";
import { CollationResultCard } from "./CollationResultCard";
import { CollationSheetPreviewDialog } from "./CollationSheetPreviewDialog";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getCollationResults } from "#/lib/server/election-results";

export type CollationFormType = "EC8B" | "EC8C" | "EC8D";

type PartyScoreItem = {
  party_short_name: string;
  vote_count: number;
  vote_share?: number;
  has_signature?: boolean;
};

export type CollationResultRow = {
  id: number;
  election_id: number;
  election_group_id?: number;
  party_id?: number;
  form_type: CollationFormType;
  state_id?: number;
  lga_id?: number | null;
  ward_id?: number | null;
  state_name: string;
  lga_name: string;
  ward_name: string;
  registered_voters: number;
  accredited_voters: number;
  votes_cast: number;
  valid_votes: number;
  rejected_votes: number;
  candidate_results: PartyScoreItem[];
  result_sheet_image_url: string;
  result_sheet_video_url?: string;
  image_captured_at?: any;
  image_device_model?: any;
  image_metadata?: any;
  video_captured_at?: any;
  video_device_model?: any;
  video_metadata?: any;
  serial_number: string;
  sheet_date?: any;
  collation_officer_name: string;
  has_collation_officer_signature: boolean;
  status: "submitted" | "ai_verified" | "disputed";
  matches_agent: boolean | null;
  matches_inec: boolean | null;
  dispute_codes: string[];
  disputed_reason: string;
  supervisor_name: string;
  supervisor_phone: string;
  created_at: string;
};

type CollationResultsPageResponse = {
  success?: boolean;
  message?: string;
  data?: {
    total?: number;
    results: CollationResultRow[];
    next_cursor?: number;
    has_more: boolean;
  };
};

type QuickFilter = "all" | "disputed" | "agent_mismatch" | "inec_mismatch" | "not_uploaded";

const QUICK_FILTERS: { id: QuickFilter; label: string }[] = [
  { id: "all", label: "All" },
  { id: "disputed", label: "Disputed" },
  { id: "agent_mismatch", label: "Agent Mismatch" },
  { id: "inec_mismatch", label: "INEC Mismatch" },
  { id: "not_uploaded", label: "Areas not uploaded" },
];

type CollationResultsTabViewProps = {
  formType: CollationFormType;
  title: string;
  description: string;
};

// Page view that switches between uploaded collation sheets and areas not uploaded for EC8B, EC8C, or EC8D.
export function CollationResultsTabView({ formType, title, description }: CollationResultsTabViewProps) {
  const [quickFilter, setQuickFilter] = useState<QuickFilter>("all");

  const filterBar = (
    <div className="flex flex-wrap items-center gap-2">
      {QUICK_FILTERS.map((filter) => {
        const active = quickFilter === filter.id;
        return (
          <button
            key={filter.id}
            type="button"
            onClick={() => setQuickFilter(filter.id)}
            className={`px-3 py-1.5 rounded-full text-xs font-semibold border transition-colors cursor-pointer ${active
              ? "bg-primary text-primary-foreground border-primary"
              : "bg-card text-muted-foreground border-border hover:text-foreground"
              }`}
          >
            {filter.label}
          </button>
        );
      })}
    </div>
  );

  if (quickFilter === "not_uploaded") {
    return (
      <CollationAreasNotUploadedView
        formType={formType}
        title={title}
        description={description}
        filterBar={filterBar}
      />
    );
  }

  return (
    <CollationUploadedResultsView
      formType={formType}
      title={title}
      description={description}
      quickFilter={quickFilter}
      filterBar={filterBar}
    />
  );
}

type CollationUploadedResultsViewProps = {
  formType: CollationFormType;
  title: string;
  description: string;
  quickFilter: Exclude<QuickFilter, "not_uploaded">;
  filterBar: ReactNode;
};

// Lists uploaded collation sheets for the active filter with infinite scroll and full-screen preview.
function CollationUploadedResultsView({ formType, title, description, quickFilter, filterBar }: CollationUploadedResultsViewProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { activeLocationLabel, stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId } = useOperationalFilters();

  const [previewRow, setPreviewRow] = useState<CollationResultRow | null>(null);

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
    status: quickFilter === "disputed" ? ("disputed" as const) : undefined,
    matchesAgent: quickFilter === "agent_mismatch" ? false : undefined,
    matchesInec: quickFilter === "inec_mismatch" ? false : undefined,
  };

  // Load collation sheets page by page
  const fetchResults = useServerFn(getCollationResults);
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } = useInfiniteQuery<CollationResultsPageResponse>({
    queryKey: [...QUERY_KEYS.collationResults.list, queryFilters],
    queryFn: ({ pageParam }) => fetchResults({
      data: {
        ...queryFilters,
        partyId: party?.id as number,
        cursor: pageParam ? Number(pageParam) : undefined,
        limit: 20,
      },
    }),
    initialPageParam: 0,
    getNextPageParam: (lastPage) => (lastPage?.data?.has_more ? lastPage.data.next_cursor : undefined),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({ threshold: 0.1 });
  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  const rows = data ? data.pages.flatMap((page) => page?.data?.results ?? []) : [];
  const totalCount = data?.pages?.[0]?.data?.total ?? rows.length;

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`${title} (${activeLocationLabel})`}
        description={description}
        shownCount={rows.length}
        totalCount={totalCount}
      />

      {filterBar}

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view {formType} collation results.
        </div>
      ) : isLoading && rows.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          Loading {formType} collation results...
        </div>
      ) : rows.length === 0 ? (
        <div className="py-12 text-center text-sm text-muted-foreground rounded-2xl bg-card border border-border">
          <FileSpreadsheet className="size-8 mx-auto mb-2 text-muted-foreground/50" />
          No {formType} collation sheets found for the selected filters.
        </div>
      ) : (
        // Grid of collation sheet cards
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {rows.map((row) => (
            <CollationResultCard
              key={row.id}
              row={row}
              onPreview={setPreviewRow}
            />
          ))}
        </div>
      )}

      {/* Infinite scroll sentinel */}
      <div ref={sentinelRef} className="h-4" />
      {isFetchingNextPage && (
        <div className="py-4 text-center text-xs text-muted-foreground">
          Loading more {formType} sheets...
        </div>
      )}

      {/* Full-screen preview dialog */}
      {previewRow && (
        <CollationSheetPreviewDialog
          row={previewRow}
          onOpenChange={(open) => {
            if (!open) setPreviewRow(null);
          }}
        />
      )}
    </div>
  );
}
