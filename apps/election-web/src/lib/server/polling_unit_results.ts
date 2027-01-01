import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "../config";

export type CandidateResultInput = {
  party_short_name: string;
  vote_count: number;
  agent_name: number;
  has_signature: number;
};

export const submitPollingUnitResult = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      assignment_id?: number;
      election_id: number;
      election_group_id: number;
      polling_unit_id?: number;
      result_sheet_image_url?: string;
      result_sheet_video_url?: string;
      result_sheet_image_file_id?: number;
      result_sheet_video_file_id?: number;
      image_metadata?: Record<string, any>;
      video_metadata?: Record<string, any>;
      pu_outcome?: "concluded" | "disrupted";
      disruption_code?: string;
      disruption_reason?: string;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const response = await apiFetch(API_URL.pollingUnitResults, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(data),
      });
      const resData = await response.json();
      return { ...resData, status: response.status };
    } catch (error: any) {
      return {
        success: false,
        message: error.message || "Failed to submit result",
      };
    }
  });

export const attachResultVideo = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      result_id: number;
      form_type?: "EC8A" | "EC8B" | "EC8C" | "EC8D";
      result_sheet_video_url: string;
      result_sheet_video_file_id?: number;
      video_metadata?: Record<string, any>;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const response = await apiFetch(API_URL.attachResultVideo(data.result_id), {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          form_type: data.form_type,
          result_sheet_video_url: data.result_sheet_video_url,
          result_sheet_video_file_id: data.result_sheet_video_file_id,
          video_metadata: data.video_metadata,
        }),
      });

      const resData = await response.json();
      return { ...resData, status: response.status };
    } catch (error: any) {
      return { success: false, message: error.message || "Failed to attach video" };
    }
  });

export type ResultFigurePartyItem = {
  party_short_name: string;
  vote_count: number;
  vote_share: number;
  has_signature: boolean;
};

export type ResultFigureDetail = {
  id: number;
  status: string;
  registered_voters: number;
  accredited_voters: number;
  votes_cast: number;
  valid_votes: number;
  rejected_votes: number;
  serial_number: string;
  sheet_date: string;
  officer_name: string;
  has_officer_signature: boolean;
  result_sheet_image_url: string;
  result_sheet_video_url?: string;
  ai_confidence_score: number | null;
  matches_agent?: boolean | null;
  matches_inec?: boolean | null;
  dispute_codes: string[];
  disputed_reason: string;
  parties: ResultFigurePartyItem[];
  created_at: string;
};

export type ResultFiguresResponseData = {
  tab: "pu" | "ward" | "lga" | "state";
  form_type: "EC8A" | "EC8B" | "EC8C" | "EC8D";
  is_rollup: boolean;
  scope_type?: string;
  uploaded_count?: number;
  found: boolean;
  result: ResultFigureDetail | null;
};

export const getResultFigures = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      tab: "pu" | "ward" | "lga" | "state";
      source?: "agent" | "inec";
      election_group_id: number;
      election_id: number;
      state_id?: number;
      lga_id?: number;
      ward_id?: number;
      polling_unit_id?: number;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({
        tab: data.tab,
        election_group_id: String(data.election_group_id),
        election_id: String(data.election_id),
      });
      if (data.source) params.append("source", data.source);
      if (data.state_id) params.append("state_id", String(data.state_id));
      if (data.lga_id) params.append("lga_id", String(data.lga_id));
      if (data.ward_id) params.append("ward_id", String(data.ward_id));
      if (data.polling_unit_id) params.append("polling_unit_id", String(data.polling_unit_id));

      const response = await apiFetch(`${API_URL.resultFigures}?${params.toString()}`);
      const resData = await response.json();
      return { ...resData, status: response.status } as {
        success: boolean;
        message?: string;
        data?: ResultFiguresResponseData;
        status: number;
      };
    } catch (error: any) {
      return { success: false, message: error.message || "Failed to fetch result figures", status: 500 };
    }
  });

export const getMyCollationResults = createServerFn({ method: "GET" })
  .inputValidator((data: { election_group_id: number }) => data)
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams({ election_group_id: String(data.election_group_id) });
      const response = await apiFetch(`${API_URL.myCollationResults}?${params.toString()}`);
      const resData = await response.json();
      return { ...resData, status: response.status };
    } catch (error: any) {
      return { success: false, message: error.message || "Failed to fetch collation results" };
    }
  });

export const getPollingUnitResults = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          election_id?: number;
          election_group_id?: number;
          party_id?: number;
          polling_unit_id?: number;
          status?: string;
          cursor?: number;
          limit?: number;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.election_id)
        params.append("election_id", String(data.election_id));
      if (data?.election_group_id)
        params.append("election_group_id", String(data.election_group_id));
      if (data?.party_id) params.append("party_id", String(data.party_id));
      if (data?.polling_unit_id)
        params.append("polling_unit_id", String(data.polling_unit_id));
      if (data?.status) params.append("status", data.status);
      if (data?.cursor) params.append("cursor", String(data.cursor));
      if (data?.limit) params.append("limit", String(data.limit));
      const qs = params.toString();
      const url = `${API_URL.pollingUnitResults}${qs ? `?${qs}` : ""}`;
      const response = await apiFetch(url);
      const resData = await response.json();
      return { ...resData, status: response.status };
    } catch (error: any) {
      return {
        success: false,
        message: error.message || "Failed to fetch results",
      };
    }
  });

export const getFinalResult = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { election_id: number; polling_unit_id: number }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const response = await apiFetch(
        `${API_URL.pollingUnitResults}/final?election_id=${data.election_id}&polling_unit_id=${data.polling_unit_id}`,
      );
      const resData = await response.json();
      return { ...resData, status: response.status };
    } catch (error: any) {
      return {
        success: false,
        message: error.message || "Failed to fetch final result",
      };
    }
  });
