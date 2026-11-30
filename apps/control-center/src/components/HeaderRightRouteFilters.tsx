import { useState } from "react";
import { useLocation } from "@tanstack/react-router";
import { FilterSelect } from "./OperationalFilterBar";

// Right-side header filters for /live-field-updates
function LiveFieldUpdatesRightFilters() {
  const [votingStatus, setVotingStatus] = useState("active");
  const [ongoingIssues, setOngoingIssues] = useState("with_issues");
  const [issueType, setIssueType] = useState("all");

  return (
    <div className="flex flex-wrap items-end gap-3">
      <FilterSelect
        label="Voting status"
        value={votingStatus}
        onValueChange={setVotingStatus}
        placeholder="Voting status"
        options={[
          { value: "all", label: "All" },
          { value: "not_started", label: "Not Started" },
          { value: "active", label: "Active" },
          { value: "suspended", label: "Suspended" },
          { value: "disrupted", label: "Disrupted" },
          { value: "concluded", label: "Concluded" },
          { value: "counting_sorting", label: "Counting & Sorting" },
          { value: "results_declared", label: "Results Declared" },
        ]}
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

      <FilterSelect
        label="Type of issues:"
        value={issueType}
        onValueChange={setIssueType}
        placeholder="Type of issues"
        options={[
          { value: "all", label: "All types" },
          { value: "violence", label: "Security & Violence" },
          { value: "technical", label: "Technical & BVAS" },
          { value: "logistics", label: "Logistics & Materials" },
          { value: "malpractice", label: "Electoral Malpractice" },
        ]}
      />
    </div>
  );
}

// Right-side header filters for /incidents
function IncidentsRightFilters() {
  const [status, setStatus] = useState("all");
  const [calibre, setCalibre] = useState("all");
  const [issueType, setIssueType] = useState("thugs");

  return (
    <div className="flex flex-wrap items-end gap-3">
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

      <FilterSelect
        label="type of issues"
        value={issueType}
        onValueChange={setIssueType}
        placeholder="Type of issues"
        options={[
          { value: "all", label: "All types" },
          { value: "thugs", label: "Thugs attacking" },
          { value: "snatching", label: "Ballot box snatching" },
          { value: "violence", label: "Violence & fighting" },
          { value: "bvas", label: "BVAS malfunction" },
          { value: "other", label: "Other" },
        ]}
      />
    </div>
  );
}

/**
 * Renders right-side route-specific filter dropdowns in the control-center header
 * based on the active pathname.
 */
export function HeaderRightRouteFilters() {
  const { pathname } = useLocation();

  if (pathname.endsWith("/live-field-updates")) {
    return <LiveFieldUpdatesRightFilters />;
  }

  if (pathname.endsWith("/incidents")) {
    return <IncidentsRightFilters />;
  }

  return null;
}
