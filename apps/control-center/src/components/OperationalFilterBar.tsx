import { useState } from "react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@repo/ui/components/select";
import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getStates } from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";

const PILL_TRIGGER_CLASS =
  "h-8 w-auto min-w-30 rounded-xl bg-sidebar-softer border-none shadow-none px-3 text-xs font-semibold text-foreground hover:bg-muted/80 focus:ring-1 focus:ring-primary/30 cursor-pointer disabled:opacity-50";

function FilterSelect({
  label,
  value,
  onValueChange,
  placeholder,
  options,
}: {
  label: string;
  value: string;
  onValueChange: (val: string) => void;
  placeholder: string;
  options: { value: string; label: string }[];
}) {
  return (
    <div className="flex flex-col gap-1 min-w-30">
      <span className="text-[11px] font-medium text-muted-foreground leading-none">
        {label}
      </span>
      <Select value={value} onValueChange={onValueChange}>
        <SelectTrigger className={`${PILL_TRIGGER_CLASS} [&>svg]:hidden`}>
          <SelectValue placeholder={placeholder} />
        </SelectTrigger>
        <SelectContent className="bg-popover border-border text-popover-foreground rounded-xl">
          {options.map((opt) => (
            <SelectItem key={opt.value} value={opt.value} className="text-xs font-medium">
              {opt.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}

export function OperationalFilterBar() {
  const [electionGroup, setElectionGroup] = useState("2027-presidential");
  const [electionType, setElectionType] = useState("presidential");
  const [stateId, setStateId] = useState<number | undefined>();
  const [selectorType, setSelectorType] = useState("state");
  const [lgaId, setLgaId] = useState<number | undefined>();
  const [wardId, setWardId] = useState<number | undefined>();
  const [pollingUnitId, setPollingUnitId] = useState<number | undefined>();

  return (
    <div className="hidden lg:flex flex-wrap items-end gap-3">
      <FilterSelect
        label="Select election group"
        value={electionGroup}
        onValueChange={setElectionGroup}
        placeholder="Select election group"
        options={[
          { value: "2027-presidential", label: "2027 presidential election" },
        ]}
      />

      <FilterSelect
        label="Select election type"
        value={electionType}
        onValueChange={setElectionType}
        placeholder="Select election type"
        options={[
          { value: "presidential", label: "Presidential election" },
        ]}
      />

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

      <div className="flex flex-col gap-1 min-w-30">
        <span className="text-[11px] font-medium text-muted-foreground leading-none">
          State:
        </span>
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
          className={PILL_TRIGGER_CLASS}
        />
      </div>



      <div className="flex flex-col gap-1 min-w-30">
        <span className="text-[11px] font-medium text-muted-foreground leading-none">
          Lga:
        </span>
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
          className={PILL_TRIGGER_CLASS}
        />
      </div>

      <div className="flex flex-col gap-1 min-w-30">
        <span className="text-[11px] font-medium text-muted-foreground leading-none">
          Ward:
        </span>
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
          className={PILL_TRIGGER_CLASS}
        />
      </div>

      <div className="flex flex-col gap-1 min-w-30">
        <span className="text-[11px] font-medium text-muted-foreground leading-none">
          Polling unit:
        </span>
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
          className={PILL_TRIGGER_CLASS}
        />
      </div>
    </div>
  );
}
