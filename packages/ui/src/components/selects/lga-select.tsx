import { useEffect, useState } from "react";
import type { SelectProps } from "../../lib/types";
import { cn } from "../../lib/utils";
import { Button } from "../button";
import { GeneralCommand } from "../command/general-command";
import { DrawerList } from "../command/drawer-list";
import { SelectResponsiveWrapper } from "./select-responsive-wrapper";
import { LoadingSelect } from "./loading-select";
import { useQuery } from "@tanstack/react-query";
import ArrowDownIcon from "../../icons/arrow-down-icon";

export interface Lga {
  id: number;
  name: string;
}

interface LgasResponse {
  success: boolean;
  message: string;
  data: {
    lgas: Lga[];
  };
}

export const SelectLga = ({
  update,
  errorMsg,
  selectedId,
  disabled,
  stateId,
  senatorialDistrictId,
  federalConstituencyId,
  stateConstituencyId,
  className,
  align = "start",
  fetchLGAs,
  showAll,
  size = "select",
  onResolved,
}: SelectProps<Lga, number | string> & {
  stateId?: number;
  senatorialDistrictId?: number;
  federalConstituencyId?: number;
  stateConstituencyId?: number;
  fetchLGAs: (args: {
    data: {
      stateId?: number;
      senatorialDistrictId?: number;
      federalConstituencyId?: number;
      stateConstituencyId?: number;
      limit?: number;
      cursor?: string;
    };
  }) => Promise<any>;
}) => {
  const [open, setOpen] = useState(false);
  const [desktopSearch, setDesktopSearch] = useState("");
  const [mobileSearch, setMobileSearch] = useState("");
  const [selectedItem, setSelectedItem] = useState<Lga | undefined>(undefined);

  const { data, isLoading } = useQuery<LgasResponse>({
    queryKey: ["lgas", stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId],
    queryFn: async () => {
      const res = await fetchLGAs({
        data: { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId },
      });
      if (res && res.success && res.data) return res;
      throw new Error(res?.message || "Failed to fetch LGAs");
    },
    staleTime: Infinity,
    enabled: !!stateId,
  });

  const lgas = data?.data?.lgas || [];

  useEffect(() => {
    if (selectedId) {
      const lga = lgas.find((l) => String(l.id) === String(selectedId));
      if (lga) {
        setSelectedItem(lga);
        onResolved?.(lga);
      }
    } else {
      setSelectedItem(undefined);
    }
  }, [selectedId, lgas]);

  useEffect(() => { if (!open) setMobileSearch(""); }, [open]);

  const handleLgaSelect = (lga: Lga) => {
    setSelectedItem(lga);
    update(lga);
    setOpen(false);
  };

  const handleSelectAll = () => {
    setSelectedItem(undefined);
    update(undefined as any);
    setOpen(false);
  };

  const filteredLgas = lgas.filter((l) => l.name.toLowerCase().includes(desktopSearch.toLowerCase()));
  const mobileFiltered = lgas.filter((l) => l.name.toLowerCase().includes(mobileSearch.toLowerCase()));

  const displayText =
    selectedItem?.name ||
    (isLoading && !selectedItem
      ? "Loading..."
      : showAll
        ? "All LGAs"
        : "Select LGA");
  const hasError = Boolean(errorMsg);
  const currentSelectedId = selectedItem?.id ? `${selectedItem.id}` : selectedId ? `${selectedId}` : undefined;
  const getId = (item: Lga) => `${item.id}`;
  const getName = (item: Lga) => item.name;

  const isSmall = size === "sm" || size === "xs";

  if (lgas.length === 0 && isLoading && !disabled && stateId) {
    return (
      <LoadingSelect
        open={open}
        setOpen={setOpen}
        errorMsg={errorMsg}
        placeholder="Select LGA"
        className={cn(
          isSmall &&
          "h-9 md:h-9 text-[13px] md:text-[13px] px-3 rounded-lg ring-0 md:ring-0 border border-border bg-sidebar-softer text-c-90 shadow-none",
          className,
        )}
        align={align}
      />
    );
  }

  return (
    <SelectResponsiveWrapper
      open={open}
      onOpenChange={setOpen}
      placeholder="Select LGA"
      align={align}
      className={className}
      trigger={
        <Button
          variant="select"
          size={isSmall ? "default" : size}
          className={cn(
            "justify-between w-full gap-2",
            isSmall &&
            "h-9 md:h-9 px-3 md:px-3 text-[13px] md:text-[13px] font-normal rounded-lg md:rounded-lg ring-0 md:ring-0 border border-border bg-sidebar-softer text-c-90 shadow-none hover:shadow-none hover:border-c-60",
            hasError && "border-0.8 border-red",
            className,
          )}
          type="button"
          disabled={disabled || !stateId}
        >
          <p className="whitespace-normal text-left line-clamp-1">{displayText}</p>
          <ArrowDownIcon
            className={cn("ml-auto text-c-80", isSmall ? "size-3.5" : "size-4")}
          />
        </Button>
      }
      desktopContent={
        <GeneralCommand
          data={filteredLgas}
          getId={getId}
          getName={getName}
          handleSelect={handleLgaSelect}
          selectedId={currentSelectedId}
          onSearch={setDesktopSearch}
          showAll={showAll}
          onSelectAll={handleSelectAll}
        />
      }
      mobileContent={
        <DrawerList
          data={mobileFiltered}
          getId={getId}
          getName={getName}
          handleSelect={handleLgaSelect}
          selectedId={currentSelectedId}
          searchValue={mobileSearch}
          onSearch={setMobileSearch}
          showAll={showAll}
          onSelectAll={handleSelectAll}
        />
      }
    />
  );
};
