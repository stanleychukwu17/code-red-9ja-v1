import { useEffect, useMemo, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Loader2 } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { useActiveParties } from "#/hooks/useActiveParties";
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
  }[];
};

// Shows each party's vote bar and count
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
                  className="h-full rounded-full"
                  style={{ width: `${widthPct}%`, backgroundColor: row.barColor }}
                />
              </div>

              {/* Party and votes */}
              <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                <span className="tabular-nums">
                  {row.party} - {row.votes}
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
  const [previewSheet, setPreviewSheet] = useState<{ imageUrl: string; puName: string; puCode: string } | null>(null);
  const { party } = useUserParty();
  const { activeParties } = useActiveParties();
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
  const { data, isLoading, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["inec-uploaded-results", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) =>
      fetchInecResults({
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

  // Watch the bottom of the page so we know when the user scrolls down.
  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  // Load the next page when the user reaches the bottom.
  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Join all loaded pages into one list of results
  const results = data?.pages.flatMap((page: any) => page?.data?.results ?? []) ?? [];

  // Save each party's color by its short name
  const partyColorMap = useMemo(() => {
    const map = new Map<string, string>();
    for (const p of activeParties) {
      if (p.short_name && p.color_hex) {
        map.set(p.short_name.toUpperCase(), p.color_hex);
      }
    }
    return map;
  }, [activeParties]);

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
          {isLoading ? (
            <div className="py-12 flex justify-center">
              <Loader2 className="size-6 animate-spin text-muted-foreground" />
            </div>
          ) : results.length === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              No INEC uploaded results found for the selected filters.
            </div>
          ) : (
            <div className="flex flex-wrap gap-6">
              {results.map((item: any) => {
                const mappedScores = (item.scores ?? []).slice(0, 2).map((sc: any) => ({
                  party: sc.party_short_name,
                  partyColor: "bg-muted text-foreground",
                  barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
                  votes: sc.vote_count ?? 0,
                }));

                const imageUrl = item.result_sheet_image_url || "/nigerian_result_sheet_mockup.png";

                return (
                  <article key={item.id} className="space-y-4 w-50">
                    {/* Uploaded EC8A Sheet Image */}
                    <button
                      type="button"
                      onClick={() =>
                        setPreviewSheet({
                          imageUrl,
                          puName: item.polling_unit_name,
                          puCode: item.polling_unit_code,
                        })
                      }
                      className="w-full rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60 cursor-pointer block"
                    >
                      <img
                        src={imageUrl}
                        alt={`Result sheet for PU ${item.polling_unit_code}`}
                        className="w-full h-full object-cover"
                      />
                    </button>
                    {/* Location Metadata Strip */}
                    <div className="flex flex-col divide-y divide-border rounded-2xl bg-muted/60 px-3 py-1">
                      <div className="flex items-center justify-between gap-2 py-2">
                        <p className="text-[11px] text-muted-foreground">State</p>
                        <p className="text-xs font-semibold text-foreground truncate">{item.state_name}</p>
                      </div>
                      <div className="flex items-center justify-between gap-2 py-2">
                        <p className="text-[11px] text-muted-foreground">LGA</p>
                        <p className="text-xs font-semibold text-foreground truncate">{item.lga_name}</p>
                      </div>
                      <div className="flex items-center justify-between gap-2 py-2">
                        <p className="text-[11px] text-muted-foreground">Ward</p>
                        <p className="text-xs font-semibold text-foreground truncate">{item.ward_name}</p>
                      </div>
                      <div className="flex items-center justify-between gap-2 py-2">
                        <p className="text-[11px] text-muted-foreground">PU</p>
                        <p className="text-xs font-semibold text-foreground truncate">{item.polling_unit_name}</p>
                      </div>
                      <div className="flex items-center justify-between gap-2 py-2">
                        <p className="text-[11px] text-muted-foreground">PU Code</p>
                        <p className="text-xs font-semibold text-foreground tabular-nums truncate">
                          {item.polling_unit_code}
                        </p>
                      </div>
                    </div>
                    {/* Party / Candidate Breakdown */}
                    {mappedScores.length > 0 && (
                      <div className="px-1">
                        <CandidateBreakdownList results={mappedScores} />
                      </div>
                    )}
                  </article>
                );
              })}
            </div>
          )}

          <div ref={sentinelRef} className="py-4 flex justify-center">
            {isFetchingNextPage && (
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            )}
          </div>
        </div>
        <div className="w-full lg:w-[20%] shrink-0">
          SideCard
        </div>
      </div>

      {/* Large EC8A Sheet Preview Modal */}
      <Dialog open={Boolean(previewSheet)} onOpenChange={(open) => !open && setPreviewSheet(null)}>
        <DialogContent className="max-w-4xl w-[95vw] p-4 rounded-2xl bg-card border border-border">
          <DialogHeader>
            <DialogTitle className="text-sm font-semibold">
              {previewSheet?.puName} ({previewSheet?.puCode})
            </DialogTitle>
          </DialogHeader>
          {previewSheet && (
            <div className="w-full flex justify-center bg-muted/40 rounded-xl overflow-hidden">
              <img
                src={previewSheet.imageUrl}
                alt={`Result sheet for PU ${previewSheet.puCode}`}
                className="max-h-[80vh] w-full object-contain"
              />
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}
