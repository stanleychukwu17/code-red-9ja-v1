import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { FilterSelect } from "../OperationalFilterBar";
import { OfficeFilter } from "./OfficeFilter";

// Filters for /results-uploaded
export function ResultsUploadedFilters() {
  const { resultType, setResultType } = useOperationalFilters();

  return (
    <div className="flex flex-wrap items-end gap-3">
      <OfficeFilter />

      <FilterSelect
        label="Result Type"
        value={resultType}
        onValueChange={setResultType}
        placeholder="Select result type"
        options={[
          { value: "ec8a", label: "EC8A - polling units" },
          { value: "ec8b", label: "EC8B - ward collation" },
          { value: "ec8c", label: "EC8C - LGA collation" },
          { value: "ec8d", label: "EC8D - state collation" },
          { value: "ec8e", label: "EC8E - final declaration" },
        ]}
      />
    </div>
  );
}
