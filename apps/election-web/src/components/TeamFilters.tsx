import { SelectState, type State } from "@repo/ui/components/selects/state-select";
import { SelectLga, type Lga } from "@repo/ui/components/selects/lga-select";
import { SelectWard, type Ward } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit, type PollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getStates } from "#/lib/server/states";
import { getLGAs } from "#/lib/server/countries";
import { getWards } from "#/lib/server/wards";
import { getPollingUnits } from "#/lib/server/polling_units";

export type TeamFilterValues = {
  state: string;
  stateId?: number | string | null;
  lga: string;
  lgaId?: number | string | null;
  ward: string;
  wardId?: number | string | null;
  pollingUnit: string;
  pollingUnitId?: number | string | null;
};

export type TeamFiltersProps = {
  filters: TeamFilterValues;
  roleType?: string | null;
  onStateChange?: (state: State | null) => void;
  onLgaChange?: (lga: Lga | null) => void;
  onWardChange?: (ward: Ward | null) => void;
  onPollingUnitChange?: (pu: PollingUnit | null) => void;
  showAllLgas?: boolean;
  showAllWards?: boolean;
  showAllPollingUnits?: boolean;
  /** Controls which territory dropdowns are visible (defaults to "pu" = all 4). */
  level?: "pu" | "ward" | "lga" | "state";
};

// 2x2 geographic territory filters
export function TeamFilters({ filters, roleType, onStateChange, onLgaChange, onWardChange, onPollingUnitChange, showAllLgas, showAllWards, showAllPollingUnits, level = "pu" }: TeamFiltersProps) {
  // Show only the dropdowns relevant to the active tier (State is always shown)
  const showLga = level === "pu" || level === "ward" || level === "lga";
  const showWard = level === "pu" || level === "ward";
  const showPu = level === "pu";

  // Shared button style for all territory dropdown triggers
  const triggerClass =
    "w-full h-10 px-4 rounded-lg bg-sidebar-softer text-sm font-semibold text-foreground border-0 ring-0 shadow-none hover:bg-hover-10 justify-between";

  const isWardSupervisor = roleType === "ward_election_supervisor";
  const isLgaSupervisor = roleType === "lga_election_supervisor";
  const isStateSupervisor = roleType === "state_election_supervisor";

  // Strict allow-list: only supervisors can change tiers below their assignment; polling agents and unassigned users are fully locked
  const isStateDisabled = true;
  const isLgaDisabled = !isStateSupervisor || !filters.stateId;
  const isWardDisabled = !(isStateSupervisor || isLgaSupervisor) || !filters.lgaId;
  const isPuDisabled = !(isStateSupervisor || isLgaSupervisor || isWardSupervisor) || !filters.wardId;

  return (
    <div className="grid grid-cols-2 gap-3 mt-4">
      <div className="flex flex-col gap-1.5">
        <label className="text-sm font-semibold text-foreground">State</label>
        <SelectState
          selectedId={filters.stateId ?? undefined}
          disabled={isStateDisabled}
          update={(stateObj) => onStateChange?.(stateObj)}
          fetchStates={getStates}
          size="sm"
          className={triggerClass}
        />
      </div>

      {showLga && (
        <div className="flex flex-col gap-1.5">
          <label className="text-sm font-semibold text-foreground">LGA</label>
          <SelectLga
            selectedId={filters.lgaId ?? undefined}
            stateId={filters.stateId ? Number(filters.stateId) : undefined}
            disabled={isLgaDisabled}
            showAll={showAllLgas && isStateSupervisor}
            update={(lgaObj) => onLgaChange?.(lgaObj)}
            fetchLGAs={getLGAs}
            size="sm"
            className={triggerClass}
          />
        </div>
      )}

      {showWard && (
        <div className="flex flex-col gap-1.5">
          <label className="text-sm font-semibold text-foreground">Ward</label>
          <SelectWard
            selectedId={filters.wardId ?? undefined}
            stateId={filters.stateId ? Number(filters.stateId) : undefined}
            lgaId={filters.lgaId ? Number(filters.lgaId) : undefined}
            disabled={isWardDisabled}
            showAll={showAllWards && (isStateSupervisor || isLgaSupervisor)}
            update={(wardObj) => onWardChange?.(wardObj)}
            fetchWards={getWards}
            size="sm"
            className={triggerClass}
          />
        </div>
      )}

      {showPu && (
        <div className="flex flex-col gap-1.5">
          <label className="text-sm font-semibold text-foreground">Polling unit</label>
          <SelectPollingUnit
            selectedId={filters.pollingUnitId ?? undefined}
            ward_id={filters.wardId ? Number(filters.wardId) : undefined}
            disabled={isPuDisabled}
            showAll={showAllPollingUnits}
            update={(puObj) => onPollingUnitChange?.(puObj)}
            fetchPollingUnits={getPollingUnits}
            size="sm"
            className={triggerClass}
          />
        </div>
      )}
    </div>
  );
}
