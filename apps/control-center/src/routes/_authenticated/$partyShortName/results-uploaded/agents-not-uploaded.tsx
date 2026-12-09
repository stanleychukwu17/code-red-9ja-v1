import { createFileRoute } from "@tanstack/react-router";
import { AgentNotUploadedCard } from "#/components/results-uploaded/AgentNotUploadedCard";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/agents-not-uploaded")({
  head: () => getPageHeader({
    title: "Agents Not Uploaded | Results Uploaded",
  }),
  component: AgentsNotUploadedPage,
});

function AgentsNotUploadedPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, activeLocationLabel } = useOperationalFilters();

  // Collect all chosen filters to send to the server
  const filters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  };

  const dummyItems = [
    {
      id: 1,
      state_name: "Lagos",
      lga_name: "Ikeja",
      ward_name: "Alausa",
      polling_unit_name: "Alausa Primary School I",
      polling_unit_code: "24/11/01/001",
    },
    {
      id: 2,
      state_name: "FCT",
      lga_name: "Bwari",
      ward_name: "Usuma",
      polling_unit_name: "Usuma Town Hall",
      polling_unit_code: "37/02/05/014",
    },
    {
      id: 3,
      state_name: "Rivers",
      lga_name: "Port Harcourt",
      ward_name: "Ward 09",
      polling_unit_name: "Model Primary School II",
      polling_unit_code: "32/21/09/008",
    },
  ];

  return (
    <div className="space-y-4">
      <ResultsPageHeader
        title={`Agents Not Uploaded (${activeLocationLabel})`}
        description="Polling unit agents who have not uploaded results yet"
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-500">
          Please select an election from the filter bar above to view agents who have not uploaded results.
        </div>
      ) : (
        <div className="flex flex-wrap gap-6">
          {dummyItems.map((item) => (
            <AgentNotUploadedCard key={item.id} item={item} />
          ))}
        </div>
      )}
    </div>
  );
}
