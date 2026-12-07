import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "#/lib/config";

export const getPollingUnits = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          wardID?: number;
          lgaID?: number;
          stateID?: number;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.wardID) params.append("ward_id", String(data.wardID));
      if (data?.lgaID) params.append("lga_id", String(data.lgaID));
      if (data?.stateID) params.append("state_id", String(data.stateID));
      const qs = params.toString();

      const url = API_URL.pollingUnits(qs);
      const response = await apiFetch(url);
      const resData = await response.json();
      return resData;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch polling units: " + (error as Error).message,
      };
    }
  });

export const getLGAs = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          stateId?: number;
          senatorialDistrictId?: number;
          federalConstituencyId?: number;
          stateConstituencyId?: number;
          limit?: number;
          cursor?: string;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.stateId) params.append("state_id", String(data.stateId));
      if (data?.senatorialDistrictId) params.append("senatorial_district_id", String(data.senatorialDistrictId));
      if (data?.federalConstituencyId) params.append("federal_constituency_id", String(data.federalConstituencyId));
      if (data?.stateConstituencyId) params.append("state_constituency_id", String(data.stateConstituencyId));
      if (data?.limit) params.append("limit", String(data.limit));
      else params.append("limit", "200");
      if (data?.cursor) params.append("cursor", String(data.cursor));
      const qs = params.toString();

      const url = API_URL.getLGAs(qs);
      const response = await apiFetch(url);
      const resData = await response.json();
      return resData;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch LGAs: " + (error as Error).message,
      };
    }
  });

export const getWards = createServerFn({ method: "GET" })
  .inputValidator(
    (
      data:
        | {
          lga_id?: number;
          stateId?: number;
          stateConstituencyId?: number;
          limit?: number;
          cursor?: string;
        }
        | undefined,
    ) => data,
  )
  .handler(async ({ data }) => {
    try {
      const params = new URLSearchParams();
      if (data?.lga_id) params.append("lga_id", String(data.lga_id));
      if (data?.stateId) params.append("state_id", String(data.stateId));
      if (data?.stateConstituencyId)
        params.append(
          "state_constituency_id",
          String(data.stateConstituencyId),
        );
      if (data?.limit) params.append("limit", String(data.limit));
      else params.append("limit", "200");
      if (data?.cursor) params.append("cursor", String(data.cursor));
      const qs = params.toString();

      const url = API_URL.getWards(qs);
      const response = await apiFetch(url);
      const resData = await response.json();
      return resData;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch wards: " + (error as Error).message,
      };
    }
  });
