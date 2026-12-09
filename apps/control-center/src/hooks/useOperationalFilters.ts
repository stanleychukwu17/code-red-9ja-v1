import { useAppDispatch, useAppSelector } from "#/redux/hooks";
import {
  resetOperationalFilters,
  selectActiveLocationLabel,
  selectOperationalFilters,
  setFederalConstituencyId,
  setLgaId,
  setLocationName,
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
  const activeLocationLabel = useAppSelector(selectActiveLocationLabel);

  return {
    ...filters,
    activeLocationLabel,
    setStateId: (id?: number, name?: string) => dispatch(setStateId({ id, name })),
    setSelectorType: (type?: string) => dispatch(setSelectorType(type)),
    setSenatorialDistrictId: (id?: number, name?: string) => dispatch(setSenatorialDistrictId({ id, name })),
    setFederalConstituencyId: (id?: number, name?: string) => dispatch(setFederalConstituencyId({ id, name })),
    setStateConstituencyId: (id?: number) => dispatch(setStateConstituencyId(id)),
    setLgaId: (id?: number, name?: string) => dispatch(setLgaId({ id, name })),
    setWardId: (id?: number, name?: string) => dispatch(setWardId({ id, name })),
    setPollingUnitId: (id?: number, name?: string) => dispatch(setPollingUnitId({ id, name })),
    setLocationName: (
      key: "stateName" | "senatorialDistrictName" | "federalConstituencyName" | "lgaName" | "wardName" | "pollingUnitName",
      name?: string,
    ) => dispatch(setLocationName({ key, name })),
    setResultType: (type: string) => dispatch(setResultType(type)),
    syncWithElectionScope: (scope: Parameters<typeof syncWithElectionScope>[0]) => dispatch(syncWithElectionScope(scope)),
    resetOperationalFilters: () => dispatch(resetOperationalFilters()),
  };
};
