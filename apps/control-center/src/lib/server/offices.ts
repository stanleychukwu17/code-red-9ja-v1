import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "../config";

export const getOffices = createServerFn({ method: "GET" })
  .inputValidator(
    (data: { limit?: number; cursor?: string | number; contested?: boolean } | undefined) => data,
  )
  .handler(async ({ data }) => {
    try {
      const response = await apiFetch(
        API_URL.offices({
          limit: data?.limit ?? 50,
          cursor: data?.cursor,
          contested: data?.contested,
        }),
      );
      return await response.json();
    } catch {
      return { success: false, message: "Failed to fetch offices from API" };
    }
  });

export const getContestedOffices = createServerFn({ method: "GET" })
  .inputValidator((data: { limit?: number; cursor?: string | number } | undefined) => data)
  .handler(async ({ data }) => {
    return await getOffices({ data: { ...data, contested: true } });
  });
