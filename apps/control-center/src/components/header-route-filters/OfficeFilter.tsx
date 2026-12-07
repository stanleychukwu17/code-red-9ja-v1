import { useEffect, useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { getElectionGroupElections, type ElectionGroupElection } from "#/lib/server/election_groups";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useElection } from "#/hooks/useElection";
import { FilterSelect } from "../OperationalFilterBar";

/**
 * Office selector scoped to the active election group's contested elections.
 * Used on results-related routes in the header.
 */
export function OfficeFilter() {
  const { electionGroups, selectedGroup } = useElectionGroup();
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

  const elections: ElectionGroupElection[] = electionsData?.data?.elections ?? [];

  // Deduplicate distinct offices present in the active election group (Map preserves insertion order for numeric IDs)
  const offices = useMemo(() => {
    const map = new Map<string, { id: string; name: string }>();

    for (const e of elections) {
      if (e.office_id == null) continue;

      // Only add each office once (multiple elections in a group can share the same office)
      const key = String(e.office_id);
      if (!map.has(key)) {
        map.set(key, { id: key, name: e.office_name });
      }
    }

    // Convert the deduplicated Map entries into an array for the dropdown
    return Array.from(map.values());
  }, [elections]);

  // Use the active election's office if it exists in this group; otherwise default to the first available office
  const selectedOfficeId =
    selectedElection?.office_id && offices.some((o) => o.id === String(selectedElection.office_id))
      ? String(selectedElection.office_id)
      : offices[0]?.id ?? "";

  // Auto-select the first election in Redux when none is selected or it doesn't belong to this group.
  useEffect(() => {
    if (elections.length === 0) return;
    const hasValidSelection = Boolean(
      selectedElection?.office_id && offices.some((o) => o.id === String(selectedElection.office_id)),
    );
    if (!hasValidSelection) {
      setElection(elections[0]);
    }
  }, [elections, offices, selectedElection?.office_id, setElection]);

  return (
    <FilterSelect
      label="Select office"
      value={selectedOfficeId}
      onValueChange={(val) => {
        const found = elections.find((e) => String(e.office_id) === val);
        if (found) setElection(found);
      }}
      placeholder="Select office"
      options={offices.map((o) => ({
        value: o.id,
        label: o.name,
      }))}
    />
  );
}
