import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Check, ChevronDown, Search } from "lucide-react";
import { SelectState } from "@repo/ui/components/selects/state-select";
import { SelectLga } from "@repo/ui/components/selects/lga-select";
import { SelectWard } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getStates } from "#/lib/server/countries";
import { getLGAs, getPollingUnits, getWards } from "#/lib/server/applications";
import { getElectionGroupElections } from "#/lib/server/election_groups";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useElection } from "#/hooks/useElection";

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

// Compact native <select> dropdown styled to match the packages/ui select triggers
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

// Searchable popover dropdown styled to match the compact packages/ui select triggers
function SearchableFilterSelect({ label, value, onValueChange, placeholder, options }: FilterSelectProps) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const handleClickOutside = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, [open]);

  const selectedLabel = options.find((opt) => opt.value === value)?.label || placeholder;
  const filteredOptions = search.trim()
    ? options.filter((opt) => opt.label.toLowerCase().includes(search.toLowerCase()))
    : options;

  return (
    <div ref={containerRef} className="relative space-y-1">
      <span className={LABEL_CLASS}>{label}</span>
      <button
        type="button"
        onClick={() => setOpen((prev) => !prev)}
        className="h-8.5 w-full min-w-35 max-w-52 rounded-lg border-none bg-sidebar-softer text-c-90 text-xs font-normal px-3 shadow-none flex items-center justify-between gap-2 cursor-pointer"
      >
        <span className="truncate text-left">{selectedLabel}</span>
        <ChevronDown className="size-3.5 text-c-80 shrink-0" />
      </button>

      {open && (
        <div className="absolute left-0 top-full mt-1.5 w-64 rounded-xl bg-popover border border-border shadow-lg p-1.5 z-50">
          <div className="flex items-center gap-2 px-2.5 py-1.5 border-b border-border/60 mb-1">
            <Search className="size-3.5 text-muted-foreground shrink-0" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Search elections..."
              autoFocus
              className="w-full bg-transparent text-xs text-foreground placeholder:text-muted-foreground outline-none"
            />
          </div>

          <div className="max-h-60 overflow-y-auto space-y-0.5">
            {filteredOptions.length === 0 ? (
              <p className="px-2.5 py-3 text-center text-xs text-muted-foreground">
                No elections found
              </p>
            ) : (
              filteredOptions.map((opt) => {
                const isSelected = opt.value === value;
                return (
                  <button
                    key={opt.value}
                    type="button"
                    onClick={() => {
                      onValueChange(opt.value);
                      setOpen(false);
                      setSearch("");
                    }}
                    className={`w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-left cursor-pointer transition-colors ${
                      isSelected
                        ? "bg-primary/10 text-primary font-semibold"
                        : "text-popover-foreground hover:bg-muted/70"
                    }`}
                  >
                    <span className="truncate">{opt.label}</span>
                    {isSelected && <Check className="size-3.5 shrink-0" />}
                  </button>
                );
              })
            )}
          </div>
        </div>
      )}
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
    : electionGroups[0]?.id
      ? String(electionGroups[0].id)
      : "";

  // Fetch all elections belonging to the active election group (Redis-cached on backend)
  const { data: electionsData } = useQuery({
    queryKey: ["operational-filter-elections", selectedGroupId],
    queryFn: () => getElectionGroupElections({ data: selectedGroupId }),
    enabled: Boolean(selectedGroupId),
    staleTime: Infinity,
  });

  const elections: any[] = (electionsData as any)?.data?.elections || [];
  const selectedElectionId =
    selectedElection?.id && elections.some((e) => e.id === selectedElection.id)
      ? String(selectedElection.id)
      : elections[0]?.id
        ? String(elections[0].id)
        : "";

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
          setElection(null);
        }}
        placeholder="Select election group"
        options={electionGroups.map((g) => ({
          value: String(g.id),
          label: g.name,
        }))}
      />

      {/* Election Type */}
      <SearchableFilterSelect
        label="Select election type"
        value={selectedElectionId}
        onValueChange={(val) => {
          const found = elections.find((e) => String(e.id) === val) ?? null;
          setElection(found);
        }}
        placeholder="Select election type"
        options={elections.map((e) => ({
          value: String(e.id),
          label: e.title || e.name || e.office_name || `Election #${e.id}`,
        }))}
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
