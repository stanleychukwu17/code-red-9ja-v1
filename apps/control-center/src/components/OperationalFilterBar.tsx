import { useEffect } from "react";
import { SelectState } from "@repo/ui/components/selects/state-select";
import {
  FilterSelect,
  FILTER_LABEL_CLASS,
  FILTER_TRIGGER_CLASS,
  type FilterSelectOption,
  type FilterSelectProps,
} from "@repo/ui/components/selects/filter-select";
import { SelectSenatorialDistrict } from "@repo/ui/components/selects/senatorial-district-select";
import { SelectFederalConstituency } from "@repo/ui/components/selects/federal-constituency-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getFederalConstituencies, getSenatorialDistricts, getStates } from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";

// Re-export shared FilterSelect symbols for existing control-center callers
export { FilterSelect, FILTER_LABEL_CLASS, FILTER_TRIGGER_CLASS, type FilterSelectOption, type FilterSelectProps };

const LABEL_CLASS = FILTER_LABEL_CLASS;

/**
 * Header operational filter bar for selecting the active election group
 * and cascading geographic scope (State -> Selector type -> LGA -> Ward -> Polling Unit).
 */
export function OperationalFilterBar() {
  const { electionGroups, selectedGroup, setElectionGroup } = useElectionGroup();
  const { selectedElection, selectedStateId, selectedDistrictId, selectedFederalConstituencyId, selectedStateConstituencyId, selectedLGAId, selectedWardId } = useElection();

  const {
    stateId,
    selectorType,
    senatorialDistrictId,
    federalConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
    setStateId,
    setSelectorType,
    setSenatorialDistrictId,
    setFederalConstituencyId,
    setLgaId,
    setWardId,
    setPollingUnitId,
    setLocationName,
    syncWithElectionScope,
  } = useOperationalFilters();

  // Use the picked election group ID, or the first one in the list if none is picked yet
  const selectedGroupId = selectedGroup?.id
    ? String(selectedGroup.id)
    : electionGroups[0]?.id ? String(electionGroups[0].id) : "";

  // Auto-select the first election group in Redux when none is selected yet.
  useEffect(() => {
    if (!selectedGroup?.id && electionGroups.length > 0) {
      setElectionGroup(electionGroups[0]);
    }
  }, [selectedGroup?.id, electionGroups, setElectionGroup]);

  // Auto-pick the state, LGA, or ward that belongs to the chosen election
  useEffect(() => {
    if (!selectedElection?.id) return;
    syncWithElectionScope({
      stateId: selectedStateId,
      stateName: selectedElection?.state_name,
      senatorialDistrictId: selectedDistrictId,
      senatorialDistrictName: selectedElection?.senatorial_district_name,
      federalConstituencyId: selectedFederalConstituencyId,
      federalConstituencyName: selectedElection?.federal_constituency_name,
      stateConstituencyId: selectedStateConstituencyId,
      lgaId: selectedLGAId,
      lgaName: selectedElection?.lga_name,
      wardId: selectedWardId,
      wardName: selectedElection?.ward_name,
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedElection?.id, selectedStateId, selectedDistrictId, selectedFederalConstituencyId, selectedStateConstituencyId, selectedLGAId, selectedWardId]);

  return (
    <div className="flex flex-wrap items-end gap-3">
      {/* Election Group */}
      <FilterSelect
        label="Select election group"
        value={selectedGroupId}
        onValueChange={(val) => {
          const found = electionGroups.find((g) => String(g.id) === val) ?? null;
          setElectionGroup(found);
          setStateId(undefined);
        }}
        placeholder="Select election group"
        options={electionGroups.map((g) => ({
          value: String(g.id),
          label: g.name,
        }))}
      />

      {/* State Filter (cascading reset handled in operationalFilterSlice) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>State:</span>
        <SelectState
          selectedId={stateId}
          countryOriginalId={161}
          disabled={Boolean(selectedStateId)}
          fetchStates={getStates}
          showAll="All States"
          update={(state) => setStateId(state?.id ? Number(state.id) : undefined, state?.name)}
          onResolved={(state) => setLocationName("stateName", state.name)}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

      {/* Geographic Selector Type */}
      <FilterSelect
        label="Selector type"
        value={selectorType ?? "all"}
        onValueChange={(val) => setSelectorType(val === "all" ? undefined : val)}
        disabled={Boolean(selectedDistrictId || selectedFederalConstituencyId)}
        placeholder="Selector type"
        options={[
          { value: "all", label: "All geography" },
          { value: "senatorial", label: "Senatorial district" },
          { value: "federal", label: "Federal constituency" },
        ]}
      />

      {/* Conditional Geography Filter based on Selector Type */}
      {selectorType === "senatorial" && (
        <div className="space-y-1">
          <span className={LABEL_CLASS}>Senatorial district:</span>
          <SelectSenatorialDistrict
            selectedId={senatorialDistrictId}
            stateId={stateId}
            disabled={!stateId || Boolean(selectedDistrictId)}
            fetchSenatorialDistricts={getSenatorialDistricts}
            showAll="All Districts"
            update={(district) => setSenatorialDistrictId(district?.id ? Number(district.id) : undefined, district?.name)}
            onResolved={(district) => setLocationName("senatorialDistrictName", district.name)}
            size="sm"
            className="h-8.5 text-xs rounded-lg w-40 border-none"
          />
        </div>
      )}

      {selectorType === "federal" && (
        <div className="space-y-1">
          <span className={LABEL_CLASS}>Federal constituency:</span>
          <SelectFederalConstituency
            selectedId={federalConstituencyId}
            stateId={stateId}
            disabled={!stateId || Boolean(selectedFederalConstituencyId)}
            fetchFederalConstituencies={getFederalConstituencies}
            showAll="All Constituencies"
            update={(constituency) => setFederalConstituencyId(constituency?.id ? Number(constituency.id) : undefined, constituency?.name)}
            onResolved={(constituency) => setLocationName("federalConstituencyName", constituency.name)}
            size="sm"
            className="h-8.5 text-xs rounded-lg w-40 border-none"
          />
        </div>
      )}

      {/* LGA Filter (scoped by State + optional district/constituency) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>Lga:</span>
        <SelectLga
          selectedId={lgaId}
          stateId={stateId}
          senatorialDistrictId={senatorialDistrictId}
          federalConstituencyId={federalConstituencyId}
          disabled={!stateId || Boolean(selectedLGAId)}
          fetchLGAs={getLGAs}
          showAll="All LGAs"
          update={(lga) => setLgaId(lga?.id ? Number(lga.id) : undefined, lga?.name)}
          onResolved={(lga) => setLocationName("lgaName", lga.name)}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

      {/* Ward Filter (scoped by LGA) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>Ward:</span>
        <SelectWard
          selectedId={wardId}
          lgaId={lgaId}
          stateId={stateId}
          disabled={!lgaId || Boolean(selectedWardId)}
          fetchWards={getWards}
          showAll="All Wards"
          update={(ward) => setWardId(ward?.id ? Number(ward.id) : undefined, ward?.name)}
          onResolved={(ward) => setLocationName("wardName", ward.name)}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

      {/* Polling Unit Filter (scoped by Ward) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>Polling unit:</span>
        <SelectPollingUnit
          selectedId={pollingUnitId}
          ward_id={wardId}
          disabled={!wardId}
          fetchPollingUnits={({ data }) =>
            getPollingUnits({ data: { wardID: data.ward_id, lgaID: data.lga_id } })
          }
          showAll="All Polling Units"
          update={(pu) => setPollingUnitId(pu?.id ? Number(pu.id) : undefined, pu?.name)}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>
    </div>
  );
}
