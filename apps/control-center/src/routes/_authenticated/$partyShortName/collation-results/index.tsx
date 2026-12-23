/**
 * @file Collation Results View
 * @description Tracks EC8B (ward), EC8C (LGA), and EC8D (state) collation result sheets uploaded by supervisors.
 */

import { createFileRoute } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useState } from "react";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/collation-results/")({
  head: () => getPageHeader({
    title: "Collation Results",
  }),
  component: CollationResultsPage,
});

function CollationResultsPage() {
  const { selectedElection } = useElection();
  const { activeLocationLabel } = useOperationalFilters();
  const [searchState, setSearchState] = useState("");

  return (
    <div className="space-y-6">
      <ResultsPageHeader
        title={`Collation Results (${activeLocationLabel})`}
        description="Ward (EC8B), LGA (EC8C), and State (EC8D) collation result sheets uploaded by supervisors"
        shownCount={0}
        totalCount={0}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          Please select an election from the filter bar above to view collation results.
        </div>
      ) : (
        /* State Aggregations Table */
        <div className="rounded-2xl bg-card border border-border p-5 space-y-4 shadow-xs">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <h2 className="text-base font-bold text-foreground">Geopolitical State Breakdown</h2>
            <div className="relative w-full sm:w-64">
              <Search className="size-4 text-muted-foreground absolute left-3 top-2.5" />
              <input
                type="text"
                placeholder="Filter states..."
                value={searchState}
                onChange={(e) => setSearchState(e.target.value)}
                className="w-full bg-background border border-border rounded-xl pl-9 pr-3 py-1.5 text-xs text-foreground placeholder:text-muted-foreground outline-none focus:border-primary"
              />
            </div>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-border text-muted-foreground uppercase tracking-wider text-[10px]">
                <tr>
                  <th className="py-2.5 px-3">State</th>
                  <th className="py-2.5 px-3">Total PUs</th>
                  <th className="py-2.5 px-3">EC8A Uploaded</th>
                  <th className="py-2.5 px-3">EC8B (Wards)</th>
                  <th className="py-2.5 px-3">EC8C (LGAs)</th>
                  <th className="py-2.5 px-3">EC8D Status</th>
                  <th className="py-2.5 px-3 text-right">Audit Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border text-foreground">
                {[
                  { name: "Lagos", pus: 13325, ec8a: 11200, wards: "245/245", lgas: "18/20", ec8d: "In Collation", audit: "Clean" },
                  { name: "Kano", pus: 11222, ec8a: 9840, wards: "484/484", lgas: "40/44", ec8d: "In Collation", audit: "Flagged (2)" },
                  { name: "Rivers", pus: 6866, ec8a: 4210, wards: "180/319", lgas: "12/23", ec8d: "Awaiting", audit: "Flagged (5)" },
                  { name: "Kaduna", pus: 8012, ec8a: 6940, wards: "220/255", lgas: "19/23", ec8d: "In Collation", audit: "Clean" },
                  { name: "Oyo", pus: 6390, ec8a: 5800, wards: "310/351", lgas: "29/33", ec8d: "In Collation", audit: "Clean" },
                  { name: "Anambra", pus: 5720, ec8a: 4900, wards: "290/326", lgas: "18/21", ec8d: "In Collation", audit: "Clean" },
                  { name: "FCT Abuja", pus: 2822, ec8a: 2822, wards: "62/62", lgas: "6/6", ec8d: "Declared (EC8D)", audit: "Reconciled" },
                ]
                  .filter((s) => !searchState || s.name.toLowerCase().includes(searchState.toLowerCase()))
                  .map((row) => (
                    <tr key={row.name} className="hover:bg-muted/40 transition-colors">
                      <td className="py-3 px-3 font-bold text-foreground">{row.name}</td>
                      <td className="py-3 px-3 font-mono">{row.pus.toLocaleString()}</td>
                      <td className="py-3 px-3 font-mono text-emerald-600 dark:text-emerald-400 font-semibold">
                        {row.ec8a.toLocaleString()} ({Math.round((row.ec8a / row.pus) * 100)}%)
                      </td>
                      <td className="py-3 px-3 font-mono text-muted-foreground">{row.wards}</td>
                      <td className="py-3 px-3 font-mono text-muted-foreground">{row.lgas}</td>
                      <td className="py-3 px-3">
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-muted text-foreground border border-border">
                          {row.ec8d}
                        </span>
                      </td>
                      <td className="py-3 px-3 text-right">
                        <span
                          className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${row.audit.includes("Flagged")
                            ? "bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20"
                            : "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20"
                            }`}
                        >
                          {row.audit}
                        </span>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
