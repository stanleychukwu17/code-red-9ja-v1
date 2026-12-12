/**
 * @file Live Field Updates Timeline Feed
 * @description Chronological feed view of field agent updates, reports, and media.
 */

import { useEffect, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Loader2, X } from "lucide-react";
import { useIntersectionObserver } from "usehooks-ts";
import { FeedHighlightsColumn, type FeedUpdateItem } from "#/components/live-field-updates/FeedHighlightsColumn";
import { FeedParticipantsSidebar } from "#/components/live-field-updates/FeedParticipantsSidebar";
import { FeedTimelineCard } from "#/components/live-field-updates/FeedTimelineCard";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getPollingUnitUpdatesFeed } from "#/lib/server/polling-unit-updates";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates/feed")({
  head: () => getPageHeader({
    title: "Live Field Updates",
  }),
  component: LiveFieldUpdatesFeedPage,
});

function LiveFieldUpdatesFeedPage() {
  const [selectedUserId, setSelectedUserId] = useState<number | undefined>(undefined);
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const {
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  } = useOperationalFilters();

  const filters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
    userId: selectedUserId,
  };

  const fetchFeed = useServerFn(getPollingUnitUpdatesFeed);

  const { data, isLoading, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ["live-field-updates-feed", filters],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }) => fetchFeed({
      data: {
        ...filters,
        partyId: party?.id as number,
        cursor: pageParam,
        limit: 20,
      },
    }),
    getNextPageParam: (lastPage: any) =>
      lastPage?.data?.has_more ? lastPage?.data?.next_cursor : undefined,
    enabled: Boolean(party?.id && selectedGroup?.id),
    staleTime: 60 * 1000,
  });

  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  const updates: FeedUpdateItem[] = data?.pages.flatMap((page: any) => page?.data?.updates ?? []) ?? [];

  if (!selectedGroup?.id) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        Please select an election group from the filter bar above to view live field updates.
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 lg:grid-cols-[240px_minmax(0,1fr)_240px] gap-6 items-start">
      {/* Left: Story-style Highlights */}
      <div className="lg:sticky lg:top-6">
        <FeedHighlightsColumn updates={updates} />
      </div>

      {/* Center: Chronological Timeline */}
      <div className="min-w-0 lg:border-x lg:border-border/70 lg:px-8">
        {selectedUserId && (
          <div className="mb-4 flex items-center justify-between rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs">
            <span className="text-muted-foreground">Filtering feed by selected participant</span>
            <button
              type="button"
              onClick={() => setSelectedUserId(undefined)}
              className="inline-flex items-center gap-1 font-semibold text-foreground hover:underline cursor-pointer"
            >
              <X className="size-3.5" />
              Clear
            </button>
          </div>
        )}

        {isLoading ? (
          <div className="py-16 flex justify-center">
            <Loader2 className="size-6 animate-spin text-muted-foreground" />
          </div>
        ) : updates.length === 0 ? (
          <div className="rounded-xl border border-border bg-card p-8 text-center text-sm text-muted-foreground">
            No field updates found for the selected filters.
          </div>
        ) : (
          <div>
            {updates.map((update, index) => (
              <FeedTimelineCard
                key={update.id}
                update={update}
                isLast={index === updates.length - 1 && !hasNextPage}
              />
            ))}
          </div>
        )}

        <div ref={sentinelRef} className="py-4 flex justify-center">
          {isFetchingNextPage && (
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          )}
        </div>
      </div>

      {/* Right: Agents & Supervisors */}
      <div className="lg:sticky lg:top-6">
        <FeedParticipantsSidebar
          updates={updates}
          selectedUserId={selectedUserId}
          onSelectUser={setSelectedUserId}
        />
      </div>
    </div>
  );
}
