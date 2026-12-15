/**
 * Ensures a TanStack Start server-function payload with `{ success: false }`
 * throws so TanStack Query enters the error state instead of caching a failure.
 */
export function ensureQuerySuccess<T extends { success?: boolean; message?: string }>(
  result: T | undefined,
  fallbackMessage = "Failed to load data",
): T {
  if (!result || result.success === false) {
    throw new Error(result?.message || fallbackMessage);
  }

  return result;
}
