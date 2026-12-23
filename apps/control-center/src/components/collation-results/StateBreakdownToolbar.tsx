import { Search } from "lucide-react";

export type TierPctFilter = "all" | "lte25" | "lte50" | "lte75" | "gte90" | "eq100";
export type StateUploadedFilter = "all" | "uploaded" | "pending";

export type BreakdownFilters = {
  ec8a: TierPctFilter;
  ec8b: TierPctFilter;
  ec8c: TierPctFilter;
  ec8d: StateUploadedFilter;
};

type StateBreakdownToolbarProps = {
  searchState: string;
  onSearchChange: (value: string) => void;
  filters: BreakdownFilters;
  onFilterChange: <K extends keyof BreakdownFilters>(key: K, value: BreakdownFilters[K]) => void;
};

const SELECT_CLASS =
  "bg-sidebar-softer rounded-sm px-3 py-2 text-sm font-medium text-foreground outline-none focus:border-primary cursor-pointer";

const PCT_OPTIONS: { value: TierPctFilter; label: string }[] = [
  { value: "all", label: "All" },
  { value: "lte25", label: "≤ 25%" },
  { value: "lte50", label: "≤ 50%" },
  { value: "lte75", label: "≤ 75%" },
  { value: "gte90", label: "≥ 90%" },
  { value: "eq100", label: "= 100%" },
];

export function StateBreakdownToolbar({
  searchState,
  onSearchChange,
  filters,
  onFilterChange,
}: StateBreakdownToolbarProps) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <h2 className="text-lg font-bold text-foreground">Geopolitical State Breakdown</h2>
        <div className="relative w-full sm:w-72">
          <Search className="size-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            placeholder="Filter states..."
            value={searchState}
            onChange={(e) => onSearchChange(e.target.value)}
            className="w-full bg-background border border-border rounded-xl pl-9 pr-3 py-2 text-sm text-foreground placeholder:text-muted-foreground outline-none focus:border-primary"
          />
        </div>
      </div>

      {/* Percentage filters for EC8A–EC8C and uploaded/pending filter for EC8D */}
      <div className="flex flex-wrap items-center gap-3">
        {(["ec8a", "ec8b", "ec8c"] as const).map((tier) => (
          <label key={tier} className="flex items-center gap-1.5 text-sm text-muted-foreground">
            <span className="font-mono font-semibold uppercase text-foreground">{tier}: </span>
            <select
              value={filters[tier]}
              onChange={(e) => onFilterChange(tier, e.target.value as TierPctFilter)}
              className={SELECT_CLASS}
            >
              {PCT_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </label>
        ))}

        <label className="flex items-center gap-1.5 text-sm text-muted-foreground">
          <span className="font-mono font-semibold uppercase text-foreground">ec8d</span>
          <select
            value={filters.ec8d}
            onChange={(e) => onFilterChange("ec8d", e.target.value as StateUploadedFilter)}
            className={SELECT_CLASS}
          >
            <option value="all">All</option>
            <option value="uploaded">Uploaded</option>
            <option value="pending">Pending</option>
          </select>
        </label>
      </div>
    </div>
  );
}
