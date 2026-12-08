import { useAppDispatch, useAppSelector } from "#/redux/hooks";
import {
  resetOperationalFilters,
  selectOperationalFilters,
  setFederalConstituencyId,
  setLgaId,
  setPollingUnitId,
  setResultType,
  setSelectorType,
  setSenatorialDistrictId,
  setStateConstituencyId,
  setStateId,
  setWardId,
  syncWithElectionScope,
} from "#/redux/slice/operationalFilterSlice";

/**
 * Provides global geographic operational filter state and cascading setters from Redux.
 */
export const useOperationalFilters = () => {
  const dispatch = useAppDispatch();
  const filters = useAppSelector(selectOperationalFilters);

  return {
    ...filters,
    setStateId: (id?: number) => dispatch(setStateId(id)),
    setSelectorType: (type?: string) => dispatch(setSelectorType(type)),
    setSenatorialDistrictId: (id?: number) => dispatch(setSenatorialDistrictId(id)),
    setFederalConstituencyId: (id?: number) => dispatch(setFederalConstituencyId(id)),
    setStateConstituencyId: (id?: number) => dispatch(setStateConstituencyId(id)),
    setLgaId: (id?: number) => dispatch(setLgaId(id)),
    setWardId: (id?: number) => dispatch(setWardId(id)),
    setPollingUnitId: (id?: number) => dispatch(setPollingUnitId(id)),
    setResultType: (type: string) => dispatch(setResultType(type)),
    syncWithElectionScope: (scope: Parameters<typeof syncWithElectionScope>[0]) =>
      dispatch(syncWithElectionScope(scope)),
    resetOperationalFilters: () => dispatch(resetOperationalFilters()),
  };
};
