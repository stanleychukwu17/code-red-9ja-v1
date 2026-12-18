/**
 * @file Result Figures Table Layout Containers
 * @description Table wrapper components for candidate standings, electoral unit breakdowns,
 * and operational telemetry in Control Center.
 */

import { useMemo, useState } from "react";
import type { OperationsUnitItem } from "#/lib/server/election-operations";
import {
  type CandidateResultItem,
  CandidateResultTableHeader,
  CandidateResultTableTile,
  type ElectoralUnitItem,
  ElectoralUnitTableHeader,
  ElectoralUnitTableTile,
} from "./tiles/candidate-result-tile";
import {
  OperationsTableHeader,
  OperationsTableTile,
  PollingUnitOperationsTableHeader,
  PollingUnitOperationsTableTile,
} from "./tiles/operations-tile";
import { ElectoralUnitCursorTooltip } from "./tooltips/electoral-unit-tooltip";

/**
 * CandidateResultsTable Component
 * Renders sorted election race results container (ordered descending by vote count).
 */
export function CandidateResultsTable({
  items,
}: {
  items: CandidateResultItem[];
}) {
  const list = Array.isArray(items) ? items : [];
  const sortedList = useMemo(() => {
    return [...list].sort(
      (a, b) =>
        Number(b.vote_count ?? b.votes ?? 0) -
        Number(a.vote_count ?? a.votes ?? 0),
    );
  }, [list]);

  return (
    <div className="w-full overflow-x-auto">
      <CandidateResultTableHeader />
      <div>
        {sortedList.map((data, index) => (
          <CandidateResultTableTile
            key={
              data.party_short_name ||
              data.party?.short_name ||
              data.name ||
              index
            }
            data={data}
            index={index}
          />
        ))}
      </div>
    </div>
  );
}

/**
 * ElectoralUnitsTable Component
 * Renders electoral breakdown table with mouse hover tooltip and hierarchical drill-down navigation.
 */
export function ElectoralUnitsTable({
  items,
  unitTitle = "States",
  isLive = false,
  onSelectUnit,
}: {
  items: ElectoralUnitItem[];
  unitTitle?: string;
  isLive?: boolean;
  onSelectUnit?: (item: ElectoralUnitItem) => void;
}) {
  const list = Array.isArray(items) ? items : [];
  const [hovered, setHovered] = useState<{
    unit: ElectoralUnitItem;
    x: number;
    y: number;
  } | null>(null);

  const isDrillAble = !!onSelectUnit;

  return (
    <div className="w-full overflow-x-auto relative">
      <ElectoralUnitTableHeader
        unitTitle={unitTitle}
        isDrillAble={isDrillAble}
      />
      <div>
        {list.map((data, index) => (
          <ElectoralUnitTableTile
            key={`${data.name}-${data.id || index}`}
            data={data}
            index={index}
            isLive={isLive}
            onClick={
              onSelectUnit
                ? () => {
                  setHovered(null);
                  onSelectUnit(data);
                }
                : undefined
            }
            onMouseEnter={(e) =>
              setHovered({ unit: data, x: e.clientX, y: e.clientY })
            }
            onMouseMove={(e) =>
              setHovered({ unit: data, x: e.clientX, y: e.clientY })
            }
            onMouseLeave={() => setHovered(null)}
          />
        ))}
      </div>

      <ElectoralUnitCursorTooltip
        isOpen={!!hovered}
        x={hovered?.x ?? 0}
        y={hovered?.y ?? 0}
        unit={hovered?.unit ?? null}
        unitTitle={unitTitle}
        isLive={isLive}
      />
    </div>
  );
}

/**
 * OperationsTable Component
 * Renders operational telemetry table with automatic switching between higher-level units
 * and granular leaf Polling Units.
 */
export function OperationsTable({
  items,
  unitTitle = "States",
  unitType = "states",
  supervisorTitle = "State Supervisors",
  onSelectUnit,
}: {
  items: OperationsUnitItem[];
  unitTitle?: string;
  unitType?: string;
  supervisorTitle?: string;
  onSelectUnit?: (item: OperationsUnitItem) => void;
}) {
  const list = Array.isArray(items) ? items : [];
  const isPU = unitType === "polling_units" || unitTitle === "Polling Units";
  const isDrillAble = !isPU && !!onSelectUnit;

  return (
    <div className="w-full overflow-x-auto relative">
      {isPU ? (
        <PollingUnitOperationsTableHeader />
      ) : (
        <OperationsTableHeader
          unitTitle={unitTitle}
          supervisorTitle={supervisorTitle}
          isDrillAble={isDrillAble}
        />
      )}
      <div className="divide-y divide-neutral-100 dark:divide-neutral-800/60">
        {list.map((data, index) =>
          isPU ? (
            <PollingUnitOperationsTableTile
              key={`${data.name}-${data.id || index}`}
              data={data}
            />
          ) : (
            <OperationsTableTile
              key={`${data.name}-${data.id || index}`}
              data={data}
              onClick={isDrillAble ? () => onSelectUnit(data) : undefined}
            />
          ),
        )}
      </div>
    </div>
  );
}
