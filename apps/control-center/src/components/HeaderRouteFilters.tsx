import { useState } from "react";
import { useLocation } from "@tanstack/react-router";
import { FilterSelect } from "./OperationalFilterBar";

// Filter for /live-field-updates
function LiveFieldUpdatesFilter() {
  const [reportType, setReportType] = useState("lga_supervisor");

  return (
    <FilterSelect
      label="Report type:"
      value={reportType}
      onValueChange={setReportType}
      placeholder="Select report type"
      options={[
        { value: "polling_agent", label: "Polling unit updates" },
        { value: "ward_supervisor", label: "Ward supervisor updates" },
        { value: "lga_supervisor", label: "Lga supervisor updates" },
        { value: "state_supervisor", label: "State supervisor updates" },
      ]}
    />
  );
}

// Filter for /incidents
function IncidentsFilter() {
  const [issueArea, setIssueArea] = useState("polling_unit");

  return (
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
  );
}

// Filter for /results-uploaded
function ResultsUploadedFilter() {
  const [resultType, setResultType] = useState("ec8a");

  return (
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
  );
}

/**
 * Renders route-specific filter dropdowns in the control-center header
 * based on the active pathname.
 */
export function HeaderRouteFilters() {
  const { pathname } = useLocation();

  if (pathname.endsWith("/live-field-updates")) {
    return <LiveFieldUpdatesFilter />;
  }

  if (pathname.endsWith("/incidents")) {
    return <IncidentsFilter />;
  }

  if (pathname.endsWith("/results-uploaded")) {
    return <ResultsUploadedFilter />;
  }

  return null;
}
