import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getInecNotUploadedPollingUnits } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-not-uploaded")({
  head: () => getPageHeader({
    title: "Polling Units Without INEC Results | Results Uploaded",
  }),
  component: InecNotUploadedPage,
});

function InecNotUploadedPage() {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId } = useOperationalFilters();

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

  const fetchInecNotUploaded = useServerFn(getInecNotUploadedPollingUnits);
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["inec-not-uploaded-polling-units", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) =>
      fetchInecNotUploaded({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 30,
        },
      }),
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: 5 * 60 * 1000,
  });

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-black text-foreground">Polling Units Without INEC Results</h1>
        <p className="text-xs text-muted-foreground mt-1">
          Polling units where INEC has not uploaded results yet
        </p>
      </div>
      <div className="rounded-xl border border-border bg-card p-6 text-sm text-muted-foreground">
        Polling units where INEC has not uploaded results will appear here.
      </div>
    </div>
  );
}
