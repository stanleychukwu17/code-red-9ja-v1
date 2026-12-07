import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getInecUploadedResults } from "#/lib/server/election-results";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/inec-uploaded")({
  head: () =>
    getPageHeader({
      title: "INEC Uploaded | Results Uploaded",
    }),
  component: InecUploadedPage,
});

type ResultSheetCardData = {
  id: string;
  image: string;
  state: string;
  lga: string;
  puCode: string;
  results: {
    party: string;
    partyColor: string;
    barColor: string;
    votes: number;
    candidate: string;
    isLeader?: boolean;
  }[];
};

// Shows each party's vote bar and candidate name
function CandidateBreakdownList({
  results,
}: {
  results: ResultSheetCardData["results"];
}) {
  // Find the highest vote count so bars fit nicely
  const maxVotes = Math.max(...results.map((r) => r.votes), 1);

  return (
    <div className="space-y-4">
      {results.map((row) => {
        // Make the bar width at least 12% so small numbers still show
        const widthPct = Math.max(12, Math.round((row.votes / maxVotes) * 100));

        return (
          <div key={row.party} className="flex items-center gap-3">
            <div className="flex-1 min-w-0 space-y-1.5">
              {/* Vote bar */}
              <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                <div
                  className={`h-full rounded-full ${row.barColor}`}
                  style={{ width: `${widthPct}%` }}
                />
              </div>

              {/* Party, votes, and candidate name */}
              <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                <span className="tabular-nums">
                  {row.party} - {row.votes}
                </span>
                <span className="text-muted-foreground font-medium truncate">
                  {row.candidate}
                </span>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

// Page that shows one INEC uploaded result sheet
function InecUploadedPage() {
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

  const fetchInecResults = useServerFn(getInecUploadedResults);
  // Load INEC result sheets page by page when party and election group are ready.
  useInfiniteQuery({
    queryKey: ["inec-uploaded-results", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) =>
      fetchInecResults({
        data: {
          ...filters,
          partyId: party?.id as number,
          cursor: pageParam,
          limit: 20,
        },
      }),
    getNextPageParam: (lastPage) => lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id),
    staleTime: 5 * 60 * 1000,
  });

  const item = {
    id: "pu-10-15-179",
    image: "/nigerian_result_sheet_mockup.png",
    state: "Lagos state",
    lga: "Bwari",
    puName: "Bwari Primary School",
    puCode: "10/15/179",
    results: [
      {
        party: "APC",
        partyColor: "bg-emerald-600 text-white",
        barColor: "bg-emerald-500",
        votes: 450,
        candidate: "Atiku",
        isLeader: true,
      },
      {
        party: "NDC",
        partyColor: "bg-indigo-700 text-white",
        barColor: "bg-indigo-500",
        votes: 120,
        candidate: "Peter Obi",
      },
    ],
  };

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-black text-foreground">INEC Uploaded Results</h1>
        <p className="text-xs text-muted-foreground mt-1">
          List of all INEC uploaded result sheets
        </p>
      </div>
      <div className="flex flex-col lg:flex-row items-start gap-6">
        <div className="w-full lg:max-w-[80%] flex-1 min-w-0">
          <article className="space-y-4 w-50">
            {/* Uploaded EC8A Sheet Image */}
            <div className="rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60">
              <img
                src={item.image}
                alt={`Result sheet for PU ${item.puCode}`}
                className="w-full h-full object-cover"
              />
            </div>
            {/* Location Metadata Strip */}
            <div className="flex flex-col divide-y divide-border rounded-2xl bg-muted/60 px-3 py-1">
              <div className="flex items-center justify-between gap-2 py-2">
                <p className="text-[11px] text-muted-foreground">State</p>
                <p className="text-xs font-semibold text-foreground truncate">{item.state}</p>
              </div>
              <div className="flex items-center justify-between gap-2 py-2">
                <p className="text-[11px] text-muted-foreground">LGA</p>
                <p className="text-xs font-semibold text-foreground truncate">{item.lga}</p>
              </div>
              <div className="flex items-center justify-between gap-2 py-2">
                <p className="text-[11px] text-muted-foreground">PU Name</p>
                <p className="text-xs font-semibold text-foreground truncate">{item.puName}</p>
              </div>
              <div className="flex items-center justify-between gap-2 py-2">
                <p className="text-[11px] text-muted-foreground">PU Code</p>
                <p className="text-xs font-semibold text-foreground tabular-nums truncate">
                  {item.puCode}
                </p>
              </div>
            </div>
            {/* Party / Candidate Breakdown */}
            <div className="px-1">
              <CandidateBreakdownList results={item.results} />
            </div>
          </article>
        </div>
        <div className="w-full lg:w-[20%] shrink-0">
          SideCard
        </div>
      </div>
    </div>
  );
}
