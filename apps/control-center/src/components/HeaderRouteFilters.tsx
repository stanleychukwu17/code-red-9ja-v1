import { useLocation } from "@tanstack/react-router";
import { LiveFieldUpdatesFilters } from "./header-route-filters/LiveFieldUpdatesFilters";
import { IncidentsFilters } from "./header-route-filters/IncidentsFilters";
import { ResultsUploadedFilters } from "./header-route-filters/ResultsUploadedFilters";

/**
 * Renders route-specific filter controls in the control-center header
 * based on the active pathname.
 */
export function HeaderRouteFilters() {
  const { pathname } = useLocation();

  if (pathname.includes("/live-field-updates")) {
    return <LiveFieldUpdatesFilters />;
  }

  if (pathname.endsWith("/incidents")) {
    return <IncidentsFilters />;
  }

  if (
    pathname.includes("/results-uploaded") ||
    pathname.includes("/result-analysis") ||
    pathname.includes("/result-figures") ||
    pathname.includes("/collation-results")
  ) {
    return <ResultsUploadedFilters />;
  }

  return null;
}
