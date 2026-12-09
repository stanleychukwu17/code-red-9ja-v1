/**
 * @file Operational Filter Redux Slice
 * @description Manages global geographic drill-down filters from the header OperationalFilterBar
 * so any route can derive active location scope for DB queries.
 */

import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { RootState } from "../store";

export type OperationalFilterState = {
  stateId: number | undefined;
  stateName: string | undefined;
  selectorType: string | undefined;
  senatorialDistrictId: number | undefined;
  senatorialDistrictName: string | undefined;
  federalConstituencyId: number | undefined;
  federalConstituencyName: string | undefined;
  stateConstituencyId: number | undefined;
  lgaId: number | undefined;
  lgaName: string | undefined;
  wardId: number | undefined;
  wardName: string | undefined;
  pollingUnitId: number | undefined;
  pollingUnitName: string | undefined;
  resultType: string;
};

type IdNamePayload = number | { id?: number; name?: string } | undefined;

const extractIdAndName = (payload: IdNamePayload): { id?: number; name?: string } =>
  typeof payload === "object" && payload !== null ? payload : { id: payload };

const initialState: OperationalFilterState = {
  stateId: undefined,
  stateName: undefined,
  selectorType: undefined,
  senatorialDistrictId: undefined,
  senatorialDistrictName: undefined,
  federalConstituencyId: undefined,
  federalConstituencyName: undefined,
  stateConstituencyId: undefined,
  lgaId: undefined,
  lgaName: undefined,
  wardId: undefined,
  wardName: undefined,
  pollingUnitId: undefined,
  pollingUnitName: undefined,
  resultType: "ec8a",
};

const clearSubLgaScope = (reduxState: OperationalFilterState) => {
  reduxState.lgaId = undefined;
  reduxState.lgaName = undefined;
  reduxState.wardId = undefined;
  reduxState.wardName = undefined;
  reduxState.pollingUnitId = undefined;
  reduxState.pollingUnitName = undefined;
};

const clearGeographySelectors = (reduxState: OperationalFilterState) => {
  reduxState.senatorialDistrictId = undefined;
  reduxState.senatorialDistrictName = undefined;
  reduxState.federalConstituencyId = undefined;
  reduxState.federalConstituencyName = undefined;
  reduxState.stateConstituencyId = undefined;
};

export const operationalFilterSlice = createSlice({
  name: "operationalFilter",
  initialState,
  reducers: {
    setStateId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.stateId = id;
      reduxState.stateName = id ? name : undefined;
      reduxState.selectorType = undefined;
      clearGeographySelectors(reduxState);
      clearSubLgaScope(reduxState);
    },

    setSelectorType: (reduxState, action: PayloadAction<string | undefined>) => {
      reduxState.selectorType = action.payload;
      clearGeographySelectors(reduxState);
      clearSubLgaScope(reduxState);
    },

    setSenatorialDistrictId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.senatorialDistrictId = id;
      reduxState.senatorialDistrictName = id ? name : undefined;
      clearSubLgaScope(reduxState);
    },

    setFederalConstituencyId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.federalConstituencyId = id;
      reduxState.federalConstituencyName = id ? name : undefined;
      clearSubLgaScope(reduxState);
    },

    setStateConstituencyId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.stateConstituencyId = action.payload;
      clearSubLgaScope(reduxState);
    },

    setLgaId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.lgaId = id;
      reduxState.lgaName = id ? name : undefined;
      reduxState.wardId = undefined;
      reduxState.wardName = undefined;
      reduxState.pollingUnitId = undefined;
      reduxState.pollingUnitName = undefined;
    },

    setWardId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.wardId = id;
      reduxState.wardName = id ? name : undefined;
      reduxState.pollingUnitId = undefined;
      reduxState.pollingUnitName = undefined;
    },

    setPollingUnitId: (reduxState, action: PayloadAction<IdNamePayload>) => {
      const { id, name } = extractIdAndName(action.payload);
      reduxState.pollingUnitId = id;
      reduxState.pollingUnitName = id ? name : undefined;
    },

    setLocationName: (
      reduxState,
      action: PayloadAction<{
        key: "stateName" | "senatorialDistrictName" | "federalConstituencyName" | "lgaName" | "wardName" | "pollingUnitName";
        name?: string;
      }>,
    ) => {
      reduxState[action.payload.key] = action.payload.name;
    },

    setResultType: (reduxState, action: PayloadAction<string>) => {
      reduxState.resultType = action.payload;
    },

    // Lock the location filters to match the chosen election's area
    syncWithElectionScope: (
      reduxState,
      action: PayloadAction<{
        stateId?: number;
        stateName?: string;
        senatorialDistrictId?: number;
        senatorialDistrictName?: string;
        federalConstituencyId?: number;
        federalConstituencyName?: string;
        stateConstituencyId?: number;
        lgaId?: number;
        lgaName?: string;
        wardId?: number;
        wardName?: string;
      }>,
    ) => {
      const scope = action.payload;

      // If the election is for a different state, switch state and clear smaller filters
      if (scope.stateId !== undefined && reduxState.stateId !== scope.stateId) {
        reduxState.stateId = scope.stateId;
        reduxState.stateName = scope.stateName;
        reduxState.selectorType = undefined;
        clearGeographySelectors(reduxState);
        clearSubLgaScope(reduxState);
      } else if (scope.stateId !== undefined && scope.stateName && !reduxState.stateName) {
        reduxState.stateName = scope.stateName;
      }

      // If it's a senatorial or federal election, pick that district and clear smaller filters
      if (scope.senatorialDistrictId !== undefined) {
        reduxState.selectorType = "senatorial";
        if (reduxState.senatorialDistrictId !== scope.senatorialDistrictId) {
          reduxState.senatorialDistrictId = scope.senatorialDistrictId;
          reduxState.senatorialDistrictName = scope.senatorialDistrictName;
          reduxState.federalConstituencyId = undefined;
          reduxState.federalConstituencyName = undefined;
          clearSubLgaScope(reduxState);
        } else if (scope.senatorialDistrictName && !reduxState.senatorialDistrictName) {
          reduxState.senatorialDistrictName = scope.senatorialDistrictName;
        }
      } else if (scope.federalConstituencyId !== undefined) {
        reduxState.selectorType = "federal";
        if (reduxState.federalConstituencyId !== scope.federalConstituencyId) {
          reduxState.federalConstituencyId = scope.federalConstituencyId;
          reduxState.federalConstituencyName = scope.federalConstituencyName;
          reduxState.senatorialDistrictId = undefined;
          reduxState.senatorialDistrictName = undefined;
          clearSubLgaScope(reduxState);
        } else if (scope.federalConstituencyName && !reduxState.federalConstituencyName) {
          reduxState.federalConstituencyName = scope.federalConstituencyName;
        }
      }

      // Set the state constituency if the election has one
      if (scope.stateConstituencyId !== undefined) {
        reduxState.stateConstituencyId = scope.stateConstituencyId;
      }

      // If the election is for a new LGA, set it and clear ward and polling unit
      if (scope.lgaId !== undefined && reduxState.lgaId !== scope.lgaId) {
        reduxState.lgaId = scope.lgaId;
        reduxState.lgaName = scope.lgaName;
        reduxState.wardId = undefined;
        reduxState.wardName = undefined;
        reduxState.pollingUnitId = undefined;
        reduxState.pollingUnitName = undefined;
      } else if (scope.lgaId !== undefined && scope.lgaName && !reduxState.lgaName) {
        reduxState.lgaName = scope.lgaName;
      }

      // If the election is for a new ward, set it and clear polling unit
      if (scope.wardId !== undefined && reduxState.wardId !== scope.wardId) {
        reduxState.wardId = scope.wardId;
        reduxState.wardName = scope.wardName;
        reduxState.pollingUnitId = undefined;
        reduxState.pollingUnitName = undefined;
      } else if (scope.wardId !== undefined && scope.wardName && !reduxState.wardName) {
        reduxState.wardName = scope.wardName;
      }
    },
    resetOperationalFilters: () => initialState,
  },
});

export const {
  setStateId,
  setSelectorType,
  setSenatorialDistrictId,
  setFederalConstituencyId,
  setStateConstituencyId,
  setLgaId,
  setWardId,
  setPollingUnitId,
  setLocationName,
  setResultType,
  syncWithElectionScope,
  resetOperationalFilters,
} = operationalFilterSlice.actions;

export const selectOperationalFilters = (reduxState: RootState) => reduxState.operationalFilter;

export const selectActiveLocationLabel = (reduxState: RootState): string => {
  const f = reduxState.operationalFilter;
  return (
    f.pollingUnitName ||
    f.wardName ||
    f.lgaName ||
    f.senatorialDistrictName ||
    f.federalConstituencyName ||
    f.stateName ||
    "National"
  );
};

export default operationalFilterSlice.reducer;
