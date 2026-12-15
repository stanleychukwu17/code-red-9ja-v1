import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Award, Loader2 } from "lucide-react";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS } from "#/lib/config";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
import { getResultsUploadedPartyTotals } from "#/lib/server/election-results";

type UploadSummaryCardProps = {
  source: "agents" | "inec";
  title: string;
  limit?: number;
};

/**
 * Displays aggregated party vote totals for either agent uploads or INEC uploads
 * scoped to the currently active operational & geo filters.
 */
export function UploadSummaryCard({ source, title, limit = 5 }: UploadSummaryCardProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { partyColorMap, partyLogoMap } = useActiveParties();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId } = useOperationalFilters();

  // Combine the selected election, party, and location filters for the API call
  const filters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    source,
    limit,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  };

  // Fetch total votes for each party matching the active filters (cached for 5 minutes)
  const fetchPartyTotals = useServerFn(getResultsUploadedPartyTotals);
  const { data, isLoading, isError, error } = useQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.partyTotals, filters],
    queryFn: async () =>
      ensureQuerySuccess(
        await fetchPartyTotals({
          data: {
            ...filters,
            partyId: party?.id as number,
          },
        }),
        "Failed to fetch party vote totals",
      ),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: 5 * 60 * 1000,
  });

  // Get the party vote list from the response
  const totals: Array<{ party_short_name: string; total_votes: number; candidate_name?: string }> = data?.data?.totals ?? [];
  // Find the highest vote count (at least 1) so we can scale each bar's width
  const maxVotes = Math.max(...totals.map((r) => Number(r.total_votes ?? 0)), 1);

  return (
    <section className="space-y-3">
      <h3 className="text-sm sm:text-base font-bold text-foreground px-1">{title}</h3>
      <div className="rounded-2xl bg-muted/60 p-4">
        {isLoading ? (
          <div className="py-6 flex justify-center">
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          </div>
        ) : isError ? (
          <p className="py-4 text-center text-xs text-red-600">
            {(error as Error)?.message || "Failed to load vote totals."}
          </p>
        ) : totals.length === 0 ? (
          <p className="py-4 text-center text-xs text-muted-foreground">
            No vote figures recorded yet.
          </p>
        ) : (
          <div className="space-y-4">
            {totals.map((row, idx) => {
              const partyKey = row.party_short_name?.toUpperCase() ?? "";
              const votes = Number(row.total_votes ?? 0);
              const widthPct = Math.max(12, Math.round((votes / maxVotes) * 100));
              const barColor = partyColorMap.get(partyKey) || "#64748B";
              const logoUrl = partyLogoMap.get(partyKey);
              const isLeader = idx === 0 && votes > 0;

              return (
                <div key={partyKey || idx} className="flex items-center gap-3">
                  {logoUrl ? (
                    <img
                      src={logoUrl}
                      alt={row.party_short_name}
                      className="size-10 rounded-full object-cover bg-background border border-border shrink-0"
                    />
                  ) : (
                    <span
                      className="size-10 rounded-full flex items-center justify-center text-[11px] font-bold text-white shrink-0"
                      style={{ backgroundColor: barColor }}
                    >
                      {row.party_short_name}
                    </span>
                  )}

                  <div className="flex-1 min-w-0 space-y-1.5">
                    {isLeader && (
                      <span className="inline-flex items-center gap-1 rounded-md bg-emerald-500 px-2 py-0.5 text-[11px] font-semibold text-white">
                        <Award className="size-3" />
                        Leader
                      </span>
                    )}

                    <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                      <div
                        className="h-full rounded-full"
                        style={{ width: `${widthPct}%`, backgroundColor: barColor }}
                      />
                    </div>

                    <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                      <span className="tabular-nums">
                        {row.party_short_name} - {votes.toLocaleString()}
                      </span>
                      {row.candidate_name && (
                        <span className="inline-flex items-center gap-1.5 text-muted-foreground font-medium truncate">
                          <span className="size-4 rounded-full bg-muted border border-border text-[9px] font-bold text-foreground flex items-center justify-center shrink-0">
                            {row.candidate_name
                              .split(" ")
                              .map((n) => n[0])
                              .join("")
                              .slice(0, 2)
                              .toUpperCase()}
                          </span>
                          <span className="truncate">{row.candidate_name}</span>
                        </span>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </section>
  );
}
