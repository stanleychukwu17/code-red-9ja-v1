import { useAppDispatch, useAppSelector } from "#/redux/hooks";
import {
  selectedElection,
  selectedGroup,
  setElection,
  setElectionGroup,
} from "#/redux/slice/electionSlice";

/**
 * Returns true if today matches the given electionDate string (YYYY-MM-DD).
 */
export const isElectionDay = (electionDate?: string | null): boolean => {
  if (!electionDate) return false;
  const today = new Date().toISOString().split("T")[0];
  const d = new Date(electionDate).toISOString().split("T")[0];
  return today === d;
};

/**
 * Pure hook providing global election state, active contest selections,
 * geographic boundaries derived from the active election contest, and dispatch actions from Redux.
 */
export const useElection = () => {
  const dispatch = useAppDispatch();

  const activeGroup = useAppSelector(selectedGroup);
  const activeElection = useAppSelector(selectedElection);

  const electionDay = isElectionDay(activeGroup?.election_date);

  return {
    selectedGroup: activeGroup,
    setElectionGroup: (group: any | null) => dispatch(setElectionGroup(group)),

    selectedElection: activeElection,
    setElection: (election: any | null) => dispatch(setElection(election)),
    // Inherent geographic jurisdiction derived from the active election contest
    selectedStateId: (activeElection?.state_id as number | undefined) ?? undefined,
    selectedDistrictId: (activeElection?.senatorial_district_id as number | undefined) ?? undefined,
    selectedFederalConstituencyId: (activeElection?.federal_constituency_id as number | undefined) ?? undefined,
    selectedStateConstituencyId: (activeElection?.state_constituency_id as number | undefined) ?? undefined,
    selectedLGAId: (activeElection?.lga_id as number | undefined) ?? undefined,
    selectedWardId: (activeElection?.ward_id as number | undefined) ?? undefined,
    electionDay,
  };
};
