import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { useIntersectionObserver } from "usehooks-ts";
import { AlertTriangle, CheckCircle2, Eye, FileSpreadsheet, Phone, User, X } from "lucide-react";
import { PreviewZoomableImage } from "#/components/results-uploaded/PreviewZoomableImage";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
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

type CollationResultRow = {
  id: number;
  election_id: number;
  form_type: CollationFormType;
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
  serial_number: string;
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

type QuickFilter = "all" | "disputed" | "agent_mismatch" | "inec_mismatch" | "ai_verified";

const QUICK_FILTERS: { id: QuickFilter; label: string }[] = [
  { id: "all", label: "All" },
  { id: "ai_verified", label: "AI Verified" },
  { id: "disputed", label: "Disputed" },
  { id: "agent_mismatch", label: "Agent Mismatch" },
  { id: "inec_mismatch", label: "INEC Mismatch" },
];

type CollationResultsTabViewProps = {
  formType: CollationFormType;
  title: string;
  description: string;
};

// Main place name to show for a result (ward, LGA, or state).
function getPrimaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return row.ward_name || row.lga_name || row.state_name;
  if (row.form_type === "EC8C") return row.lga_name || row.state_name;
  return row.state_name;
}

// Smaller subtitle showing the parent area name.
function getSecondaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return [row.lga_name, row.state_name].filter(Boolean).join(" • ");
  if (row.form_type === "EC8C") return row.state_name;
  return "State Collation";
}

// Small badge showing Match, Mismatch, or Pending.
function MatchBadge({ label, matched }: { label: string; matched: boolean | null }) {
  if (matched === null || matched === undefined) {
    return (
      <span className="px-2 py-0.5 rounded-full text-[11px] font-medium bg-muted text-muted-foreground border border-border">
        {label}: Pending
      </span>
    );
  }
  return (
    <span
      className={`px-2 py-0.5 rounded-full text-[11px] font-semibold border ${matched
        ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20"
        : "bg-red-500/10 text-red-700 dark:text-red-400 border-red-500/20"
        }`}
    >
      {label}: {matched ? "Match" : "Mismatch"}
    </span>
  );
}

// Small badge showing if a form is AI Verified, Disputed, or Submitted.
function StatusBadge({ status }: { status: CollationResultRow["status"] }) {
  if (status === "ai_verified") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20">
        <CheckCircle2 className="size-3.5" />
        AI Verified
      </span>
    );
  }
  if (status === "disputed") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20">
        <AlertTriangle className="size-3.5" />
        Disputed
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border border-border">
      Submitted
    </span>
  );
}

// Page view that lists uploaded collation forms for EC8B, EC8C, or EC8D.
export function CollationResultsTabView({ formType, title, description }: CollationResultsTabViewProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { activeLocationLabel, stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId } = useOperationalFilters();

  const [quickFilter, setQuickFilter] = useState<QuickFilter>("all");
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
    status:
      quickFilter === "disputed"
        ? ("disputed" as const)
        : quickFilter === "ai_verified"
          ? ("ai_verified" as const)
          : undefined,
    matchesAgent: quickFilter === "agent_mismatch" ? false : undefined,
    matchesInec: quickFilter === "inec_mismatch" ? false : undefined,
  };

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
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage.data.next_cursor : undefined,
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

      {/* Quick filter pills */}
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
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {rows.map((row) => (
            <div
              key={row.id}
              className="rounded-2xl bg-card border border-border overflow-hidden shadow-xs flex flex-col"
            >
              {/* Sheet thumbnail */}
              <button
                type="button"
                onClick={() => setPreviewRow(row)}
                className="relative group h-44 w-full bg-muted overflow-hidden cursor-pointer text-left"
              >
                <img
                  src={row.result_sheet_image_url}
                  alt={`${formType} sheet for ${getPrimaryLocation(row)}`}
                  className="h-full w-full object-cover group-hover:scale-105 transition-transform duration-200"
                  loading="lazy"
                />
                <div className="absolute inset-0 bg-black/0 group-hover:bg-black/35 transition-colors flex items-center justify-center">
                  <span className="opacity-0 group-hover:opacity-100 transition-opacity inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-black/75 text-white text-xs font-semibold">
                    <Eye className="size-3.5" />
                    Preview sheet
                  </span>
                </div>
                <span className="absolute top-2.5 left-2.5 font-mono text-xs font-bold px-2 py-0.5 rounded bg-black/75 text-white">
                  {row.form_type}
                </span>
              </button>

              <div className="p-4 space-y-3 flex-1 flex flex-col">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <h3 className="text-base font-bold text-foreground truncate">
                      {getPrimaryLocation(row)}
                    </h3>
                    <p className="text-xs text-muted-foreground truncate">
                      {getSecondaryLocation(row)}
                    </p>
                  </div>
                  <StatusBadge status={row.status} />
                </div>

                {/* Reconciliation badges */}
                <div className="flex flex-wrap gap-1.5">
                  <MatchBadge label="Agent" matched={row.matches_agent} />
                  <MatchBadge label="INEC" matched={row.matches_inec} />
                </div>

                {/* Vote summary */}
                <div className="grid grid-cols-3 gap-2 pt-2 border-t border-border text-xs font-mono tabular-nums">
                  <div>
                    <span className="text-muted-foreground block text-[10px] uppercase">Valid</span>
                    <span className="font-bold text-foreground">{row.valid_votes.toLocaleString()}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground block text-[10px] uppercase">Rejected</span>
                    <span className="font-bold text-foreground">{row.rejected_votes.toLocaleString()}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground block text-[10px] uppercase">Cast</span>
                    <span className="font-bold text-foreground">{row.votes_cast.toLocaleString()}</span>
                  </div>
                </div>

                {row.disputed_reason && (
                  <p className="text-xs text-amber-700 dark:text-amber-400 bg-amber-500/10 border border-amber-500/20 rounded-lg px-2.5 py-1.5 line-clamp-2">
                    {row.disputed_reason}
                  </p>
                )}

                {/* Supervisor footer */}
                <div className="mt-auto pt-2 border-t border-border flex items-center justify-between gap-2 text-xs text-muted-foreground">
                  <span className="inline-flex items-center gap-1 truncate">
                    <User className="size-3.5 shrink-0" />
                    <span className="truncate">{row.supervisor_name || "Unknown supervisor"}</span>
                  </span>
                  {row.supervisor_phone && (
                    <a
                      href={`tel:${row.supervisor_phone}`}
                      className="inline-flex items-center gap-1 shrink-0 text-primary hover:underline font-mono"
                    >
                      <Phone className="size-3" />
                      {row.supervisor_phone}
                    </a>
                  )}
                </div>
              </div>
            </div>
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

      {/* Preview dialog */}
      {previewRow && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <div className="bg-card border border-border rounded-2xl w-full max-w-6xl max-h-[90vh] overflow-hidden flex flex-col shadow-xl">
            <div className="px-5 py-3.5 border-b border-border flex items-center justify-between gap-3">
              <div>
                <h2 className="text-base font-bold text-foreground">
                  {previewRow.form_type} • {getPrimaryLocation(previewRow)}
                </h2>
                <p className="text-xs text-muted-foreground">
                  {getSecondaryLocation(previewRow)}
                  {previewRow.serial_number ? ` • S/N ${previewRow.serial_number}` : ""}
                  {previewRow.collation_officer_name ? ` • Officer: ${previewRow.collation_officer_name}` : ""}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setPreviewRow(null)}
                className="p-2 rounded-lg hover:bg-muted text-muted-foreground hover:text-foreground cursor-pointer"
                aria-label="Close preview"
              >
                <X className="size-5" />
              </button>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 flex-1 min-h-0 overflow-hidden">
              <div className="lg:col-span-2 bg-muted/40 min-h-[360px] flex">
                <PreviewZoomableImage
                  src={previewRow.result_sheet_image_url}
                  alt={`${previewRow.form_type} result sheet`}
                />
              </div>

              <div className="p-4 overflow-y-auto border-t lg:border-t-0 lg:border-l border-border space-y-4">
                <div className="flex flex-wrap gap-1.5">
                  <StatusBadge status={previewRow.status} />
                  <MatchBadge label="Agent" matched={previewRow.matches_agent} />
                  <MatchBadge label="INEC" matched={previewRow.matches_inec} />
                </div>

                {previewRow.disputed_reason && (
                  <p className="text-xs text-amber-700 dark:text-amber-400 bg-amber-500/10 border border-amber-500/20 rounded-lg px-3 py-2">
                    {previewRow.disputed_reason}
                  </p>
                )}

                <div className="grid grid-cols-2 gap-2 text-xs font-mono tabular-nums">
                  <div className="p-2.5 rounded-lg bg-muted/50">
                    <span className="text-muted-foreground block text-[10px]">REGISTERED</span>
                    <span className="font-bold text-foreground">{previewRow.registered_voters.toLocaleString()}</span>
                  </div>
                  <div className="p-2.5 rounded-lg bg-muted/50">
                    <span className="text-muted-foreground block text-[10px]">ACCREDITED</span>
                    <span className="font-bold text-foreground">{previewRow.accredited_voters.toLocaleString()}</span>
                  </div>
                  <div className="p-2.5 rounded-lg bg-muted/50">
                    <span className="text-muted-foreground block text-[10px]">VALID VOTES</span>
                    <span className="font-bold text-foreground">{previewRow.valid_votes.toLocaleString()}</span>
                  </div>
                  <div className="p-2.5 rounded-lg bg-muted/50">
                    <span className="text-muted-foreground block text-[10px]">REJECTED</span>
                    <span className="font-bold text-foreground">{previewRow.rejected_votes.toLocaleString()}</span>
                  </div>
                  <div className="p-2.5 rounded-lg bg-muted/50 col-span-2">
                    <span className="text-muted-foreground block text-[10px]">TOTAL VOTES CAST</span>
                    <span className="font-bold text-foreground">{previewRow.votes_cast.toLocaleString()}</span>
                  </div>
                </div>

                <div>
                  <h3 className="text-xs font-bold uppercase tracking-wider text-muted-foreground mb-2">
                    Extracted Party Votes
                  </h3>
                  <div className="divide-y divide-border rounded-xl border border-border overflow-hidden">
                    {(previewRow.candidate_results ?? []).map((p, idx) => (
                      <div
                        key={`${p.party_short_name}-${idx}`}
                        className="px-3 py-2 flex items-center justify-between text-xs font-mono tabular-nums bg-card"
                      >
                        <span className="font-bold text-foreground">
                          {p.party_short_name}
                          {p.has_signature ? (
                            <span className="ml-1.5 text-[10px] font-sans text-emerald-600 dark:text-emerald-400">
                              signed
                            </span>
                          ) : null}
                        </span>
                        <span className="font-semibold text-foreground">
                          {(p.vote_count ?? 0).toLocaleString()}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
