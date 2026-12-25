import { createServerFn } from "@tanstack/react-start";
import { API_URL } from "../config";
import { apiFetchJson } from "./fetch";

export const getINECResultGrabbers = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          limit?: number;
          cursor?: string | number;
          election_group_ids?: number[];
          scopes?: string[];
          statuses?: string[];
          state_ids?: number[];
          office_ids?: number[];
          date_from?: string;
          date_to?: string;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(
        API_URL.inecResultGrabbers({
          limit: data?.limit,
          cursor: data?.cursor,
          election_group_ids: data?.election_group_ids,
          scopes: data?.scopes,
          statuses: data?.statuses,
          state_ids: data?.state_ids,
          office_ids: data?.office_ids,
          date_from: data?.date_from,
          date_to: data?.date_to,
        }),
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to fetch INEC result grabbers",
      };
    }
  });

export const getINECResultGrabberLogs = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          grabberId?: number | string;
          limit?: number;
          cursor?: string | number;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(
        API_URL.inecResultGrabberLogs({
          grabberId: data?.grabberId,
          limit: data?.limit,
          cursor: data?.cursor,
        }),
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to fetch INEC result grabber logs",
      };
    }
  });

export const syncINECResultGrabber = createServerFn({ method: "POST" })
  .inputValidator(
    (data: {
      id: number | string;
      uploadToR2?: boolean;
      aiExtract?: boolean;
      force?: boolean;
      year?: number;
      inecElectionId?: string;
      lgaId?: string;
      wardId?: string;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      const body: Record<string, unknown> = {};
      if (data.uploadToR2 !== undefined) body.upload_to_r2 = data.uploadToR2;
      if (data.aiExtract !== undefined) body.ai_extract = data.aiExtract;
      if (data.force !== undefined) body.force = data.force;
      if (data.year !== undefined) body.year = data.year;
      if (data.inecElectionId) body.inec_election_id = data.inecElectionId;
      if (data.lgaId) body.lga_id = data.lgaId;
      if (data.wardId) body.ward_id = data.wardId;

      return await apiFetchJson(
        API_URL.syncINECResultGrabber(data.id, data.uploadToR2, data.aiExtract),
        {
          method: "POST",
          body: JSON.stringify(body),
        },
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to sync INEC result grabber",
      };
    }
  });

export const syncINECMongoIDs = createServerFn({ method: "POST" })
  .inputValidator((data: { inecElectionId: string }) => data)
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(API_URL.syncINECMongoIDs, {
        method: "POST",
        body: JSON.stringify({ inec_election_id: data.inecElectionId }),
      });
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to sync LGA and ward IDs",
      };
    }
  });

export const previewINECElections = createServerFn({ method: "GET" })
  .inputValidator((data: { id: number | string; year?: number }) => data)
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(
        API_URL.previewINECElections(data.id, data.year),
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to preview INEC elections",
      };
    }
  });

export const discoverINECElections = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      officeId: number | string;
      stateId?: number | string;
      year?: number;
    }) => data,
  )
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(API_URL.discoverINECElections(data));
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to discover INEC elections",
      };
    }
  });

export const toggleINECResultGrabberPause = createServerFn({ method: "POST" })
  .inputValidator((data: { id: number | string }) => data)
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson(
        API_URL.toggleINECResultGrabberPause(data.id),
        { method: "POST" },
      );
    } catch (error: any) {
      return {
        success: false,
        message: error?.message || "Failed to toggle INEC result grabber status",
      };
    }
  });

export type EEc8aFieldCrossCheck = {
  field: string;
  label: string;
  declared: number;
  extracted: number;
  matches: boolean;
};

export type MockEEc8aSubmitInput = {
  election_id: number;
  polling_unit_id: number;
  result_sheet_image_url: string;
  registered_voters: number;
  accredited_voters: number;
  votes_cast: number;
  valid_votes: number;
  rejected_votes: number;
  party_votes: Record<string, number>;
};

export type MockEEc8aSubmitResult = {
  saved: boolean;
  result_id: number;
  election_id: number;
  election_group_id: number;
  polling_unit_id: number;
  result_sheet_image_url: string;
  status: string;
  ai_extracted: boolean;
  is_valid_result_sheet?: boolean;
  result_is_ai_generated?: boolean;
  confidence_score?: string;
  serial_number?: string;
  sheet_date?: string;
  presiding_officer_name?: string;
  has_presiding_officer_signature: boolean;
  dispute_codes: string[];
  disputed_reason?: string;
  mismatch_count: number;
  ballot_checks: EEc8aFieldCrossCheck[] | null;
  party_checks: EEc8aFieldCrossCheck[] | null;
  winner_parties: string[] | null;
  winner_outcome?: string;
  winner_votes: number;
};

export const submitINECMockEEc8a = createServerFn({ method: "POST" })
  .inputValidator((data: MockEEc8aSubmitInput) => data)
  .handler(async ({ data }) => {
    try {
      return await apiFetchJson<{
        success: boolean;
        message?: string;
        data?: MockEEc8aSubmitResult;
      }>(
        API_URL.submitINECMockEEc8a,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        },
      );
    } catch (error: any) {
      return {
        success: false as const,
        message: error?.message || "Failed to submit INEC E-EC8A result",
      };
    }
  });
