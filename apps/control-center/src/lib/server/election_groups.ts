import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "#/lib/config";

export const getElectionGroups = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
            limit?: number;
            cursor?: string | number;
            partyId?: number;
            orderBy?: string;
            order?: string;
            active?: boolean;
          }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.limit) params.append("limit", String(data.limit));
      if (data?.cursor) params.append("cursor", String(data.cursor));
      if (data?.orderBy) params.append("orderBy", data.orderBy);
      if (data?.order) params.append("order", data.order);
      if (data?.active !== undefined) params.append("active", String(data.active));
      const qs = params.toString();
      const response = await apiFetch(API_URL.electionGroups(qs));
      const resData = await response.json();
      return resData;
    } catch (error) {
      return { success: false, message: "Failed to fetch election groups from API" };
    }
  });

export type ElectionGroupElection = {
  id: number;
  fake_id: number;
  election_group_id: number;
  state_id: number | null;
  senatorial_district_id: number | null;
  federal_constituency_id: number | null;
  state_constituency_id: number | null;
  lga_id: number | null;
  ward_id: number | null;
  office_id: number;
  name: string;
  election_date: string;
  scope: string;
  created_at: string;
  updated_at: string;
  office_election: string;
  office_name: string;
  status: string;
};

export type ElectionGroupElectionsResponse = {
  success: boolean;
  message?: string;
  data?: {
    elections: ElectionGroupElection[];
  };
};

export const getElectionGroupElections = createServerFn({ method: "GET" })
  .inputValidator((groupId: number | string) => groupId)
  .handler(async ({ data: groupId }): Promise<ElectionGroupElectionsResponse> => {
    try {
      const response = await apiFetch(API_URL.electionGroupElections(groupId));
      const resData = (await response.json()) as ElectionGroupElectionsResponse;
      return resData;
    } catch {
      return { success: false, message: "Failed to fetch group elections from API" };
    }
  });
