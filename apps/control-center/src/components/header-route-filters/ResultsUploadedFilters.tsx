import { OfficeFilter } from "./OfficeFilter";

// Filters for /results-uploaded
export function ResultsUploadedFilters() {
  return (
    <div className="flex flex-wrap items-end gap-3">
      <OfficeFilter />
    </div>
  );
}
