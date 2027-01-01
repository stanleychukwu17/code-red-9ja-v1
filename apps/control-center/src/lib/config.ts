// lib/config.ts
export const IP_SERVICE_URL = import.meta.env.VITE_IP_SERVICE_URL;
export const APP_NAME = import.meta.env.VITE_APP_NAME || "Free9ja Control Center";
export const FRONTEND_APP = "control-center";
const API_BASE = import.meta.env.VITE_API_URL;

// ============================================================================
// App URLs
// ============================================================================
export const APP_URL = {
  auth: {
    login: "/auth/login",
    logout: "/auth/logout",
  },
  parties: "/parties",

  controlCenter: {
    home: (party: string) => `/${party}/home`,
    discrepancies: (party: string) => `/${party}/discrepancies`,
    agentTelemetry: (party: string) => `/${party}/agent-telemetry`,
    incidents: (party: string) => `/${party}/incidents`,
    resultsUploaded: (party: string) => `/${party}/results-uploaded`,
    collationResults: (party: string) => `/${party}/collation-results`,
    resultAnalysis: (party: string) => `/${party}/result-analysis`,
    liveFieldUpdates: (party: string) => `/${party}/live-field-updates`,
    liveFieldUpdatesFeed: (party: string) => `/${party}/live-field-updates/feed`,
    resultFigures: (party: string) => `/${party}/result-figures`,
  },
} as const;



// ============================================================================
// API URLs
// ============================================================================
const api = `${API_BASE}/api/v1`;

const withQuery = (
  base: string,
  query?: string | URLSearchParams,
) => {
  if (!query) return base;
  const qs = typeof query === "string" ? query.replace(/^\?/, "") : query.toString();
  return qs ? `${base}?${qs}` : base;
};

export const API_URL = {
  auth: {
    refresh: `${api}/auth/refresh`,
    logout: `${api}/auth/logout`,
    partyLogin: `${api}/auth/partyapp/login`,
  },
  getAllCountries: `${api}/countries`,
  getStates: (countryId: number, limit?: number, cursor?: string | number) => {
    const params = new URLSearchParams();
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    const qs = params.toString();
    return `${api}/countries/${countryId}/states${qs ? `?${qs}` : ""}`;
  },
  getLGAs: (query?: string | URLSearchParams) => withQuery(`${api}/lgas`, query),
  getWards: (query?: string | URLSearchParams) => withQuery(`${api}/wards`, query),
  parties: `${api}/parties`,
  publicParties: `${api}/parties/public`,
  electionGroups: (query?: string | URLSearchParams) => withQuery(`${api}/election-groups`, query),
  electionGroupElections: (groupId: string | number) => `${api}/election-groups/${groupId}/elections`,
  elections: (query?: string | URLSearchParams) => withQuery(`${api}/elections`, query),
  pollingUnits: (query?: string | URLSearchParams) => withQuery(`${api}/polling-units`, query),
  getSenatorialDistricts: (query?: string | URLSearchParams) => withQuery(`${api}/senatorial-districts`, query),
  getFederalConstituencies: (query?: string | URLSearchParams) => withQuery(`${api}/federal-constituencies`, query),
  getStateConstituencies: (query?: string | URLSearchParams) => withQuery(`${api}/state-constituencies`, query),
  pollingUnitUpdates: (query?: string | URLSearchParams) => withQuery(`${api}/polling-unit-updates`, query),
  pollingUnitUpdatesNewsLead: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/polling-unit-updates/news-lead`, query),
  pollingUnitUpdatesFeed: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/polling-unit-updates/feed`, query),
  controlCenterIncidents: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/incidents`, query),
  resultsUploadedList: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded`, query),
  resultsUploadedSummary: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/summary`, query),
  resultsUploadedFlaggedSummary: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/flagged-summary`, query),
  collationResultsSummary: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results/summary`, query),
  collationStateBreakdown: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results/state-breakdown`, query),
  collationResultsList: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results`, query),
  collationRollupComparison: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results/rollup-comparison`, query),
  collationAreasNotUploaded: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results/not-uploaded`, query),
  collationSupervisors: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/collation-results/supervisors`, query),
  resultsUploadedPartyTotals: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/party-totals`, query),
  resultFiguresOverview: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/result-figures/overview`, query),
  resultsUploadedInec: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/inec`, query),
  resultsUploadedInecNotUploaded: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/inec-not-uploaded`, query),
  resultsUploadedAgentsNotUploaded: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/agents-not-uploaded`, query),
  resultsUploadedPUDetails: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/results-uploaded/pu-details`, query),
  controlCenterPUAgents: (partyId: number | string, query?: string | URLSearchParams) => withQuery(`${api}/control-center/parties/${partyId}/polling-units/agents`, query),
  // the below is from electoral-race in the partyAdmin app
  // electionResultsStates: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/states`, query),
  // electionResultsSenatorialDistricts: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/senatorial-districts`, query),
  // electionResultsFederalConstituencies: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/federal-constituencies`, query),
  // electionResultsStateConstituencies: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/state-constituencies`, query),
  // electionResultsLGAs: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/lgas`, query),
  // electionResultsWards: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/wards`, query),
  // electionResultsPollingUnits: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/polling-units`, query),
  // electionResultsScoped: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results`, query),
  electionResultsBreakdown: (query?: string | URLSearchParams) => withQuery(`${api}/elections/results/breakdown`, query),
  electionOperationsBreakdown: (query?: string | URLSearchParams) => withQuery(`${api}/elections/operations/breakdown`, query),
  // agentCoverageBreakdown: (query?: string | URLSearchParams) => withQuery(`${api}/elections/agent-coverage/breakdown`, query),
  // agentPerformance: (query?: string | URLSearchParams) => withQuery(`${api}/agent-performance`, query),
  userPreferences: `${api}/user_preferences`,
};


// ============================================================================
// Query keys
// ============================================================================

// How long fetched data stays fresh across control-center (5 minutes).
export const RESULTS_STALE_TIME_MS = 5 * 60 * 1000;
// How often control-center queries auto-refresh (2 minutes).
export const RESULTS_REFETCH_INTERVAL_MS = 2 * 60 * 1000;

export const QUERY_KEYS = {
  auth: {
    session: ["authSession"],
  },
  resultsUploaded: {
    summary: ["results-uploaded-summary"],
    flaggedSummary: ["results-uploaded-flagged-summary"],
    finalResults: ["final-uploaded-results"],
    inecResults: ["inec-uploaded-results"],
    agentsNotUploaded: ["agents-not-uploaded-polling-units"],
    inecNotUploaded: ["inec-not-uploaded-polling-units"],
    partyTotals: ["results-uploaded-party-totals"],
  },
  resultFigures: {
    overview: ["result-figures-overview"],
  },
  collationResults: {
    summary: ["collation-results-summary"],
    stateBreakdown: ["collation-state-breakdown"],
    list: ["collation-results-list"],
    rollupComparison: ["collation-rollup-comparison"],
    areasNotUploaded: ["collation-areas-not-uploaded"],
  },
} as const;

// Links to external websites
export const EXTERNAL_URLS = {
  // Build the INEC iReV page link for polling units in a ward
  irevWardPUs: (inecElectionId?: string, inecLgaId?: string, inecWardId?: string) =>
    inecElectionId && inecLgaId && inecWardId
      ? `https://www.inecelectionresults.ng/elections/${inecElectionId}/context/pus/lga/${inecLgaId}/ward/${inecWardId}`
      : null,
};

