import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useEffect, useMemo, useState } from "react";
import { Layout, PageHeader, PageSearchLayer, FilterButton } from "@repo/ui/components/custom/AdminLayouts";
import { INECResultGrabberTable, type INECResultGrabberType } from "#/components/Tables";
import { ElectionInstancesFilterDialog, type ElectionFilters } from "#/components/dialogs/ElectionInstancesFilterDialog";
import { INEC_RESULT_GRABBER_TABS } from "./-data";
import { getINECResultGrabbers } from "#/lib/server/inec_grabber";
import { useIntersectionObserver } from "usehooks-ts";
import { useInfiniteQuery } from "@tanstack/react-query";

export const Route = createFileRoute("/_authenticated/inec-result-grabber/")({
  head: () => getPageHeader({ title: "INEC Results" }),
  component: RouteComponent,
});

function RouteComponent() {
  const [isFilterOpen, setIsFilterOpen] = useState(false);
  const [filters, setFilters] = useState<ElectionFilters>({
    election_group_ids: [],
    scopes: [],
    statuses: [],
    state_ids: [],
    office_ids: [],
    date_from: "",
    date_to: "",
  });

  // Count how many filters are currently active for the button badge
  const activeFiltersCount = useMemo(() => {
    let count = 0;
    if (filters.election_group_ids.length > 0) count += filters.election_group_ids.length;
    if (filters.scopes.length > 0) count += filters.scopes.length;
    if (filters.statuses.length > 0) count += filters.statuses.length;
    if (filters.state_ids.length > 0) count += filters.state_ids.length;
    if (filters.office_ids.length > 0) count += filters.office_ids.length;
    if (filters.date_from) count += 1;
    if (filters.date_to) count += 1;
    return count;
  }, [filters]);

  // Load INEC result grabbers page by page
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } = useInfiniteQuery({
    queryKey: ["inec-result-grabbers", filters],
    queryFn: async ({ pageParam }) => {
      const res = await getINECResultGrabbers({
        data: {
          limit: 20,
          cursor: pageParam as string,
          election_group_ids: filters.election_group_ids.length > 0 ? filters.election_group_ids : undefined,
          scopes: filters.scopes.length > 0 ? filters.scopes : undefined,
          statuses: filters.statuses.length > 0 ? filters.statuses : undefined,
          state_ids: filters.state_ids.length > 0 ? filters.state_ids : undefined,
          office_ids: filters.office_ids.length > 0 ? filters.office_ids : undefined,
          date_from: filters.date_from || undefined,
          date_to: filters.date_to || undefined,
        },
      });
      if (res && res.success && res.data) {
        return res;
      }
      throw new Error(res?.message || "Failed to fetch INEC result grabbers");
    },
    initialPageParam: "",
    getNextPageParam: (lastPage) => {
      if (lastPage && lastPage.meta && lastPage.meta.has_more) {
        return lastPage.meta.next_cursor || undefined;
      }
      return undefined;
    },
    staleTime: Infinity,
  });

  // Watch the bottom of the list so we know when to load more
  const { ref: sentinelRef, isIntersecting } = useIntersectionObserver({
    threshold: 0.1,
  });

  // Load the next page when the user scrolls to the bottom
  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Join all loaded pages into one list
  const grabbers: INECResultGrabberType[] = data
    ? data.pages.flatMap((page) => page.data?.inec_result_grabbers ?? [])
    : [];

  return (
    <Layout>
      <PageHeader
        title="INEC Results"
        activeTab="main"
        tabs={INEC_RESULT_GRABBER_TABS}
      />
      <PageSearchLayer
        rightComponent={
          <div className="relative flex items-center">
            <FilterButton onClick={() => setIsFilterOpen(true)} />
            {activeFiltersCount > 0 && (
              <span className="absolute -top-1 -right-1 flex h-4 w-4 items-center justify-center rounded-full bg-[#3BA93B] text-[10px] font-bold text-white pointer-events-none">
                {activeFiltersCount}
              </span>
            )}
          </div>
        }
      />

      {isLoading && grabbers.length === 0 ? (
        <div className="py-12 text-center text-c-50 text-[15px]">
          Loading INEC result grabbers...
        </div>
      ) : grabbers.length === 0 ? (
        <div className="py-12 text-center text-c-50 text-[15px]">
          <p>
            {activeFiltersCount > 0
              ? "No INEC result grabber records match your selected filters."
              : "No INEC result grabber records found."}
          </p>
          {activeFiltersCount > 0 && (
            <button
              onClick={() =>
                setFilters({
                  election_group_ids: [],
                  scopes: [],
                  statuses: [],
                  state_ids: [],
                  office_ids: [],
                  date_from: "",
                  date_to: "",
                })
              }
              className="mt-3 text-[#3BA93B] text-[13px] font-medium hover:underline cursor-pointer"
            >
              Clear filters
            </button>
          )}
        </div>
      ) : (
        <INECResultGrabberTable items={grabbers} />
      )}

      {hasNextPage && (
        <div
          ref={sentinelRef}
          className="py-6 flex items-center justify-center text-c-50 text-[14px]"
        >
          {isFetchingNextPage ? "Loading more result grabbers..." : "Scroll down to load more"}
        </div>
      )}

      {/* Filter modal dialog */}
      <ElectionInstancesFilterDialog
        open={isFilterOpen}
        onClose={() => setIsFilterOpen(false)}
        filters={filters}
        onApply={(newFilters) => setFilters(newFilters)}
      />
    </Layout>
  );
}
