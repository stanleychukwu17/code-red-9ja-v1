import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { AlertTriangle, Loader2, ShieldAlert } from "lucide-react";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getFlaggedSummary, type FlagCodeSummaryItem } from "#/lib/server/election-results";

export const FLAG_CODE_LABELS: Record<string, string> = {
  ai_extraction_failed: "AI Extraction Failed",
  ai_generated_image: "AI-Generated Image",
  invalid_ec8a_form: "Invalid EC8A Form",
  invalid_collation_form: "Invalid Collation Form",
  vote_arithmetic_mismatch: "Vote Arithmetic Mismatch",
  used_ballots_mismatch: "Used Ballots Mismatch",
  no_party_scores: "No Party Scores",
  party_sum_mismatch: "Party Sum Mismatch",
  over_voting: "Over-Voting",
  accredited_exceeds_registered: "Accredited > Registered",
  low_confidence: "Low AI Confidence",
  declared_vs_extracted_mismatch: "Declared vs Extracted Mismatch",
  inec_result_disputed: "INEC Result Disputed",
  disrupted_pu_has_inec_result: "Disrupted PU Has INEC Sheet",
  ballot_accounting_mismatch: "Ballot Accounting Mismatch",
  vote_totals_mismatch: "Vote Totals Mismatch",
  party_votes_mismatch: "Party Votes Mismatch",
  violence_thugs: "Violence / Thugs",
  materials_snatched: "Materials Snatched",
  bvas_failure: "BVAS Failure",
  officials_absent: "Officials Absent",
  inec_official_cancelled_election: "Cancelled by INEC Official",
  other: "Other Disruption",
};

export function formatFlagCode(code: string): string {
  if (FLAG_CODE_LABELS[code]) return FLAG_CODE_LABELS[code];
  return code
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

type FlaggedSummarySidebarProps = {
  source: "inec" | "agent";
  title?: string;
  category?: "dispute" | "inec_mismatch" | "disruption";
  selectedCode?: string;
  onSelectCode?: (code?: string) => void;
};

// Displays a sticky sidebar summarizing pre-aggregated flagged counts and per-code party impact.
export function FlaggedSummarySidebar({
  source,
  title = "Flagged Summary",
  category,
  selectedCode,
  onSelectCode,
}: FlaggedSummarySidebarProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, activeLocationLabel } = useOperationalFilters();

  const filters = {
    source,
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

  const fetchSummary = useServerFn(getFlaggedSummary);
  const { data: res, isLoading } = useQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.flaggedSummary, party?.id, filters],
    queryFn: () => fetchSummary({
      data: {
        ...filters,
        partyId: party?.id as number,
      },
    }),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
    refetchInterval: RESULTS_REFETCH_INTERVAL_MS,
  });

  const summary = res?.data;
  const allCodes: FlagCodeSummaryItem[] = summary?.codes ?? [];
  const codes = category ? allCodes.filter((c) => c.flag_category === category) : allCodes;
  const maxCount = Math.max(...codes.map((c) => c.pu_count), 1);
  const flaggedPct = summary && summary.uploaded_count > 0
    ? ((summary.flagged_count / summary.uploaded_count) * 100).toFixed(1)
    : "0.0";
  const partyLabel = party?.short_name?.toUpperCase() || "Your party";

  return (
    <aside className="rounded-2xl border border-border bg-card p-4 space-y-4 lg:sticky lg:top-6">
      <div className="flex items-start justify-between gap-2">
        <div>
          <h2 className="text-sm font-bold text-foreground flex items-center gap-1.5">
            <ShieldAlert className="size-4 text-red-600 dark:text-red-400 shrink-0" />
            <span>{title}</span>
          </h2>
          <p className="text-[11px] text-muted-foreground mt-0.5">{activeLocationLabel}</p>
        </div>
      </div>

      {!selectedElection?.id ? (
        <p className="text-xs text-muted-foreground py-4 text-center">
          Select an election to view flagged stats.
        </p>
      ) : isLoading ? (
        <div className="py-6 flex justify-center">
          <Loader2 className="size-4 animate-spin text-muted-foreground" />
        </div>
      ) : !summary ? (
        <p className="text-xs text-muted-foreground py-4 text-center">
          No flagged rollup data available yet.
        </p>
      ) : (
        <>
          {/* Top-line KPIs */}
          <div className="grid grid-cols-2 gap-2">
            <div className="rounded-xl border border-red-500/20 bg-red-500/5 p-3">
              <p className="text-[10px] font-medium uppercase text-red-700 dark:text-red-400">
                Flagged PUs
              </p>
              <p className="mt-1 text-lg font-black tabular-nums text-foreground">
                {summary.flagged_count.toLocaleString()}
              </p>
              <p className="text-[10px] text-muted-foreground tabular-nums">
                {flaggedPct}% of {summary.uploaded_count.toLocaleString()}
              </p>
            </div>

            <div className="rounded-xl border border-border bg-muted/30 p-3">
              <p className="text-[10px] font-medium uppercase text-muted-foreground">
                Over-Voting
              </p>
              <p className="mt-1 text-lg font-black tabular-nums text-foreground">
                {summary.over_voting_count.toLocaleString()}
              </p>
              <p className="text-[10px] text-muted-foreground">
                {source === "inec" ? "INEC sheets" : "Agent sheets"}
              </p>
            </div>
          </div>

          {/* Per-code breakdown */}
          <div className="space-y-2.5">
            <div className="flex items-center justify-between text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
              <span>By Reason</span>
              <span>{codes.length} codes</span>
            </div>

            {codes.length === 0 ? (
              <div className="rounded-xl border border-border bg-muted/20 p-4 text-center text-xs text-muted-foreground">
                <AlertTriangle className="size-4 mx-auto mb-1 text-muted-foreground/60" />
                No flagged reason codes recorded for this area.
              </div>
            ) : (
              <ul className="space-y-2.5">
                {codes.map((item) => {
                  const pct = Math.max(4, Math.round((item.pu_count / maxCount) * 100));
                  const isActive = Boolean(selectedCode && selectedCode === item.flag_code);
                  const clickable = Boolean(onSelectCode);
                  return (
                    <li
                      key={`${item.flag_category}:${item.flag_code}`}
                      onClick={clickable ? () => onSelectCode?.(isActive ? undefined : item.flag_code) : undefined}
                      className={`space-y-1 rounded-xl border p-2.5 transition-colors ${clickable ? "cursor-pointer hover:border-red-500/40 hover:bg-red-500/5" : ""} ${isActive ? "border-red-500/50 bg-red-500/10" : "border-border bg-background/60"}`}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="text-xs font-semibold text-foreground truncate">
                          {formatFlagCode(item.flag_code)}
                        </span>
                        <span className="text-xs font-bold tabular-nums text-red-700 dark:text-red-400 shrink-0">
                          {item.pu_count.toLocaleString()}
                        </span>
                      </div>

                      <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                        <div
                          className="h-full rounded-full bg-red-500/80"
                          style={{ width: `${pct}%` }}
                        />
                      </div>

                      {summary.party_outcomes_ready && (item.lost_pu_count > 0 || item.won_pu_count > 0) && (
                        <div className="flex items-center justify-between gap-2 text-[10px] tabular-nums pt-0.5">
                          <span className="text-muted-foreground truncate">{partyLabel} outcome</span>
                          <div className="flex items-center gap-2 shrink-0 font-semibold">
                            <span className="text-red-700 dark:text-red-400">
                              {item.lost_pu_count.toLocaleString()} lost
                            </span>
                            <span className="text-emerald-700 dark:text-emerald-400">
                              {item.won_pu_count.toLocaleString()} won
                            </span>
                          </div>
                        </div>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}

            {source === "inec" && !summary.party_outcomes_ready && codes.length > 0 && (
              <p className="text-[10.5px] text-muted-foreground pt-1">
                Building {partyLabel} won/lost counts for INEC flagged sheets in the background — refresh shortly to see party impact.
              </p>
            )}
          </div>
        </>
      )}
    </aside>
  );
}
