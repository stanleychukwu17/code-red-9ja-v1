/**
 * @file Result Figures - Electoral Units View
 * @description Displays results aggregated across geographic electoral boundaries with interactive drill-down.
 */

import { useState, useEffect } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { ElectoralUnitsTable } from "#/components/Tables";
import type { ElectoralUnitItem } from "#/components/tiles/candidate-result-tile";
import { useElection } from "#/hooks/useElection";
import { RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getElectoralUnitsBreakdown } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-figures/electoral-units")({
  head: () => getPageHeader({ title: "Result Figures - Electoral Units" }),
  component: ResultFiguresElectoralUnitsPage,
});

function ResultFiguresElectoralUnitsPage() {
  const { selectedElection } = useElection();

  const [drillDown, setDrillDown] = useState<{ stateId?: number; lgaId?: number; wardId?: number }>({});

  // Reset local drill-down when active election changes
  useEffect(() => {
    setDrillDown({});
  }, [selectedElection?.id]);

  const stateId = drillDown.stateId ?? (selectedElection?.state_id as number | undefined) ?? undefined;
  const lgaId = drillDown.lgaId ?? (selectedElection?.lga_id as number | undefined) ?? undefined;
  const wardId = drillDown.wardId ?? (selectedElection?.ward_id as number | undefined) ?? undefined;

  // Pick the title for what we are viewing
  const computedTitle = wardId ? "Polling Units" : lgaId ? "Wards" : stateId ? "LGAs" : "States";

  const fetchBreakdown = useServerFn(getElectoralUnitsBreakdown);
  const { data, isLoading } = useQuery({
    // Reload data when the election or area changes
    queryKey: ["result-figures-electoral-units", selectedElection?.id, wardId, lgaId, stateId],
    queryFn: async () => {
      if (!selectedElection?.id) return null;
      return fetchBreakdown({
        data: {
          electionId: selectedElection.id,
          stateId,
          lgaId,
          wardId,
          limit: 150,
        },
      });
    },
    enabled: !!selectedElection?.id,
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const rawData = (data as any)?.data || (data as any);
  const items: ElectoralUnitItem[] = Array.isArray(rawData?.units)
    ? rawData.units
    : [];

  const unitTitle = rawData?.unit_title || computedTitle;
  const unitType = (rawData?.unit_type || "").toLowerCase();

  const handleSelectUnit = (item: ElectoralUnitItem) => {
    const unitId = Number(item.id);
    if (!unitId) return;

    if (unitType === "states" || (!unitType && unitTitle === "States")) {
      setDrillDown({ stateId: unitId });
    } else if (unitType === "lgas" || unitTitle === "LGAs") {
      setDrillDown((prev) => ({
        ...prev,
        lgaId: unitId,
        wardId: undefined,
      }));
    } else if (unitType === "wards" || unitTitle === "Wards") {
      setDrillDown((prev) => ({
        ...prev,
        wardId: unitId,
      }));
    }
  };

  const isDrillAble =
    unitType !== "polling_units" && unitTitle !== "Polling Units";
  const hasDrillDown = Object.values(drillDown).some((v) => v !== undefined);

  return (
    <div className="space-y-4">
      {hasDrillDown && (
        <div className="flex items-center gap-2 py-2">
          <button
            type="button"
            onClick={() => setDrillDown({})}
            className="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-1 rounded-md border border-c-20 bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 text-neutral-700 dark:text-neutral-300 transition-colors"
          >
            ← Reset to top-level view
          </button>
        </div>
      )}
      {isLoading ? (
        <div className="py-16 text-center text-c-50 text-[15px]">
          Loading electoral units results...
        </div>
      ) : !selectedElection?.id ? (
        <div className="py-16 text-center text-c-50 text-[15px]">
          Select an election to view electoral units results.
        </div>
      ) : items.length === 0 ? (
        <div className="py-16 text-center text-c-50 text-[15px]">
          No electoral unit results available for this scope.
        </div>
      ) : (
        <ElectoralUnitsTable
          items={items}
          unitTitle={unitTitle}
          onSelectUnit={isDrillAble ? handleSelectUnit : undefined}
        />
      )}
    </div>
  );
}
