import { createServerFn } from "@tanstack/react-start";
import { apiFetch } from "./fetch";
import { API_URL } from "#/lib/config";

// ========================================================
// PARTIES
// ========================================================

// Fetch all parties
export const getParties = createServerFn({ method: "GET" }).handler(
  async () => {
    try {
      const response = await apiFetch(API_URL.parties);
      const resData = await response.json();
      return resData;
    } catch (error) {
      return { success: false, message: "Failed to fetch parties from API" };
    }
  },
);

// Fetch public parties listing
export const getPublicParties = createServerFn({ method: "POST" }).handler(
  async () => {
    try {
      const response = await apiFetch(API_URL.publicParties, {
        method: "GET", // The route is GET in router.go
      });
      const resData = await response.json();
      return resData;
    } catch (error) {
      return {
        success: false,
        message: "Failed to fetch public parties from API",
      };
    }
  },
);





