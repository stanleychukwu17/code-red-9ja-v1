import { useState } from "react";
import { ChevronDown } from "lucide-react";
import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getStates } from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";
import { useElectionGroup } from "#/hooks/useElectionGroup";

const PILL_TRIGGER_CLASS =
  "h-8.5 w-full min-w-35 rounded-lg border-none bg-sidebar-softer text-c-90 text-xs font-normal pl-3 pr-8 shadow-none appearance-none outline-none cursor-pointer disabled:opacity-50";

const LABEL_CLASS = "text-[11px] ml-1.5 sm:text-xs font-semibold text-foreground/80 block";

type FilterSelectOption = {
  value: string;
  label: string;
};

type FilterSelectProps = {
  label: string;
  value: string;
  onValueChange: (val: string) => void;
  placeholder: string;
  options: FilterSelectOption[];
};

function FilterSelect({ label, value, onValueChange, placeholder, options }: FilterSelectProps) {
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

export function OperationalFilterBar() {
  const { electionGroups, selectedGroup, setElectionGroup } = useElectionGroup();
  const selectedGroupId = selectedGroup?.id
    ? String(selectedGroup.id)
    : electionGroups[0]?.id
      ? String(electionGroups[0].id)
      : "";

  const [electionType, setElectionType] = useState("presidential");
  const [stateId, setStateId] = useState<number | undefined>();
  const [selectorType, setSelectorType] = useState("state");
  const [lgaId, setLgaId] = useState<number | undefined>();
  const [wardId, setWardId] = useState<number | undefined>();
  const [pollingUnitId, setPollingUnitId] = useState<number | undefined>();

  return (
    <div className="flex flex-wrap items-end gap-4">
      {/* Election Group */}
      <FilterSelect
        label="Select election group"
        value={selectedGroupId}
        onValueChange={(val) => {
          const found = electionGroups.find((g) => String(g.id) === val) ?? null;
          setElectionGroup(found);
        }}
        placeholder="Select election group"
        options={electionGroups.map((g) => ({
          value: String(g.id),
          label: g.name,
        }))}
      />

      {/* Election Type */}
      <FilterSelect
        label="Select election type"
        value={electionType}
        onValueChange={setElectionType}
        placeholder="Select election type"
        options={[
          { value: "presidential", label: "Presidential election" },
        ]}
      />

      {/* Geographic Selector Type */}
      <FilterSelect
        label="Selector type"
        value={selectorType}
        onValueChange={setSelectorType}
        placeholder="Selector type"
        options={[
          { value: "state", label: "State selector" },
          { value: "senatorial", label: "Senatorial district" },
          { value: "federal", label: "Federal constituency" },
        ]}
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
            setLgaId(undefined);
            setWardId(undefined);
            setPollingUnitId(undefined);
          }}
          size="sm"
          className="h-8.5 text-xs rounded-lg min-w-35 border-none"
        />
      </div>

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
