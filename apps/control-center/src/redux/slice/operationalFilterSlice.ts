/**
 * @file Operational Filter Redux Slice
 * @description Manages global geographic drill-down filters from the header OperationalFilterBar
 * so any route can derive active location scope for DB queries.
 */

import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { RootState } from "../store";

export type OperationalFilterState = {
  stateId: number | undefined;
  selectorType: string | undefined;
  senatorialDistrictId: number | undefined;
  federalConstituencyId: number | undefined;
  stateConstituencyId: number | undefined;
  lgaId: number | undefined;
  wardId: number | undefined;
  pollingUnitId: number | undefined;
  resultType: string;
};

const initialState: OperationalFilterState = {
  stateId: undefined,
  selectorType: undefined,
  senatorialDistrictId: undefined,
  federalConstituencyId: undefined,
  stateConstituencyId: undefined,
  lgaId: undefined,
  wardId: undefined,
  pollingUnitId: undefined,
  resultType: "ec8a",
};

const clearSubLgaScope = (reduxState: OperationalFilterState) => {
  reduxState.lgaId = undefined;
  reduxState.wardId = undefined;
  reduxState.pollingUnitId = undefined;
};

const clearGeographySelectors = (reduxState: OperationalFilterState) => {
  reduxState.senatorialDistrictId = undefined;
  reduxState.federalConstituencyId = undefined;
  reduxState.stateConstituencyId = undefined;
};

export const operationalFilterSlice = createSlice({
  name: "operationalFilter",
  initialState,
  reducers: {
    setStateId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.stateId = action.payload;
      reduxState.selectorType = undefined;
      clearGeographySelectors(reduxState);
      clearSubLgaScope(reduxState);
    },
    setSelectorType: (reduxState, action: PayloadAction<string | undefined>) => {
      reduxState.selectorType = action.payload;
      clearGeographySelectors(reduxState);
      clearSubLgaScope(reduxState);
    },
    setSenatorialDistrictId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.senatorialDistrictId = action.payload;
      clearSubLgaScope(reduxState);
    },
    setFederalConstituencyId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.federalConstituencyId = action.payload;
      clearSubLgaScope(reduxState);
    },
    setStateConstituencyId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.stateConstituencyId = action.payload;
      clearSubLgaScope(reduxState);
    },
    setLgaId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.lgaId = action.payload;
      reduxState.wardId = undefined;
      reduxState.pollingUnitId = undefined;
    },
    setWardId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.wardId = action.payload;
      reduxState.pollingUnitId = undefined;
    },
    setPollingUnitId: (reduxState, action: PayloadAction<number | undefined>) => {
      reduxState.pollingUnitId = action.payload;
    },
    setResultType: (reduxState, action: PayloadAction<string>) => {
      reduxState.resultType = action.payload;
    },
    syncWithElectionScope: (
      reduxState,
      action: PayloadAction<{
        stateId?: number;
        senatorialDistrictId?: number;
        federalConstituencyId?: number;
        stateConstituencyId?: number;
        lgaId?: number;
        wardId?: number;
      }>,
    ) => {
      const scope = action.payload;
      if (scope.stateId !== undefined && reduxState.stateId !== scope.stateId) {
        reduxState.stateId = scope.stateId;
        reduxState.selectorType = undefined;
        clearGeographySelectors(reduxState);
        clearSubLgaScope(reduxState);
      }
      if (scope.senatorialDistrictId !== undefined) {
        reduxState.selectorType = "senatorial";
        if (reduxState.senatorialDistrictId !== scope.senatorialDistrictId) {
          reduxState.senatorialDistrictId = scope.senatorialDistrictId;
          reduxState.federalConstituencyId = undefined;
          clearSubLgaScope(reduxState);
        }
      } else if (scope.federalConstituencyId !== undefined) {
        reduxState.selectorType = "federal";
        if (reduxState.federalConstituencyId !== scope.federalConstituencyId) {
          reduxState.federalConstituencyId = scope.federalConstituencyId;
          reduxState.senatorialDistrictId = undefined;
          clearSubLgaScope(reduxState);
        }
      }
      if (scope.stateConstituencyId !== undefined) {
        reduxState.stateConstituencyId = scope.stateConstituencyId;
      }
      if (scope.lgaId !== undefined && reduxState.lgaId !== scope.lgaId) {
        reduxState.lgaId = scope.lgaId;
        reduxState.wardId = undefined;
        reduxState.pollingUnitId = undefined;
      }
      if (scope.wardId !== undefined && reduxState.wardId !== scope.wardId) {
        reduxState.wardId = scope.wardId;
        reduxState.pollingUnitId = undefined;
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
  setResultType,
  syncWithElectionScope,
  resetOperationalFilters,
} = operationalFilterSlice.actions;

export const selectOperationalFilters = (reduxState: RootState) => reduxState.operationalFilter;

export default operationalFilterSlice.reducer;
