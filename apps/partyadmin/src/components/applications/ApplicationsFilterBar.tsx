/**
 * @file Applications Filter Bar Component
 * @description Provides cascaded geographic filtering (State -> LGA -> Ward),
 * election group selection, and quick actions for agent applications.
 */

import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getStates } from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { Loader2, X } from "lucide-react";

export type ApplicationsFilterValues = {
  electionGroupId?: number;
  stateId?: number;
  lgaId?: number;
  wardId?: number;
  pollingUnitId?: number;
  role?: string;
};

const ROLE_FILTER_OPTIONS = [
  { label: "All Roles", value: undefined },
  { label: "Polling Agent", value: "polling_agent" },
  { label: "Ward Supervisor", value: "ward_election_supervisor" },
  { label: "LGA Supervisor", value: "lga_election_supervisor" },
  { label: "State Supervisor", value: "state_election_supervisor" },
] as const;

export type ApplicationsFilterBarProps = {
  electionGroupId?: number;
  onElectionGroupChange?: (id?: number) => void;
  stateId?: number;
  onStateChange?: (id?: number) => void;
  lgaId?: number;
  onLgaChange?: (id?: number) => void;
  wardId?: number;
  onWardChange?: (id?: number) => void;
  pollingUnitId?: number;
  onPollingUnitChange?: (id?: number) => void;
  role?: string;
  onRoleChange?: (role?: string) => void;
  showRoleFilter?: boolean;
  onFiltersChange?: (filters: ApplicationsFilterValues) => void;
  onAcceptAll?: () => void;
  showAcceptAll?: boolean;
  isAcceptingAll?: boolean;
};

export function ApplicationsFilterBar({
  electionGroupId,
  onElectionGroupChange,
  stateId,
  onStateChange,
  lgaId,
  onLgaChange,
  wardId,
  onWardChange,
  pollingUnitId,
  onPollingUnitChange,
  role,
  onRoleChange,
  showRoleFilter = false,
  onFiltersChange,
  onAcceptAll,
  showAcceptAll = true,
  isAcceptingAll = false,
}: ApplicationsFilterBarProps) {
  // Load available election groups
  const { electionGroups, isLoading: isGroupsLoading } = useElectionGroup();

  // Check if any filter is currently active
  const hasActiveFilters = Boolean(electionGroupId || stateId || lgaId || wardId || pollingUnitId || role);

  const isLgaSelected = Boolean(lgaId);
  const isSupervisorRoleSelected = Boolean(role && role !== "polling_agent");
  const canAcceptAll = isLgaSelected && !isSupervisorRoleSelected;
  const acceptAllLabel = wardId
    ? "Accept polling agents in Ward"
    : lgaId
      ? "Accept polling agents in LGA"
      : "Accept polling agents";

  // Clear all cascaded and election group filters
  const handleClearFilters = () => {
    if (onFiltersChange) {
      onFiltersChange({
        electionGroupId: undefined,
        stateId: undefined,
        lgaId: undefined,
        wardId: undefined,
        pollingUnitId: undefined,
        role: undefined,
      });
    }
    onElectionGroupChange?.(undefined);
    onStateChange?.(undefined);
    onLgaChange?.(undefined);
    onWardChange?.(undefined);
    onPollingUnitChange?.(undefined);
    onRoleChange?.(undefined);
  };

  return (
    <div className="flex flex-col gap-2.5 py-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        {/* Left side: Cascaded Filter Dropdowns */}
        <div className="flex flex-wrap items-center gap-2.5">
          {/* Election Group Selector (Native HTML Select) */}
          <select
            value={electionGroupId ? String(electionGroupId) : ""}
            onChange={(e) => {
              const val = e.target.value ? Number(e.target.value) : undefined;
              if (onFiltersChange) {
                onFiltersChange({
                  electionGroupId: val,
                  stateId,
                  lgaId,
                  wardId,
                  pollingUnitId,
                  role,
                });
              }
              onElectionGroupChange?.(val);
            }}
            className="h-11 px-3.5 rounded-12 border border-[#dddddd] bg-white text-[14px] text-[#404040] min-w-44 max-w-48 sm:max-w-56 truncate outline-none cursor-pointer"
          >
            <option value="">
              {isGroupsLoading ? "Loading..." : "Select Election Group *"}
            </option>
            {electionGroups.map((g) => (
              <option key={g.id} value={String(g.id)}>
                {g.name}
              </option>
            ))}
          </select>

          {/* State Selector */}
          <div className="w-28 sm:w-32">
            <SelectState
              selectedId={stateId}
              countryOriginalId={161}
              fetchStates={getStates}
              showAll="All States"
              update={(state) => {
                const val = state?.id ? Number(state.id) : undefined;
                if (onFiltersChange) {
                  onFiltersChange({
                    electionGroupId,
                    stateId: val,
                    lgaId: undefined,
                    wardId: undefined,
                    pollingUnitId: undefined,
                    role,
                  });
                }
                onStateChange?.(val);
                onLgaChange?.(undefined);
                onWardChange?.(undefined);
                onPollingUnitChange?.(undefined);
              }}
              className="h-11 px-3.5 rounded-12 border border-[#dddddd] bg-white text-[14px] text-[#404040]"
            />
          </div>

          {/* LGA Selector */}
          <div className="w-28 sm:w-32">
            <SelectLga
              selectedId={lgaId}
              stateId={stateId}
              disabled={!stateId}
              fetchLGAs={getLGAs}
              showAll="All LGAs"
              update={(lga) => {
                const val = lga?.id ? Number(lga.id) : undefined;
                if (onFiltersChange) {
                  onFiltersChange({
                    electionGroupId,
                    stateId,
                    lgaId: val,
                    wardId: undefined,
                    pollingUnitId: undefined,
                    role,
                  });
                }
                onLgaChange?.(val);
                onWardChange?.(undefined);
                onPollingUnitChange?.(undefined);
              }}
              className="h-11 px-3.5 rounded-12 border border-[#dddddd] bg-white text-[14px] text-[#404040] disabled:opacity-50"
            />
          </div>

          {/* Ward Selector */}
          <div className="w-28 sm:w-32">
            <SelectWard
              selectedId={wardId}
              lgaId={lgaId}
              stateId={stateId}
              disabled={!lgaId}
              fetchWards={getWards}
              showAll="All Wards"
              update={(ward) => {
                const val = ward?.id ? Number(ward.id) : undefined;
                if (onFiltersChange) {
                  onFiltersChange({
                    electionGroupId,
                    stateId,
                    lgaId,
                    wardId: val,
                    pollingUnitId: undefined,
                    role,
                  });
                }
                onWardChange?.(val);
                onPollingUnitChange?.(undefined);
              }}
              className="h-11 px-3.5 rounded-12 border border-[#dddddd] bg-white text-[14px] text-[#404040] disabled:opacity-50"
            />
          </div>

          {/* Polling Unit Selector */}
          <div className="w-28 sm:w-32">
            <SelectPollingUnit
              selectedId={pollingUnitId}
              ward_id={wardId}
              disabled={!wardId}
              fetchPollingUnits={({ data }) =>
                getPollingUnits({ data: { wardID: data.ward_id, lgaID: data.lga_id } })
              }
              showAll="All Units"
              update={(pu) => {
                const val = pu?.id ? Number(pu.id) : undefined;
                if (onFiltersChange) {
                  onFiltersChange({
                    electionGroupId,
                    stateId,
                    lgaId,
                    wardId,
                    pollingUnitId: val,
                    role,
                  });
                }
                onPollingUnitChange?.(val);
              }}
              className="h-11 px-3.5 rounded-12 border border-[#dddddd] bg-white text-[14px] text-[#404040] disabled:opacity-50"
            />
          </div>

          {/* Clear Filters button */}
          {hasActiveFilters && (
            <button
              type="button"
              onClick={handleClearFilters}
              className="flex items-center gap-1.5 h-11 px-3 rounded-12 text-[14px] text-red-600 hover:bg-red-50 transition"
            >
              <X className="size-4" />
              Clear
            </button>
          )}
        </div>

        {/* Right side: Action buttons */}
        <div className="flex items-center gap-3">
          {showAcceptAll && onAcceptAll && (
            <button
              type="button"
              onClick={onAcceptAll}
              disabled={!canAcceptAll || isAcceptingAll}
              title={
                !isLgaSelected ? "Select an LGA to accept polling agents"
                  : isSupervisorRoleSelected ? "Bulk accept only applies to polling agents" : undefined
              }
              className={`flex h-11 items-center gap-2 rounded-12 px-5 text-[15px] font-medium transition ${!canAcceptAll || isAcceptingAll
                ? "bg-[#262626]/50 text-white/50 cursor-not-allowed"
                : "bg-[#262626] text-white hover:bg-[#111]"
                }`}
            >
              {isAcceptingAll ? (
                <>
                  <Loader2 className="size-4 animate-spin" />
                  <span>Approving...</span>
                </>
              ) : (
                acceptAllLabel
              )}
            </button>
          )}
        </div>
      </div>

      {/* Role Filter Pill Tabs */}
      {showRoleFilter && (
        <div className="flex flex-wrap items-center gap-2">
          {ROLE_FILTER_OPTIONS.map((opt) => {
            const isActive = (role || undefined) === opt.value;
            return (
              <button
                key={opt.label}
                type="button"
                onClick={() => {
                  if (onFiltersChange) {
                    onFiltersChange({
                      electionGroupId,
                      stateId,
                      lgaId,
                      wardId,
                      pollingUnitId,
                      role: opt.value,
                    });
                  }
                  onRoleChange?.(opt.value);
                }}
                className={`h-8 rounded-full px-3.5 text-xs font-medium transition cursor-pointer ${isActive
                    ? "bg-[#262626] text-white"
                    : "border border-[#dddddd] bg-white text-[#404040] hover:bg-neutral-50"
                  }`}
              >
                {opt.label}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}

