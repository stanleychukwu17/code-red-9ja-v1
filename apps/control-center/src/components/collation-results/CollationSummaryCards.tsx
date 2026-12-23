import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { AlertTriangle } from "lucide-react";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getCollationResultsSummary } from "#/lib/server/election-results";

type CollationTierKey = "ec8a" | "ec8b" | "ec8c" | "ec8d";

type CollationTierMeta = {
  key: CollationTierKey;
  code: string;
  tier: string;
  officer: string;
};

type CollationTierSummary = {
  code: string;
  total: number;
  processed: number;
  pending: number;
  flagged: number;
  pct: number;
};

type CollationSummaryResponse = {
  success?: boolean;
  data?: Partial<Record<CollationTierKey, CollationTierSummary>>;
};

// Names and officers for each result form level (EC8A–EC8D).
const COLLATION_TIER_META: CollationTierMeta[] = [
  {
    key: "ec8a",
    code: "EC8A",
    tier: "Polling Unit",
    officer: "Presiding Officer (PO)",
  },
  {
    key: "ec8b",
    code: "EC8B",
    tier: "Ward Collation",
    officer: "Ward Collation Officer (WCO)",
  },
  {
    key: "ec8c",
    code: "EC8C",
    tier: "LGA Collation",
    officer: "LGA Collation Officer (LGACO)",
  },
  {
    key: "ec8d",
    code: "EC8D",
    tier: "State Collation",
    officer: "State Returning Officer (SRO)",
  },
];

const FLAGGED_TIERS = [
  { key: "ec8b", code: "EC8B", label: "Wards Flagged" },
  { key: "ec8c", code: "EC8C", label: "LGAs Flagged" },
  { key: "ec8d", code: "EC8D", label: "States Flagged" },
] as const;

export function CollationSummaryCards() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const {
    stateId,
    selectorType,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
  } = useOperationalFilters();

  // Filters sent to the server when loading the counts.
  const summaryFilters = {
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

  // Load result counts for each level (EC8A–EC8D).
  const fetchSummary = useServerFn(getCollationResultsSummary);
  const { data: summaryResponse } = useQuery<CollationSummaryResponse>({
    queryKey: [...QUERY_KEYS.collationResults.summary, summaryFilters],
    queryFn: () => fetchSummary({
      data: { ...summaryFilters, partyId: party?.id as number },
    }),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });
  const summary = summaryResponse?.data;

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title="Summary"
        description="Upload progress and disputed sheets across EC8A–EC8D"
      />

      {/* Waterfall Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
        {COLLATION_TIER_META.map((meta) => {
          const stats = summary?.[meta.key];
          const processed = stats?.processed ?? 0;
          const pending = stats?.pending ?? 0;
          const pct = stats?.pct ?? 0;

          return (
            <div
              key={meta.code}
              className="p-4 rounded-2xl bg-card border border-border space-y-3 shadow-xs"
            >
              <div className="flex items-center justify-between">
                <span className="font-mono text-sm font-black text-foreground px-2 py-0.5 rounded bg-muted border border-border">
                  {meta.code}
                </span>
                <span className="text-base font-mono font-bold text-emerald-600 dark:text-emerald-400 tabular-nums">{pct}%</span>
              </div>
              <div>
                <h3 className="text-base font-bold text-foreground">{meta.tier}</h3>
                <p className="text-xs text-muted-foreground line-clamp-1">{meta.officer}</p>
              </div>
              <div className="w-full bg-muted rounded-full h-2 overflow-hidden">
                <div className="bg-emerald-500 h-2 rounded-full transition-all" style={{ width: `${pct}%` }} />
              </div>
              <div className="flex justify-between text-sm text-muted-foreground font-mono tabular-nums">
                <span>{processed.toLocaleString()} done</span>
                <span className="text-muted-foreground/80">{pending.toLocaleString()} left</span>
              </div>
            </div>
          );
        })}
      </div>

      {/* Flagged Summary Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
        {FLAGGED_TIERS.map((item) => {
          const flagged = summary?.[item.key]?.flagged ?? 0;
          const processed = summary?.[item.key]?.processed ?? 0;
          const hasFlags = flagged > 0;
          const flagPct = processed > 0 ? Math.round((flagged / processed) * 1000) / 10 : 0;

          return (
            <div
              key={item.key}
              className={`relative overflow-hidden p-4 rounded-2xl bg-card border shadow-xs transition-colors ${hasFlags
                ? "border-amber-500/40"
                : "border-border"
                }`}
            >
              {/* Accent bar along the left edge when disputes exist */}
              <div
                className={`absolute inset-y-0 left-0 w-1 ${hasFlags ? "bg-amber-500" : "bg-muted-foreground/20"}`}
              />

              <div className="pl-2 space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-sm font-bold text-foreground px-2 py-0.5 rounded bg-muted border border-border">
                      {item.code}
                    </span>
                    <span className="text-base font-semibold text-foreground">
                      {item.label}
                    </span>
                  </div>
                  <span
                    className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold tabular-nums ${hasFlags
                      ? "bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20"
                      : "bg-muted text-muted-foreground border border-border"
                      }`}
                  >
                    <AlertTriangle className="size-3.5" />
                    {hasFlags ? `${flagPct}%` : "Clear"}
                  </span>
                </div>

                <div className="flex items-baseline justify-between gap-2">
                  <span
                    className={`text-3xl font-mono font-black tracking-tight tabular-nums ${hasFlags
                      ? "text-amber-600 dark:text-amber-400"
                      : "text-foreground"
                      }`}
                  >
                    {flagged.toLocaleString()}
                  </span>
                  <span className="text-xs font-mono text-muted-foreground tabular-nums">
                    of {processed.toLocaleString()} uploaded
                  </span>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
