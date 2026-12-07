import { createServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { apiFetch } from "./fetch";
import { API_URL } from "#/lib/config";

export type ElectionFilters = {
  election_group_ids: number[];
  scopes: string[];
  statuses: string[];
  state_ids: number[];
  office_ids: number[];
  date_from?: string;
  date_to?: string;
};

export type GetElectionsProps = {
  limit?: number;
  cursor?: string | number;
  partyId?: number | string;
  partyShortName?: string;
  search?: string;
  election_group_ids?: number[];
  election_group_id?: number;
  scopes?: string[];
  statuses?: string[];
  state_ids?: number[];
  office_ids?: number[];
  date_from?: string;
  date_to?: string;
};

export const getElections = createServerFn({ method: "GET" })
  .inputValidator((data?: GetElectionsProps) => data)
  .handler(async ({ data }) => {
    try {
      const limit = data?.limit || 20;
      const cursor = data?.cursor || "";
      const userDetailsCookie = getCookie("user_details");

      let resolvedPartyId = data?.partyId;
      if (!resolvedPartyId && userDetailsCookie) {
        try {
          const user = JSON.parse(userDetailsCookie);
          if (user?.party_id) {
            resolvedPartyId = user.party_id;
          } else if (user?.party?.id) {
            resolvedPartyId = user.party.id;
          }
        } catch (e) { }
      }

      const params = new URLSearchParams();
      if (limit) params.append("limit", String(limit));
      if (cursor) params.append("cursor", String(cursor));
      if (resolvedPartyId) params.append("party_id", String(resolvedPartyId));
      if (data?.search) params.append("search", data.search);
      if (data?.election_group_ids?.length) {
        params.append("election_group_ids", data.election_group_ids.join(","));
      } else if (data?.election_group_id) {
        params.append("election_group_ids", String(data.election_group_id));
        params.append("election_group_id", String(data.election_group_id));
      }
      if (data?.scopes?.length) params.append("scopes", data.scopes.join(","));
      if (data?.statuses?.length) params.append("statuses", data.statuses.join(","));
      if (data?.state_ids?.length) params.append("state_ids", data.state_ids.join(","));
      if (data?.office_ids?.length) params.append("office_ids", data.office_ids.join(","));
      if (data?.date_from) params.append("date_from", data.date_from);
      if (data?.date_to) params.append("date_to", data.date_to);

      const qs = params.toString();
      const response = await apiFetch(API_URL.elections(qs));
      const resData = await response.json();

      if (resData.success && Array.isArray(resData.data?.elections)) {
        resData.data.elections = resData.data.elections.map((election: any) => {
          const candidateId = election.candidate_id ? Number(election.candidate_id) : undefined;
          const runningMateId = election.running_mate_id ? Number(election.running_mate_id) : undefined;

          const candidateFirstName = election.candidate_first_name;
          const candidateLastName = election.candidate_last_name;
          const candidateName = `${candidateFirstName} ${candidateLastName}`.trim();
          const candidateAvatar = election.candidate_avatar || undefined;

          const runningMateFirstName = election.running_mate_first_name;
          const runningMateLastName = election.running_mate_last_name;
          const runningMateName = `${runningMateFirstName} ${runningMateLastName}`.trim();
          const runningMateAvatar = election.running_mate_avatar || undefined;

          return {
            ...election,
            candidate: candidateId ? { id: candidateId, name: candidateName, avatar: candidateAvatar, } : undefined,
            running_mate: runningMateId ? { id: runningMateId, name: runningMateName, avatar: runningMateAvatar, } : undefined,
          };
        });
      }

      return resData;
    } catch (error) {
      return { success: false, message: "Failed to fetch elections from API" };
    }
  });

export const getElectionsByGroup = createServerFn({ method: "GET" })
  .inputValidator((groupId: string | number) => groupId)
  .handler(async ({ data: groupId }) => {
    try {
      const response = await apiFetch(
        API_URL.electionGroupElections(groupId),
      );
      const resData = await response.json();
      return resData;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch group elections: " + (error as Error).message,
      };
    }
  });
