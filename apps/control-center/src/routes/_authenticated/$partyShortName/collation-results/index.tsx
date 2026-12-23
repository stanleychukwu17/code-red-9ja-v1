/**
 * @file Collation Results View
 * @description Tracks EC8B (ward), EC8C (LGA), and EC8D (state) collation result sheets uploaded by supervisors.
 */

import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { useState } from "react";
import {
  StateBreakdownToolbar,
  type BreakdownFilters,
  type TierPctFilter,
} from "#/components/collation-results/StateBreakdownToolbar";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getCollationStateBreakdown } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/")({
  head: () => getPageHeader({
    title: "Collation Results",
  }),
  component: CollationResultsPage,
});

type CollationStateBreakdownRow = {
  state_id: number;
  state_name: string;
  total_pus: number;
  ec8a_uploaded: number;
  total_wards: number;
  ec8b_uploaded: number;
  total_lgas: number;
  ec8c_uploaded: number;
  total_states: number;
  ec8d_uploaded: number;
};

type CollationStateBreakdownResponse = {
  success?: boolean;
  data?: CollationStateBreakdownRow[];
};

// Turn done/total into a whole percentage (0 if total is 0).
function calcPct(done: number, total: number) {
  return total > 0 ? Math.round((done / total) * 100) : 0;
}

// Check if a percentage matches the chosen filter.
function matchesPctFilter(pct: number, filter: TierPctFilter) {
  switch (filter) {
    case "lte25":
      return pct <= 25;
    case "lte50":
      return pct <= 50;
    case "lte75":
      return pct <= 75;
    case "gte90":
      return pct >= 90;
    case "eq100":
      return pct === 100;
    default:
      return true;
  }
}

// Format "done/total (pct%)" and pick a color based on progress.
function formatProgressCell(done: number, total: number) {
  const pct = calcPct(done, total);
  let colorClass = "text-muted-foreground";
  if (pct >= 100) {
    colorClass = "text-emerald-600 dark:text-emerald-400";
  } else if (pct >= 75) {
    colorClass = "text-blue-600 dark:text-blue-400";
  } else if (pct >= 50) {
    colorClass = "text-amber-600 dark:text-amber-400";
  } else if (pct >= 25) {
    colorClass = "text-orange-600 dark:text-orange-400";
  } else if (pct > 0) {
    colorClass = "text-red-600 dark:text-red-400";
  }

  return { text: `${done}/${total} (${pct}%)`, colorClass };
}

// Overview page showing collation upload progress by state.
function CollationResultsPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { activeLocationLabel, stateId } = useOperationalFilters();
  const [searchState, setSearchState] = useState("");
  const [breakdownFilters, setBreakdownFilters] = useState<BreakdownFilters>({
    ec8a: "all", ec8b: "all", ec8c: "all", ec8d: "all",
  });
  const filters = {
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    stateId,
  };

  // Update one filter at a time.
  const handleFilterChange = <K extends keyof BreakdownFilters>(
    key: K,
    value: BreakdownFilters[K],
  ) => {
    setBreakdownFilters((prev) => ({ ...prev, [key]: value }));
  };



  // Load upload progress for every state.
  const fetchBreakdown = useServerFn(getCollationStateBreakdown);
  const { data: breakdownResponse, isLoading } = useQuery<CollationStateBreakdownResponse>({
    queryKey: [...QUERY_KEYS.collationResults.stateBreakdown, filters],
    queryFn: () => fetchBreakdown({
      data: { ...filters, partyId: party?.id as number },
    }),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  // Keep only states that match the search and selected filters.
  const rows = breakdownResponse?.data ?? [];
  const filteredRows = rows.filter((s) => {
    if (searchState && !s.state_name.toLowerCase().includes(searchState.toLowerCase())) {
      return false;
    }
    if (!matchesPctFilter(calcPct(s.ec8a_uploaded, s.total_pus), breakdownFilters.ec8a)) {
      return false;
    }
    if (!matchesPctFilter(calcPct(s.ec8b_uploaded, s.total_wards), breakdownFilters.ec8b)) {
      return false;
    }
    if (!matchesPctFilter(calcPct(s.ec8c_uploaded, s.total_lgas), breakdownFilters.ec8c)) {
      return false;
    }

    // Check if the state form (EC8D) is uploaded or still pending.
    if (breakdownFilters.ec8d === "uploaded" && s.ec8d_uploaded < s.total_states) {
      return false;
    }
    if (breakdownFilters.ec8d === "pending" && s.ec8d_uploaded >= s.total_states) {
      return false;
    }
    return true;
  });

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Collation Results (${activeLocationLabel})`}
        description="Ward (EC8B), LGA (EC8C), and State (EC8D) collation result sheets uploaded by supervisors"
        shownCount={filteredRows.length}
        totalCount={rows.length}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view collation results.
        </div>
      ) : (
        /* State Aggregations Table */
        <div className="rounded-2xl bg-card border border-border p-5 space-y-4 shadow-xs">
          {/* Table title and state search input */}
          <StateBreakdownToolbar
            searchState={searchState}
            onSearchChange={setSearchState}
            filters={breakdownFilters}
            onFilterChange={handleFilterChange}
          />

          <div className="overflow-x-auto">
            <table className="w-full text-left text-base">
              {/* Column headers for each collation tier */}
              <thead className="border-b border-border text-muted-foreground uppercase tracking-wider text-sm">
                <tr>
                  <th className="py-3.5 px-3">State</th>
                  <th className="py-3.5 px-3">EC8A Uploaded</th>
                  <th className="py-3.5 px-3">EC8B (Wards)</th>
                  <th className="py-3.5 px-3">EC8C (LGAs)</th>
                  <th className="py-3.5 px-3">EC8D (State)</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border text-foreground tabular-nums">
                {isLoading ? (
                  <tr>
                    <td colSpan={5} className="py-8 text-center text-sm text-muted-foreground">
                      Loading state breakdown...
                    </td>
                  </tr>
                ) : filteredRows.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="py-8 text-center text-sm text-muted-foreground">
                      No states found.
                    </td>
                  </tr>
                ) : (
                  filteredRows.map((row) => {
                    const ec8a = formatProgressCell(row.ec8a_uploaded, row.total_pus);
                    const ec8b = formatProgressCell(row.ec8b_uploaded, row.total_wards);
                    const ec8c = formatProgressCell(row.ec8c_uploaded, row.total_lgas);
                    const ec8d = formatProgressCell(row.ec8d_uploaded, row.total_states);

                    return (
                      <tr key={row.state_id} className="hover:bg-muted/40 transition-colors">
                        <td className="py-4 px-3 font-bold text-foreground">{row.state_name}</td>
                        <td className={`py-4 px-3 font-mono font-semibold ${ec8a.colorClass}`}>
                          {ec8a.text}
                        </td>
                        <td className={`py-4 px-3 font-mono font-semibold ${ec8b.colorClass}`}>
                          {ec8b.text}
                        </td>
                        <td className={`py-4 px-3 font-mono font-semibold ${ec8c.colorClass}`}>
                          {ec8c.text}
                        </td>
                        <td className={`py-4 px-3 font-mono font-semibold ${ec8d.colorClass}`}>
                          {ec8d.text}
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div >
  );
}
