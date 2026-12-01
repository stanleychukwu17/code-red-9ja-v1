import { useState } from "react";
import { STATIC_STATUS_CATEGORIES } from "@repo/ui/lib/update-options";
import { FilterSelect } from "../OperationalFilterBar";
import { IssuesMultiSelectFilter } from "./IssuesMultiSelectFilter";

const VOTING_STATUS_OPTIONS = [
  { value: "all", label: "All" },
  ...STATIC_STATUS_CATEGORIES.map((c) => ({ value: c.slug, label: c.name })),
];

// Filters for /live-field-updates
export function LiveFieldUpdatesFilters() {
  const [reportType, setReportType] = useState("all");
  const [votingStatus, setVotingStatus] = useState("active");
  const [ongoingIssues, setOngoingIssues] = useState("with_issues");
  const [selectedIssueOptionIds, setSelectedIssueOptionIds] = useState<number[]>([]);

  return (
    <div className="flex flex-wrap items-end gap-3">
      <FilterSelect
        label="Report type:"
        value={reportType}
        onValueChange={setReportType}
        placeholder="Select report type"
        options={[
          { value: "all", label: "All updates" },
          { value: "polling_agent", label: "Polling unit updates" },
          { value: "ward_supervisor", label: "Ward supervisor updates" },
          { value: "lga_supervisor", label: "Lga supervisor updates" },
          { value: "state_supervisor", label: "State supervisor updates" },
        ]}
      />

      <FilterSelect
        label="Voting status"
        value={votingStatus}
        onValueChange={setVotingStatus}
        placeholder="Voting status"
        options={VOTING_STATUS_OPTIONS}
      />

      <FilterSelect
        label="On going issues:"
        value={ongoingIssues}
        onValueChange={setOngoingIssues}
        placeholder="On going issues"
        options={[
          { value: "all", label: "All" },
          { value: "with_issues", label: "Yes - with issues" },
          { value: "no_issues", label: "No issues" },
        ]}
      />

      <IssuesMultiSelectFilter
        selectedIssueOptionIds={selectedIssueOptionIds}
        onChange={setSelectedIssueOptionIds}
      />
    </div>
  );
}
