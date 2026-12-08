import { SelectElection } from "@repo/ui/components/selects/election-select";
import { cn } from "@repo/ui/lib/utils";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { getElections } from "#/lib/server/elections";
import { FILTER_LABEL_CLASS, FILTER_TRIGGER_CLASS } from "../OperationalFilterBar";

/**
 * Election selector scoped to the active election group's contested elections.
 * Used on results-related routes in the header.
 */
export function OfficeFilter() {
  const { party } = useUserParty();
  const { electionGroups, selectedGroup } = useElectionGroup();
  const { selectedElection, setElection } = useElection();

  const selectedGroupId = selectedGroup?.id ?? electionGroups[0]?.id;

  return (
    <div className="space-y-1">
      <span className={FILTER_LABEL_CLASS}>
        Select election:
      </span>
      <SelectElection
        selectedId={selectedElection?.id}
        partyId={party?.id}
        electionGroupId={selectedGroupId}
        fetchElection={({ data }) => getElections({
          data: {
            partyId: data.partyId,
            election_group_id: data.electionGroupId ? Number(data.electionGroupId) : undefined,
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
  );
}
