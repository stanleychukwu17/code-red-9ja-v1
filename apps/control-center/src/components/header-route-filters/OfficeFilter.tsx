import { useEffect, useState } from "react";
import { SelectElection } from "@repo/ui/components/selects/election-select";
import { cn } from "@repo/ui/lib/utils";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getElections } from "#/lib/server/elections";
import { FILTER_LABEL_CLASS, FILTER_TRIGGER_CLASS, FilterSelect } from "../OperationalFilterBar";

// Hardcoded contested elective office IDs matching 20260607100700_offices.sql
const CONTESTED_OFFICE_OPTIONS = [
  { value: "all", label: "All Offices" },
  { value: "1", label: "Presidential" },
  { value: "13", label: "Governorship" },
  { value: "21", label: "Senatorial" },
  { value: "22", label: "House of Representatives" },
  { value: "23", label: "House of Assembly" },
  { value: "24", label: "Chairmanship" },
  { value: "28", label: "Councillorship" },
];

/**
 * Election selector scoped to the active election group's contested elections,
 * with a hardcoded office pre-filter to narrow down large election groups.
 * Used on results-related routes in the header.
 */
export function OfficeFilter() {
  const { party } = useUserParty();
  const { electionGroups, selectedGroup } = useElectionGroup();
  const { selectedElection, setElection } = useElection();
  const { stateId } = useOperationalFilters();
  const [officeId, setOfficeId] = useState<string>("all");

  const selectedGroupId = selectedGroup?.id ?? electionGroups[0]?.id;
  const parsedOfficeId = officeId !== "all" ? Number(officeId) : undefined;

  useEffect(() => {
    setOfficeId("all");
  }, [selectedGroupId]);

  return (
    <div className="flex flex-wrap items-end gap-3">
        <FilterSelect
          label="Office"
          value={officeId}
          onValueChange={(val) => {
            setOfficeId(val);
            setElection(null);
          }}
          placeholder="All Offices"
          options={CONTESTED_OFFICE_OPTIONS}
        />

        <div className="space-y-1">
          <span className={FILTER_LABEL_CLASS}>
            Select election:
          </span>
          <SelectElection
            selectedId={selectedElection?.id}
            partyId={party?.id}
            electionGroupId={selectedGroupId}
            stateId={stateId}
            officeId={parsedOfficeId}
            fetchElection={({ data }) => getElections({
              data: {
                partyId: data.partyId,
                election_group_id: data.electionGroupId ? Number(data.electionGroupId) : undefined,
                state_ids: data.stateId ? [data.stateId] : undefined,
                office_ids: data.officeId ? [data.officeId] : undefined,
                limit: data.limit,
                cursor: data.cursor,
              },
            })
            }
            update={(election) => setElection(election ?? null)}
            size="sm"
            showDate={false}
            className={cn(FILTER_TRIGGER_CLASS, "border-0 ring-0 md:ring-0")}
          />
        </div>
      </div>
      );
}
