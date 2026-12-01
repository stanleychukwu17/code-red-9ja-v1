import { useState } from "react";
import { FilterSelect } from "../OperationalFilterBar";
import { IssuesMultiSelectFilter } from "./IssuesMultiSelectFilter";

// Filters for /incidents
export function IncidentsFilters() {
  const [issueArea, setIssueArea] = useState("polling_unit");
  const [status, setStatus] = useState("all");
  const [calibre, setCalibre] = useState("all");
  const [selectedIssueOptionIds, setSelectedIssueOptionIds] = useState<number[]>([]);

  return (
    <div className="flex flex-wrap items-end gap-3">
      <FilterSelect
        label="Area of issues"
        value={issueArea}
        onValueChange={setIssueArea}
        placeholder="Select area of issues"
        options={[
          { value: "polling_unit", label: "polling unit issues" },
          { value: "ward", label: "Ward issues" },
          { value: "lga", label: "LGA issues" },
          { value: "state", label: "State issues" },
        ]}
      />

      <FilterSelect
        label="Status"
        value={status}
        onValueChange={setStatus}
        placeholder="Status"
        options={[
          { value: "all", label: "All issues" },
          { value: "open", label: "Open" },
          { value: "in_review", label: "In Review" },
          { value: "resolved", label: "Resolved" },
          { value: "dismissed", label: "Dismissed" },
        ]}
      />

      <FilterSelect
        label="Calibre"
        value={calibre}
        onValueChange={setCalibre}
        placeholder="Calibre"
        options={[
          { value: "all", label: "All caliber" },
          { value: "critical", label: "Critical" },
          { value: "high", label: "High" },
          { value: "medium", label: "Medium" },
          { value: "low", label: "Low" },
        ]}
      />

      <IssuesMultiSelectFilter
        selectedIssueOptionIds={selectedIssueOptionIds}
        onChange={setSelectedIssueOptionIds}
      />
    </div>
  );
}
