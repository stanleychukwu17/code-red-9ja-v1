/**
 * @file Election Redux Slice
 * @description Manages global election selection state, active election group, current ballot race,
 * and live streaming mode toggle in application memory.
 */

import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { RootState } from "../store";

export type ElectionState = {
  selectedElectionGroup: any | null;
  selectedElection: any | null;
};

const initialState: ElectionState = {
  selectedElectionGroup: null,
  selectedElection: null,
};

export const electionSlice = createSlice({
  name: "election",
  initialState,
  reducers: {
    setElectionGroup: (state, action: PayloadAction<any | null>) => {
      if (state.selectedElectionGroup?.id !== action.payload?.id) {
        state.selectedElection = null;
      }
      state.selectedElectionGroup = action.payload;
    },
    setElection: (state, action: PayloadAction<any | null>) => {
      state.selectedElection = action.payload;
    },
  },
});

export const {
  setElectionGroup,
  setElection,
} = electionSlice.actions;

// Selectors
export const selectedGroup = (state: RootState) => state.election.selectedElectionGroup;
export const selectedElection = (state: RootState) => state.election.selectedElection;

export default electionSlice.reducer;
