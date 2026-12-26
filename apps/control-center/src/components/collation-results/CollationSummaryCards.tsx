import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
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
  agent_mismatch: number;
  inec_mismatch: number;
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
  { key: "ec8b", code: "EC8B", label: "Wards" },
  { key: "ec8c", code: "EC8C", label: "LGAs" },
  { key: "ec8d", code: "EC8D", label: "States" },
] as const;

export function CollationSummaryCards() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId } = useOperationalFilters();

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

      {/* Flagged & Mismatch Summary Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
        {FLAGGED_TIERS.map((item) => {
          const stats = summary?.[item.key];
          const processed = stats?.processed ?? 0;
          const totalFlagged = stats?.flagged ?? 0;
          const agentMismatch = stats?.agent_mismatch ?? 0;
          const inecMismatch = stats?.inec_mismatch ?? 0;
          const hasIssues = totalFlagged > 0 || agentMismatch > 0 || inecMismatch > 0;

          const rows = [
            { label: "Total Flagged", value: totalFlagged },
            { label: "Agent Mismatch", value: agentMismatch },
            { label: "INEC Mismatch", value: inecMismatch },
          ];

          return (
            <div
              key={item.key}
              className={`p-4 rounded-2xl bg-card border shadow-xs space-y-3 ${hasIssues ? "border-red-500/35" : "border-border"}`}
            >
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <span className="font-mono text-sm font-black text-foreground px-2 py-0.5 rounded bg-muted border border-border">
                    {item.code}
                  </span>
                  <span className="text-base font-bold text-foreground">
                    {item.label}
                  </span>
                </div>
                <span className="text-xs font-mono text-muted-foreground tabular-nums">
                  {processed.toLocaleString()} uploaded
                </span>
              </div>

              <div className="divide-y divide-border">
                {rows.map((row) => (
                  <div
                    key={row.label}
                    className="flex items-center justify-between py-2 first:pt-1 last:pb-0 text-sm"
                  >
                    <span className="text-muted-foreground font-medium">
                      {row.label}
                    </span>
                    <span
                      className={`font-mono font-bold tabular-nums ${row.value > 0
                        ? "text-red-600 dark:text-red-400"
                        : "text-foreground"
                        }`}
                    >
                      {row.value.toLocaleString()}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
