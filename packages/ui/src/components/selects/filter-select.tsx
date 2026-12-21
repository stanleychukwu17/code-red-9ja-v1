import { useEffect, useState } from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "../../lib/utils";
import { Button } from "../button";
import { GeneralCommand } from "../command/general-command";
import { DrawerList } from "../command/drawer-list";
import { SelectResponsiveWrapper } from "./select-responsive-wrapper";

export const FILTER_TRIGGER_CLASS =
  "h-8.5 w-full min-w-35 max-w-48 truncate rounded-lg border-none bg-sidebar-softer text-c-90 text-xs font-normal pl-3 pr-8 shadow-none appearance-none outline-none cursor-pointer disabled:opacity-50";

export const FILTER_LABEL_CLASS =
  "text-[11px] ml-1.5 sm:text-xs font-semibold text-foreground/80 block";

export type FilterSelectOption = {
  value: string;
  label: string;
};

export type FilterSelectProps = {
  label: string;
  value: string;
  onValueChange: (val: string) => void;
  placeholder?: string;
  options: FilterSelectOption[];
  disabled?: boolean;
  searchable?: boolean;
  className?: string;
  labelClassName?: string;
  contentClassName?: string;
};

// Native <select> by default; set `searchable` for a responsive popover/drawer with search.
export function FilterSelect({
  label,
  value,
  onValueChange,
  placeholder,
  options,
  disabled,
  searchable = false,
  className,
  labelClassName,
  contentClassName,
}: FilterSelectProps) {
  const [open, setOpen] = useState(false);
  const [desktopSearch, setDesktopSearch] = useState("");
  const [mobileSearch, setMobileSearch] = useState("");

  useEffect(() => {
    if (!open) {
      setDesktopSearch("");
      setMobileSearch("");
    }
  }, [open]);

  if (!searchable) {
    return (
      <div className="space-y-1">
        <span className={cn(FILTER_LABEL_CLASS, labelClassName)}>{label}</span>
        <div className="relative flex items-center">
          <select
            value={value}
            onChange={(e) => onValueChange(e.target.value)}
            disabled={disabled}
            className={cn(FILTER_TRIGGER_CLASS, className)}
          >
            {placeholder && !value && (
              <option value="" disabled>
                {placeholder}
              </option>
            )}
            {options.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
          <ChevronDown className="pointer-events-none absolute right-3 size-3.5 text-c-80" />
        </div>
      </div>
    );
  }

  const selected = options.find((opt) => opt.value === value);
  const displayText = selected?.label || placeholder || "Select option";
  const filterBy = (q: string) => {
    const query = q.toLowerCase();
    return query ? options.filter((opt) => opt.label.toLowerCase().includes(query)) : options;
  };
  const handleSelect = (opt: FilterSelectOption) => {
    onValueChange(opt.value);
    setOpen(false);
  };

  return (
    <div className="space-y-1">
      <span className={cn(FILTER_LABEL_CLASS, labelClassName)}>{label}</span>
      <SelectResponsiveWrapper
        open={open}
        onOpenChange={setOpen}
        placeholder={placeholder || label}
        contentClassName={contentClassName}
        trigger={
          <Button
            type="button"
            variant="ghost"
            disabled={disabled}
            className={cn(
              FILTER_TRIGGER_CLASS,
              "relative flex items-center justify-between pr-8 text-left hover:bg-hover-10",
              className
            )}
          >
            <span className="truncate">{displayText}</span>
            <ChevronDown className="pointer-events-none absolute right-3 size-3.5 text-c-80" />
          </Button>
        }
        desktopContent={
          <GeneralCommand
            data={filterBy(desktopSearch)}
            getId={(opt) => opt.value}
            getName={(opt) => opt.label}
            handleSelect={handleSelect}
            selectedId={value || undefined}
            onSearch={setDesktopSearch}
          />
        }
        mobileContent={
          <DrawerList
            data={filterBy(mobileSearch)}
            getId={(opt) => opt.value}
            getName={(opt) => opt.label}
            handleSelect={handleSelect}
            selectedId={value || undefined}
            searchValue={mobileSearch}
            onSearch={setMobileSearch}
          />
        }
      />
    </div>
  );
}
