import { useEffect, useState } from "react";
import type { SelectProps } from "../../lib/types";
import { GeneralCommand } from "../command/general-command";
import { DrawerList } from "../command/drawer-list";
import { SelectResponsiveWrapper } from "./select-responsive-wrapper";
import { useInfiniteQuery } from "@tanstack/react-query";
import ArrowDownIcon from "../../icons/arrow-down-icon";
import { cn } from "../../lib/utils";
import { Button } from "../button";
import { LoadingSelect } from "./loading-select";

export interface ElectionGroup {
  id: number;
  name: string;
  election_date?: string;
}

interface ElectionGroupsResponse {
  success: boolean;
  message: string;
  data: {
    election_groups: ElectionGroup[];
  };
  meta: {
    next_cursor: string;
    has_more: boolean;
  };
}

const formatDate = (dateStr?: string) => {
  if (!dateStr) return "";
  const date = new Date(dateStr);
  return date.toLocaleDateString("en-US", { month: "short", day: "numeric" });
};

export const SelectElectionGroup = ({
  update,
  errorMsg,
  selectedId,
  disabled,
  partyId,
  className,
  align = "start",
  size = "select",
  fetchElectionGroups,
}: SelectProps<ElectionGroup, number> & {
  partyId?: number;
  fetchElectionGroups: (args: {
    data: { partyId?: number; limit?: number; cursor?: string };
  }) => Promise<any>;
}) => {
  const [open, setOpen] = useState(false);

  const [desktopSearch, setDesktopSearch] = useState("");
  const [mobileSearch, setMobileSearch] = useState("");

  const [selectedItem, setSelectedItem] = useState<ElectionGroup | undefined>(undefined);

  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading } =
    useInfiniteQuery<ElectionGroupsResponse>({
      queryKey: ["election-groups-select", partyId],
      queryFn: async ({ pageParam }) => {
        const res = await fetchElectionGroups({
          data: { partyId, limit: 50, cursor: pageParam as string },
        });
        if (res && res.success && res.data) return res;
        throw new Error(res?.message || "Failed to fetch election groups");
      },
      initialPageParam: "",
      getNextPageParam: (lastPage) => {
        if (lastPage && lastPage.meta && lastPage.meta.has_more)
          return lastPage.meta.next_cursor || "";
        return undefined;
      },
      staleTime: Infinity,
      refetchOnWindowFocus: false,
    });

  const electionGroups = data
    ? data.pages.flatMap((page) => page.data?.election_groups || [])
    : [];

  useEffect(() => {
    if (selectedId && hasNextPage && !isFetchingNextPage && !isLoading) {
      const found = electionGroups.some((eg) => String(eg.id) === String(selectedId));
      if (!found) fetchNextPage();
    }
  }, [selectedId, electionGroups, hasNextPage, isFetchingNextPage, isLoading, fetchNextPage]);

  useEffect(() => {
    if (selectedId) {
      const eg = electionGroups.find((eg) => String(eg.id) === String(selectedId));
      if (eg) setSelectedItem(eg);
    } else {
      setSelectedItem(undefined);
    }
  }, [selectedId, electionGroups]);

  useEffect(() => {
    if (!open) {
      setMobileSearch("");
    }
  }, [open]);

  const handleSelect = (eg: ElectionGroup) => {
    setSelectedItem(eg);
    update(eg);
    setOpen(false);
  };

  const getStatus = (): "CanLoadMore" | "LoadingMore" | "LoadingFirstPage" | "Exhausted" => {
    if (isLoading && electionGroups.length === 0) return "LoadingFirstPage";
    if (isFetchingNextPage) return "LoadingMore";
    return hasNextPage ? "CanLoadMore" : "Exhausted";
  };

  const handleLoadMore = () => {
    if (hasNextPage && !isFetchingNextPage) fetchNextPage();
  };

  const desktopFiltered = electionGroups.filter((eg) =>
    eg.name.toLowerCase().includes(desktopSearch.toLowerCase()),
  );
  const mobileFiltered = electionGroups.filter((eg) =>
    eg.name.toLowerCase().includes(mobileSearch.toLowerCase()),
  );

  const currentSelectedId = selectedItem?.id
    ? `${selectedItem.id}`
    : selectedId
      ? `${selectedId}`
      : undefined;

  const getId = (item: ElectionGroup) => `${item.id}`;
  const getName = (item: ElectionGroup) => item.name;
  const getExtra = (item: ElectionGroup) => formatDate(item.election_date);

  if (electionGroups.length === 0 && isLoading && !disabled) {
    return (
      <LoadingSelect
        open={open}
        setOpen={setOpen}
        errorMsg={errorMsg}
        placeholder="Election Group"
        className={className}
        align={align}
      />
    );
  }

  const desktopContent = (
    <GeneralCommand
      data={desktopFiltered}
      getId={getId}
      getName={getName}
      getExtra={getExtra}
      handleSelect={handleSelect}
      selectedId={currentSelectedId}
      status={getStatus()}
      loadMore={handleLoadMore}
      onSearch={setDesktopSearch}
    />
  );

  const mobileContent = (
    <DrawerList
      data={mobileFiltered}
      getId={getId}
      getName={getName}
      getExtra={getExtra}
      handleSelect={handleSelect}
      selectedId={currentSelectedId}
      status={getStatus()}
      searchValue={mobileSearch}
      onSearch={setMobileSearch}
    />
  );

  return (
    <SelectResponsiveWrapper
      open={open}
      onOpenChange={setOpen}
      placeholder="Select Election Group"
      align={align}
      className={className}
      trigger={
        <Button
          variant="select"
          size={size}
          className={cn(
            "justify-between w-full gap-2",
            errorMsg && "border-0.8 border-red",
            className,
          )}
          type="button"
          disabled={disabled}
        >
          <p className="whitespace-normal text-left line-clamp-1">
            {selectedItem ? selectedItem.name : "Select Election Group"}
          </p>
          <ArrowDownIcon className="ml-auto text-c-80 shrink-0" />
        </Button>
      }
      desktopContent={desktopContent}
      mobileContent={mobileContent}
    />
  );
};
