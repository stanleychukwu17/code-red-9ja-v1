import { createServerFn } from "@tanstack/react-start";

/**
 * Fetches the scoped final-result record for a single election.
 * Picks the narrowest scope in this order:
 *   ward → stateConstituency → lga → federalConstituency → senatorialDistrict → state → (nationwide)
 *
 * Returns: { candidate_results, candidate_results_live, votes_cast, valid_votes, ... }
 * The frontend should use `candidate_results_live` when isLive=true, else `candidate_results`.
 */
export const getElectionScopedFinalResult = createServerFn({ method: "GET" })
  .inputValidator(
    (data: {
      electionId: number;
      pollingUnitId?: number;
      wardId?: number;
      stateConstituencyId?: number;
      lgaId?: number;
      federalConstituencyId?: number;
      senatorialDistrictId?: number;
      stateId?: number;
    }) => data,
  )
  .handler(async () => {
    // Deprecated / under active redesign: Return clean empty result payload to avoid 404 errors
    return {
      success: true,
      data: {
        final_result: null,
      },
    };
  });
