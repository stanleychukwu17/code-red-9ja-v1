import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Award, CheckCircle2, Loader2, XCircle } from "lucide-react";
import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { FILTER_LABEL_CLASS } from "@repo/ui/components/selects/filter-select";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getStates } from "#/lib/server/countries";
import { getLGAs, getWards } from "#/lib/server/applications";
import { getCollationRollupComparison, type CollationRollupSnapshot } from "#/lib/server/election-results";

export type RollupScopeType = "ward" | "lga" | "state";

const FORM_TYPE_BY_SCOPE: Record<RollupScopeType, "EC8B" | "EC8C" | "EC8D"> = {
  ward: "EC8B",
  lga: "EC8C",
  state: "EC8D",
};

const ROLLUP_LABEL_BY_SCOPE: Record<RollupScopeType, string> = {
  ward: "Ward rollup",
  lga: "LGA rollup",
  state: "State rollup",
};

const SCOPE_NOUN: Record<RollupScopeType, string> = {
  ward: "ward",
  lga: "LGA",
  state: "state",
};

type CollationRollupSumsTabViewProps = {
  scopeType: RollupScopeType;
  title: string;
  description: string;
};

function computeShare(votes: number, totalValid: number): string {
  if (totalValid <= 0) return "0.00%";
  return `${((votes / totalValid) * 100).toFixed(2)}%`;
}

// Requires selecting a single Ward, LGA, or State and displays its Agent vs INEC rollup in a result-figures layout.
export function CollationRollupSumsTabView({ scopeType, title, description }: CollationRollupSumsTabViewProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection, selectedStateId, selectedDistrictId, selectedFederalConstituencyId, selectedLGAId, selectedWardId } = useElection();
  const { stateId, stateName, senatorialDistrictId, federalConstituencyId, lgaId, lgaName, wardId, wardName, setStateId, setLgaId, setWardId, setLocationName } = useOperationalFilters();
  const { partyLogoMap } = useActiveParties();

  const partyId = party?.id;
  const electionGroupId = selectedGroup?.id;
  const electionId = selectedElection?.id;
  const formType = FORM_TYPE_BY_SCOPE[scopeType];

  const activeScopeId = scopeType === "ward" ? wardId : scopeType === "lga" ? lgaId : stateId;
  const scopeNoun = SCOPE_NOUN[scopeType];

  const activeScopeLabel = useMemo(() => {
    if (scopeType === "ward") return [wardName, lgaName, stateName].filter(Boolean).join(" · ");
    if (scopeType === "lga") return [lgaName, stateName].filter(Boolean).join(" · ");
    return stateName || "";
  }, [scopeType, wardName, lgaName, stateName]);

  const fetchComparison = useServerFn(getCollationRollupComparison);
  const { data: res, isLoading, isError, error } = useQuery({
    queryKey: [...QUERY_KEYS.collationResults.rollupComparison, partyId, electionGroupId, electionId, formType, activeScopeId],
    queryFn: async () => {
      const response = await fetchComparison({
        data: {
          partyId: partyId as number,
          electionGroupId: electionGroupId as number,
          electionId: electionId as number,
          formType,
          scopeId: activeScopeId as number,
        },
      });
      if (!response?.success) {
        throw new Error(response?.message || `Failed to load ${scopeNoun} rollup figures`);
      }
      return response.data ?? null;
    },
    enabled: Boolean(partyId && electionGroupId && electionId && activeScopeId),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const agent = res?.agent ?? null;
  const inec = res?.inec ?? null;
  const hasAnyRollup = Boolean(agent || inec);

  return (
    <div className="space-y-6">
      <ResultsPageHeader title={title} description={description} />

      {/* Cascading unit selector synced with the global header filter bar */}
      <div className="flex flex-wrap items-end gap-3 rounded-2xl border border-border bg-card p-4">
        <div className="space-y-1">
          <span className={FILTER_LABEL_CLASS}>State:</span>
          <SelectState
            selectedId={stateId}
            countryOriginalId={161}
            disabled={Boolean(selectedStateId)}
            fetchStates={getStates}
            showAll="Select state"
            update={(state) => setStateId(state?.id ? Number(state.id) : undefined, state?.name)}
            onResolved={(state) => setLocationName("stateName", state.name)}
            size="sm"
            className="h-9 text-xs rounded-lg min-w-44 bg-muted/50 border-border"
          />
        </div>

        {(scopeType === "lga" || scopeType === "ward") && (
          <div className="space-y-1">
            <span className={FILTER_LABEL_CLASS}>LGA:</span>
            <SelectLga
              selectedId={lgaId}
              stateId={stateId}
              senatorialDistrictId={senatorialDistrictId ?? selectedDistrictId}
              federalConstituencyId={federalConstituencyId ?? selectedFederalConstituencyId}
              disabled={!stateId || Boolean(selectedLGAId)}
              fetchLGAs={getLGAs}
              showAll="Select LGA"
              update={(lga) => setLgaId(lga?.id ? Number(lga.id) : undefined, lga?.name)}
              onResolved={(lga) => setLocationName("lgaName", lga.name)}
              size="sm"
              className="h-9 text-xs rounded-lg min-w-44 bg-muted/50 border-border"
            />
          </div>
        )}

        {scopeType === "ward" && (
          <div className="space-y-1">
            <span className={FILTER_LABEL_CLASS}>Ward:</span>
            <SelectWard
              selectedId={wardId}
              lgaId={lgaId}
              stateId={stateId}
              disabled={!lgaId || Boolean(selectedWardId)}
              fetchWards={getWards}
              showAll="Select ward"
              update={(ward) => setWardId(ward?.id ? Number(ward.id) : undefined, ward?.name)}
              onResolved={(ward) => setLocationName("wardName", ward.name)}
              size="sm"
              className="h-9 text-xs rounded-lg min-w-48 bg-muted/50 border-border"
            />
          </div>
        )}
      </div>

      {/* Content states mirroring /result-figures */}
      {!electionId ? (
        <div className="rounded-2xl border border-red-500/20 bg-red-500/10 p-6 text-center">
          <p className="text-sm font-medium text-red-700 dark:text-red-400">
            Please select an election from the filter bar above to view {scopeNoun} rollup figures.
          </p>
        </div>
      ) : !activeScopeId ? (
        <div className="rounded-2xl border border-border bg-card p-8 text-center">
          <p className="text-sm text-muted-foreground">
            Select a {scopeNoun} above to view rollup figures.
          </p>
        </div>
      ) : isLoading ? (
        <div className="flex items-center justify-center gap-2 rounded-2xl border border-border bg-card p-10 text-muted-foreground">
          <Loader2 className="size-4 animate-spin" />
          <span className="text-sm">Loading {scopeNoun} rollup figures...</span>
        </div>
      ) : isError ? (
        <div className="rounded-2xl border border-red-500/20 bg-red-500/10 p-6 text-center">
          <p className="text-sm font-medium text-red-700 dark:text-red-400">
            {(error as Error)?.message || `Failed to load ${scopeNoun} rollup figures`}
          </p>
        </div>
      ) : !hasAnyRollup ? (
        <div className="rounded-2xl border border-border bg-card p-8 text-center space-y-1">
          <p className="text-sm font-semibold text-foreground">No rollup uploaded yet</p>
          <p className="text-xs text-muted-foreground">
            Once polling unit EC8A sheets are uploaded and rolled up for this {scopeNoun}, the totals will appear here.
          </p>
        </div>
      ) : (
        <RollupFiguresTable
          scopeType={scopeType}
          scopeLabel={activeScopeLabel || `Unit #${activeScopeId}`}
          agent={agent}
          inec={inec}
          partyLogoMap={partyLogoMap}
        />
      )}
    </div>
  );
}

type RollupFiguresTableProps = {
  scopeType: RollupScopeType;
  scopeLabel: string;
  agent: CollationRollupSnapshot | null;
  inec: CollationRollupSnapshot | null;
  partyLogoMap: Map<string, string>;
};

// Renders a single unit's ballot totals strip and side-by-side Agent vs INEC party vote table.
function RollupFiguresTable({ scopeType, scopeLabel, agent, inec, partyLogoMap }: RollupFiguresTableProps) {
  const { partyRows, maxVotes } = useMemo(() => {
    // Index agent rollup vote counts by party short name (already trimmed and uppercase)
    const agentVotesByParty = new Map<string, number>();
    for (const vote of agent?.party_votes ?? []) {
      const partyShortName = vote.party_short_name;
      if (partyShortName) agentVotesByParty.set(partyShortName, vote.vote_count ?? 0);
    }

    // Index INEC rollup vote counts by party short name (already trimmed and uppercase)
    const inecVotesByParty = new Map<string, number>();
    for (const vote of inec?.party_votes ?? []) {
      const partyShortName = vote.party_short_name;
      if (partyShortName) inecVotesByParty.set(partyShortName, vote.vote_count ?? 0);
    }

    // Deduplicate all party short names appearing in either agent or INEC rollups
    const partyShortNames = new Set<string>([...agentVotesByParty.keys(), ...inecVotesByParty.keys()]);

    // Combine agent and INEC totals per party (keep undefined when that source has no rollup yet)
    const merged = Array.from(partyShortNames).map((partyShortName) => {
      const agentVotes = agent ? (agentVotesByParty.get(partyShortName) ?? 0) : undefined;
      const inecVotes = inec ? (inecVotesByParty.get(partyShortName) ?? 0) : undefined;
      return {
        partyShortName,
        agentVotes,
        inecVotes,
        peak: Math.max(agentVotes ?? 0, inecVotes ?? 0),
      };
    });

    merged.sort((a, b) => b.peak - a.peak || a.partyShortName.localeCompare(b.partyShortName));
    return { partyRows: merged, maxVotes: Math.max(...merged.map((row) => row.peak), 0) };
  }, [agent, inec]);

  const stats = [
    { label: "Registered", agent: agent?.registered_voters, inec: inec?.registered_voters },
    { label: "Accredited", agent: agent?.accredited_voters, inec: inec?.accredited_voters },
    { label: "Votes Cast", agent: agent?.votes_cast, inec: inec?.votes_cast },
    { label: "Valid Votes", agent: agent?.valid_votes, inec: inec?.valid_votes },
    { label: "Rejected", agent: agent?.rejected_votes, inec: inec?.rejected_votes },
  ];

  const agentPuCount = agent?.uploaded_count ?? 0;
  const inecPuCount = inec?.uploaded_count ?? 0;

  return (
    <div className="space-y-4">
      {/* Header status bar */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-base font-bold uppercase tracking-wide text-foreground">
            {ROLLUP_LABEL_BY_SCOPE[scopeType]}
          </span>
          <span className="text-sm text-muted-foreground">· {scopeLabel}</span>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-xs tabular-nums">
          <span className="text-muted-foreground">
            Agent:{" "}
            <strong className="text-foreground">
              {agent ? `${agentPuCount.toLocaleString()} ${agentPuCount === 1 ? "PU" : "PUs"}` : "—"}
            </strong>
          </span>
          <span className="text-muted-foreground">
            INEC:{" "}
            <strong className="text-foreground">
              {inec ? `${inecPuCount.toLocaleString()} ${inecPuCount === 1 ? "PU" : "PUs"}` : "—"}
            </strong>
          </span>
        </div>
      </div>

      {/* Ballot totals strip */}
      <div className="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
        {stats.map((item) => {
          const hasBoth = item.agent !== undefined && item.inec !== undefined;
          const mismatch = hasBoth && item.agent !== item.inec;

          return (
            <div
              key={item.label}
              className={`rounded-xl border p-3 space-y-1.5 ${mismatch ? "border-red-500/30 bg-red-500/5" : "border-border bg-card"}`}
            >
              <p className="text-[11px] font-medium text-muted-foreground">{item.label}</p>
              <div className="flex items-center justify-between text-xs tabular-nums">
                <span className="text-muted-foreground">Agent</span>
                <span className={`font-bold ${mismatch ? "text-red-700 dark:text-red-400" : "text-foreground"}`}>
                  {item.agent !== undefined ? item.agent.toLocaleString() : "—"}
                </span>
              </div>
              <div className="flex items-center justify-between text-xs tabular-nums">
                <span className="text-muted-foreground">INEC</span>
                <span className={`font-bold ${mismatch ? "text-red-700 dark:text-red-400" : "text-foreground"}`}>
                  {item.inec !== undefined ? item.inec.toLocaleString() : "—"}
                </span>
              </div>
            </div>
          );
        })}
      </div>

      {/* Party vote breakdown table */}
      <div className="rounded-2xl border border-border bg-card overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h2 className="text-sm font-bold text-foreground">Party Votes</h2>
          <span className="text-xs text-muted-foreground">{partyRows.length} parties</span>
        </div>

        {partyRows.length === 0 ? (
          <div className="p-6 text-center text-xs text-muted-foreground">
            No party vote rollups available yet for this {SCOPE_NOUN[scopeType]}.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm min-w-150">
              <thead className="bg-muted/40 text-[11px] uppercase tracking-wider text-muted-foreground border-b border-border">
                <tr>
                  <th className="text-left font-semibold px-4 py-2.5">Party</th>
                  <th className="text-right font-semibold px-4 py-2.5">Agent</th>
                  <th className="text-right font-semibold px-4 py-2.5">INEC</th>
                  <th className="text-right font-semibold px-4 py-2.5">Diff</th>
                  <th className="text-center font-semibold px-4 py-2.5 w-28">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {partyRows.map((p, idx) => {
                  const logoUrl = partyLogoMap.get(p.partyShortName);
                  const hasBoth = p.agentVotes !== undefined && p.inecVotes !== undefined;
                  const diff = hasBoth ? p.agentVotes! - p.inecVotes! : undefined;
                  const mismatch = hasBoth && diff !== 0;
                  const isLeader = maxVotes > 0 && p.peak === maxVotes;

                  return (
                    <tr key={p.partyShortName} className={mismatch ? "bg-red-500/5" : ""}>
                      <td className="px-4 py-2.5">
                        <div className="flex items-center gap-2.5 min-w-0">
                          <span className="w-5 text-xs font-semibold tabular-nums text-muted-foreground shrink-0">
                            {idx + 1}
                          </span>
                          {logoUrl ? (
                            <img
                              src={logoUrl}
                              alt={p.partyShortName}
                              className="size-6 rounded-full object-contain border border-border bg-background shrink-0"
                            />
                          ) : (
                            <span className="size-6 rounded-full border border-border bg-muted flex items-center justify-center text-[9px] font-bold text-foreground shrink-0">
                              {p.partyShortName}
                            </span>
                          )}
                          <span className="text-sm font-semibold text-foreground">{p.partyShortName}</span>
                          {isLeader && (
                            <span className="inline-flex items-center gap-0.5 rounded bg-emerald-500 px-1.5 py-0.5 text-[9px] font-semibold text-white">
                              <Award className="size-2.5" />
                              Lead
                            </span>
                          )}
                        </div>
                      </td>

                      <td className="px-4 py-2.5 text-right tabular-nums">
                        {p.agentVotes !== undefined ? (
                          <div className="flex items-center justify-end gap-2">
                            <span className="text-xs text-muted-foreground">
                              {computeShare(p.agentVotes, agent?.valid_votes ?? 0)}
                            </span>
                            <span className="min-w-12 text-sm font-bold text-foreground">
                              {p.agentVotes.toLocaleString()}
                            </span>
                          </div>
                        ) : (
                          <span className="text-sm text-muted-foreground">—</span>
                        )}
                      </td>

                      <td className="px-4 py-2.5 text-right tabular-nums">
                        {p.inecVotes !== undefined ? (
                          <div className="flex items-center justify-end gap-2">
                            <span className="text-xs text-muted-foreground">
                              {computeShare(p.inecVotes, inec?.valid_votes ?? 0)}
                            </span>
                            <span className="min-w-12 text-sm font-bold text-foreground">
                              {p.inecVotes.toLocaleString()}
                            </span>
                          </div>
                        ) : (
                          <span className="text-sm text-muted-foreground">—</span>
                        )}
                      </td>

                      <td className={`px-4 py-2.5 text-right text-xs font-semibold tabular-nums ${mismatch ? "text-red-700 dark:text-red-400" : "text-muted-foreground"}`}>
                        {diff === undefined ? "—" : diff === 0 ? "0" : diff > 0 ? `+${diff.toLocaleString()}` : diff.toLocaleString()}
                      </td>

                      <td className="px-4 py-2.5 text-center">
                        {!hasBoth ? (
                          <span className="text-[11px] text-muted-foreground">Pending</span>
                        ) : mismatch ? (
                          <span className="inline-flex items-center gap-1 rounded-full border border-red-500/20 bg-red-500/10 px-2 py-0.5 text-[11px] font-semibold text-red-700 dark:text-red-400">
                            <XCircle className="size-3" /> Mismatch
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1 rounded-full border border-emerald-500/20 bg-emerald-500/10 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-400">
                            <CheckCircle2 className="size-3" /> Match
                          </span>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
