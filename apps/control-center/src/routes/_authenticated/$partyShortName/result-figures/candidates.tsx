/**
 * @file Result Figures - Candidates View
 * @description Displays a comparative table of candidates competing in the active election contest.
 */

import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { CandidateResultsTable } from "#/components/Tables";
import type { CandidateResultItem } from "#/components/tiles/candidate-result-tile";
import { useElection } from "#/hooks/useElection";
import { RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getScopedElectionResult } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute(
  "/_authenticated/$partyShortName/result-figures/candidates",
)({
  head: () => getPageHeader({ title: "Result Figures - Candidates | Free9ja Control Center" }),
  component: ResultFiguresCandidatesPage,
});

function ResultFiguresCandidatesPage() {
  const {
    selectedElection,
    selectedStateId,
    selectedDistrictId,
    selectedFederalConstituencyId,
    selectedStateConstituencyId,
    selectedLGAId,
    selectedWardId,
  } = useElection();

  const fetchScopedResult = useServerFn(getScopedElectionResult);

  const { data, isLoading } = useQuery({
    queryKey: [
      "result-figures-candidates",
      selectedElection?.id,
      selectedStateId,
      selectedDistrictId,
      selectedFederalConstituencyId,
      selectedStateConstituencyId,
      selectedLGAId,
      selectedWardId,
    ],
    queryFn: async () => {
      if (!selectedElection?.id) return null;
      return fetchScopedResult({
        data: {
          electionId: selectedElection.id,
          stateId: selectedStateId || undefined,
          senatorialDistrictId: selectedDistrictId || undefined,
          federalConstituencyId: selectedFederalConstituencyId || undefined,
          stateConstituencyId: selectedStateConstituencyId || undefined,
          lgaId: selectedLGAId || undefined,
          wardId: selectedWardId || undefined,
        },
      });
    },
    enabled: !!selectedElection?.id,
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const finalResult =
    (data as any)?.data?.final_result || (data as any)?.final_result;
  const items: CandidateResultItem[] = finalResult?.candidate_results ?? [];

  if (isLoading) {
    return (
      <div className="py-16 text-center text-c-50 text-[15px]">
        Loading candidate results...
      </div>
    );
  }

  if (!selectedElection?.id) {
    return (
      <div className="py-16 text-center text-c-50 text-[15px]">
        Select an election to view candidate results.
      </div>
    );
  }

  if (items.length === 0) {
    return (
      <div className="py-16 text-center text-c-50 text-[15px]">
        No candidate results available for this scope.
      </div>
    );
  }

  return <CandidateResultsTable items={items} />;
}
