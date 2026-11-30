import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown } from "lucide-react";
import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectSenatorialDistrict } from "@repo/ui/components/selects/senatorial-district-select";
import { SelectFederalConstituency } from "@repo/ui/components/selects/federal-constituency-select";
import { SelectStateConstituency } from "@repo/ui/components/selects/state-constituency-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import {
  getFederalConstituencies,
  getSenatorialDistricts,
  getStateConstituencies,
  getStates,
} from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";
import { getElectionGroupElections } from "#/lib/server/election_groups";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useElection } from "#/hooks/useElection";

const PILL_TRIGGER_CLASS =
  "h-8.5 w-full min-w-35 max-w-48 truncate rounded-lg border-none bg-sidebar-softer text-c-90 text-xs font-normal pl-3 pr-8 shadow-none appearance-none outline-none cursor-pointer disabled:opacity-50";

const LABEL_CLASS =
  "text-[11px] ml-1.5 sm:text-xs font-semibold text-foreground/80 block";

export type FilterSelectOption = {
  value: string;
  label: string;
};

export type FilterSelectProps = {
  label: string;
  value: string;
  onValueChange: (val: string) => void;
  placeholder: string;
  options: FilterSelectOption[];
};

// Compact native <select> dropdown styled to match the packages/ui select triggers
export function FilterSelect({ label, value, onValueChange, placeholder, options }: FilterSelectProps) {
  return (
    <div className="space-y-1">
      <span className={LABEL_CLASS}>{label}</span>
      <div className="relative flex items-center">
        <select
          value={value}
          onChange={(e) => onValueChange(e.target.value)}
          className={PILL_TRIGGER_CLASS}
        >
          {placeholder && !value && (
            <option value="" disabled>
              {placeholder}
            </option>
          )}
          {options.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
        <ChevronDown className="pointer-events-none absolute right-3 size-3.5 text-c-80" />
      </div>
    </div>
  );
}

/**
 * Header operational filter bar for selecting the active election group,
 * election instance, and cascading geographic scope (State -> LGA -> Ward -> Polling Unit).
 */
export function OperationalFilterBar() {
  const { electionGroups, selectedGroup, setElectionGroup } = useElectionGroup();
  const { selectedElection, setElection } = useElection();
  const selectedGroupId = selectedGroup?.id
    ? String(selectedGroup.id)
    : electionGroups[0]?.id ? String(electionGroups[0].id) : "";

  // Fetch all elections belonging to the active election group (Redis-cached on backend)
  const { data: electionsData } = useQuery({
    queryKey: ["operational-filter-elections", selectedGroupId],
    queryFn: () => getElectionGroupElections({ data: selectedGroupId }),
    enabled: Boolean(selectedGroupId),
    staleTime: Infinity,
  });

  const elections: any[] = (electionsData as any)?.data?.elections || [];

  // Deduplicate distinct offices present in the active election group
  const offices = useMemo(() => {
    const map = new Map<string, { id: string; name: string }>();
    for (const e of elections) {
      if (e.office_id == null) continue;
      const key = String(e.office_id);
      if (!map.has(key)) {
        map.set(key, {
          id: key,
          name: e.office_name || e.title || e.name || `Office #${key}`,
        });
      }
    }
    return Array.from(map.values());
  }, [elections]);

  const selectedOfficeId =
    selectedElection?.office_id &&
      offices.some((o) => o.id === String(selectedElection.office_id))
      ? String(selectedElection.office_id)
      : offices[0]?.id ?? "";

  const [stateId, setStateId] = useState<number | undefined>();
  const [selectorType, setSelectorType] = useState<string | undefined>();
  const [senatorialDistrictId, setSenatorialDistrictId] = useState<number | undefined>();
  const [federalConstituencyId, setFederalConstituencyId] = useState<number | undefined>();
  const [stateConstituencyId, setStateConstituencyId] = useState<number | undefined>();
  const [lgaId, setLgaId] = useState<number | undefined>();
  const [wardId, setWardId] = useState<number | undefined>();
  const [pollingUnitId, setPollingUnitId] = useState<number | undefined>();

  return (
    <div className="flex flex-wrap items-end gap-3">
      {/* Election Group */}
      <FilterSelect
        label="Select election group"
        value={selectedGroupId}
        onValueChange={(val) => {
          const found = electionGroups.find((g) => String(g.id) === val) ?? null;
          setElectionGroup(found);
          setElection(null);
        }}
        placeholder="Select election group"
        options={electionGroups.map((g) => ({
          value: String(g.id),
          label: g.name,
        }))}
      />

      {/* Office */}
      <FilterSelect
        label="Select office"
        value={selectedOfficeId}
        onValueChange={(val) => {
          const found = elections.find((e) => String(e.office_id) === val) ?? null;
          setElection(found);
        }}
        placeholder="Select office"
        options={offices.map((o) => ({
          value: o.id,
          label: o.name,
        }))}
      />

      {/* State Filter (resets LGA, Ward, and Polling Unit) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>State:</span>
        <SelectState
          selectedId={stateId}
          countryOriginalId={161}
          fetchStates={getStates}
          showAll="All States"
          update={(state) => {
            setStateId(state?.id ? Number(state.id) : undefined);
            setSelectorType(undefined);
            setSenatorialDistrictId(undefined);
            setFederalConstituencyId(undefined);
            setStateConstituencyId(undefined);
            setLgaId(undefined);
            setWardId(undefined);
            setPollingUnitId(undefined);
          }}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

      {/* Geographic Selector Type */}
      <FilterSelect
        label="Selector type"
        value={selectorType ?? "all"}
        onValueChange={(val) => {
          setSelectorType(val === "all" ? undefined : val);
          setSenatorialDistrictId(undefined);
          setFederalConstituencyId(undefined);
          setStateConstituencyId(undefined);
        }}
        placeholder="Selector type"
        options={[
          { value: "all", label: "All geography" },
          { value: "senatorial", label: "Senatorial district" },
          { value: "federal", label: "Federal constituency" },
          { value: "state_constituency", label: "State constituency" },
        ]}
      />

      {/* Conditional Geography Filter based on Selector Type */}
      {selectorType === "senatorial" && (
        <div className="space-y-1">
          <span className={LABEL_CLASS}>Senatorial district:</span>
          <SelectSenatorialDistrict
            selectedId={senatorialDistrictId}
            stateId={stateId}
            disabled={!stateId}
            fetchSenatorialDistricts={getSenatorialDistricts}
            showAll="All Districts"
            update={(district) => {
              setSenatorialDistrictId(district?.id ? Number(district.id) : undefined);
            }}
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
            disabled={!stateId}
            fetchFederalConstituencies={getFederalConstituencies}
            showAll="All Constituencies"
            update={(constituency) => {
              setFederalConstituencyId(constituency?.id ? Number(constituency.id) : undefined);
            }}
            size="sm"
            className="h-8.5 text-xs rounded-lg w-40 border-none"
          />
        </div>
      )}

      {selectorType === "state_constituency" && (
        <div className="space-y-1">
          <span className={LABEL_CLASS}>State constituency:</span>
          <SelectStateConstituency
            selectedId={stateConstituencyId}
            stateId={stateId}
            disabled={!stateId}
            fetchStateConstituencies={getStateConstituencies}
            showAll="All Constituencies"
            update={(constituency) => {
              setStateConstituencyId(constituency?.id ? Number(constituency.id) : undefined);
            }}
            size="sm"
            className="h-8.5 text-xs rounded-lg w-40 border-none"
          />
        </div>
      )}

      {/* LGA Filter (scoped by State; resets Ward and Polling Unit) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>Lga:</span>
        <SelectLga
          selectedId={lgaId}
          stateId={stateId}
          disabled={!stateId}
          fetchLGAs={getLGAs}
          showAll="All LGAs"
          update={(lga) => {
            setLgaId(lga?.id ? Number(lga.id) : undefined);
            setWardId(undefined);
            setPollingUnitId(undefined);
          }}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

      {/* Ward Filter (scoped by LGA; resets Polling Unit) */}
      <div className="space-y-1">
        <span className={LABEL_CLASS}>Ward:</span>
        <SelectWard
          selectedId={wardId}
          lgaId={lgaId}
          stateId={stateId}
          disabled={!lgaId}
          fetchWards={getWards}
          showAll="All Wards"
          update={(ward) => {
            setWardId(ward?.id ? Number(ward.id) : undefined);
            setPollingUnitId(undefined);
          }}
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
          update={(pu) => {
            setPollingUnitId(pu?.id ? Number(pu.id) : undefined);
          }}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>
    </div>
  );
}
