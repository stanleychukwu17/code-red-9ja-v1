/**
 * @file Result Figures - Operations View
 * @description Operational drill-down table tracking party readiness across geographical units.
 */

import { useState, useEffect } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { OperationsTable } from "#/components/Tables";
import type { OperationsUnitItem } from "#/lib/server/election-operations";
import { getOperationsBreakdown } from "#/lib/server/election-operations";
import { useUserParty } from "#/hooks/useUserParty";
import { useElection } from "#/hooks/useElection";
import { RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-figures/operations")({
  head: () => getPageHeader({ title: "Result Figures - Operations | Free9ja Control Center" }),
  component: ResultFiguresOperationsPage,
});

function ResultFiguresOperationsPage() {
  const { party } = useUserParty();
  const { selectedElection, selectedGroup } = useElection();

  const [drillDown, setDrillDown] = useState<{
    stateId?: number;
    lgaId?: number;
    wardId?: number;
  }>({});

  // Reset local drill-down when active election or group changes
  useEffect(() => {
    setDrillDown({});
  }, [selectedElection?.id, selectedGroup?.id]);

  const stateId = drillDown.stateId ?? (selectedElection?.state_id as number | undefined) ?? undefined;
  const lgaId = drillDown.lgaId ?? (selectedElection?.lga_id as number | undefined) ?? undefined;
  const wardId = drillDown.wardId ?? (selectedElection?.ward_id as number | undefined) ?? undefined;

  const fetchBreakdown = useServerFn(getOperationsBreakdown);

  const computedTitle = wardId
    ? "Polling Units"
    : lgaId
      ? "Wards"
      : stateId
        ? "LGAs"
        : "States";

  const { data, isLoading } = useQuery({
    queryKey: [
      "result-figures-operations",
      selectedElection?.id,
      selectedGroup?.id,
      party?.id,
      wardId,
      lgaId,
      stateId,
    ],
    queryFn: async () => {
      if (!selectedElection?.id && !selectedGroup?.id) return null;
      return fetchBreakdown({
        data: {
          electionId: selectedElection?.id,
          electionGroupId: selectedGroup?.id,
          partyId: party?.id,
          stateId,
          lgaId,
          wardId,
          limit: 150,
        },
      });
    },
    enabled: !!(selectedElection?.id || selectedGroup?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const payload = (data as any)?.data || data;
  const rawData = payload?.data || payload;
  const items: OperationsUnitItem[] = Array.isArray(rawData?.units)
    ? rawData.units
    : [];

  const unitTitle = rawData?.unit_title || computedTitle;
  const unitType = (rawData?.unit_type || "").toLowerCase();
  const supervisorTitle = rawData?.supervisor_title || "State Supervisors";

  const handleSelectUnit = (item: OperationsUnitItem) => {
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
          Loading operations breakdown...
        </div>
      ) : !selectedElection?.id && !selectedGroup?.id ? (
        <div className="py-16 text-center text-c-50 text-[15px]">
          Select an election to view operations statistics.
        </div>
      ) : items.length === 0 ? (
        <div className="py-16 text-center text-c-50 text-[15px]">
          No election operations data available for this scope.
        </div>
      ) : (
        <OperationsTable
          items={items}
          unitTitle={unitTitle}
          unitType={unitType}
          supervisorTitle={supervisorTitle}
          onSelectUnit={isDrillAble ? handleSelectUnit : undefined}
        />
      )}
    </div>
  );
}
