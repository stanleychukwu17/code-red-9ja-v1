// lib/config.ts
export const IP_SERVICE_URL = import.meta.env.VITE_IP_SERVICE_URL;
export const APP_NAME = import.meta.env.VITE_APP_NAME;
export const FRONTEND_APP = "admin";
export const WEB_DNS = import.meta.env.VITE_WEB_URL;
const API_BASE = import.meta.env.VITE_API_URL;

export const APP_URL = {
  auth: {
    signup: "/auth/signup",
    login: "/auth/login",
    logout: "/auth/logout",
    securityQuestions: "/auth/security-questions",
    onboarding: "/auth/onboarding",
    forgotPassword: "/auth/forgot-password",
  },
  homePage: "/",
  home: "/home",
  elections: {
    root: "/elections",
    groups: "/elections",
    instances: "/elections/instances",
    offices: "/elections/offices",
    explanation: "/elections/explanation",
  },
  bodies: "/bodies/states",
  users: {
    admins: "/users/admin",
  },
  parties: "/parties",
  applications: "/applications",
  agentPayments: {
    root: "/agent-payments",
    overview: "/agent-payments",
    electionPay: "/agent-payments/election-pay",
    referralPay: "/agent-payments/referral-pay",
  },
  marketing: "/marketing",
  assets: "/assets",
  simulation: "/simulation",
  notifications: "/notifications",
  logs: "/logs",
  inecResultGrabber: {
    main: "/inec-result-grabber",
    logs: "/inec-result-grabber/logs",
  },
  inecEEc8a: "/inec-e-ec8a",
  settings: {
    general: "/settings",
    partyadmin: "/settings/partyadmin",
  },
};

const web = `${WEB_DNS}`;
export const WEB_URL = {
  users: {
    profile: (username: string) => `${web}/profile/${username}`,
  },
  parties: {
    profile: (shortName: string, id: number) =>
      `${web}/party/${shortName}/${id}/home`,
  },
};

const api = `${API_BASE}/api/v1`;

// Add query params to a URL, skipping empty values.
const withQueryParams = (
  base: string,
  query?: Record<string, string | number | boolean | undefined>,
) => {
  if (!query) return base;
  const params = new URLSearchParams();
  for (const [key, val] of Object.entries(query)) {
    if (val !== undefined && val !== "") {
      params.append(key, String(val));
    }
  }
  const qs = params.toString();
  return qs ? `${base}?${qs}` : base;
};

export const API_URL = {
  health: `${API_BASE}/health`,
  auth: {
    login: `${api}/auth/login`,
    adminLogin: `${api}/auth/admin/login`,
    refresh: `${api}/auth/refresh`,
    logout: `${api}/auth/logout`,
    registerCandidate: `${api}/auth/register-candidate`,
    superadmin: `${api}/auth/superadmin`,
    updateRoles: `${api}/auth/roles/update`,
  },
  getAllCountries: `${api}/countries`,
  getStates: (
    countryId: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/countries/${countryId}/states`, {
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getCities: (stateId: number) => `${api}/states/${stateId}/cities`,
  getSenatorialDistricts: (
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/senatorial-districts`, {
      state_id: stateId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getFederalConstituencies: (
    stateId?: number,
    senatorialDistrictId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/federal-constituencies`, {
      state_id: stateId || undefined,
      senatorial_district_id: senatorialDistrictId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getStateConstituencies: (
    stateId?: number,
    federalConstituencyId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/state-constituencies`, {
      state_id: stateId || undefined,
      federal_constituency_id: federalConstituencyId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getLGAs: (
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/lgas`, {
      state_id: stateId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getWards: (
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/wards`, {
      lga_id: localGovernmentId || undefined,
      state_id: stateId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getWardsPaginated: (
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/wards/paginated`, {
      lga_id: localGovernmentId || undefined,
      state_id: stateId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  getPollingUnits: (
    wardId?: number,
    localGovernmentId?: number,
  ) =>
    withQueryParams(`${api}/polling-units`, {
      ward_id: wardId || undefined,
      lga_id: localGovernmentId || undefined,
    }),
  getPollingUnitsPaginated: (
    wardId?: number,
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) =>
    withQueryParams(`${api}/polling-units/paginated`, {
      ward_id: wardId || undefined,
      lga_id: localGovernmentId || undefined,
      state_id: stateId || undefined,
      limit: limit || undefined,
      cursor: cursor || undefined,
      search,
    }),
  lgas: `${api}/lgas`,
  lgaById: (id: string | number) => `${api}/lgas/${id}`,
  parties: `${api}/parties`,
  partyById: (id: string | number) => `${api}/parties/${id}`,
  partyAgentTargets: (id: string | number) =>
    `${api}/parties/${id}/agent-targets`,
  partyMarketingCampaigns: (id: string | number) =>
    `${api}/parties/${id}/agent-marketing-campaigns`,
  adminPartyMarketingCampaigns: (args?: {
    partyId?: number;
    electionGroupId?: number;
    status?: string;
    limit?: number;
    cursor?: number;
  }) =>
    withQueryParams(`${api}/admin/agent-marketing-campaigns`, {
      party_id: args?.partyId || undefined,
      election_group_id: args?.electionGroupId || undefined,
      status: args?.status,
      limit: args?.limit || undefined,
      cursor: args?.cursor || undefined,
    }),
  adminPartyMarketingCampaignStatus: (id: number | string) =>
    `${api}/admin/agent-marketing-campaigns/${id}/status`,
  adminPartyMarketingCampaignDelete: (id: number | string) =>
    `${api}/admin/agent-marketing-campaigns/${id}`,
  managePartyVerify: (id: string | number) =>
    `${api}/admin/parties/${id}/verify`,
  uploadUrl: `${api}/files/upload-url`,
  confirmUpload: (id: string | number) => `${api}/files/${id}/confirm`,
  deleteFile: (id: string | number) => `${api}/files/${id}`,
  offices: `${api}/offices`,
  officeById: (id: string | number) => `${api}/offices/${id}`,
  states: `${api}/states`,
  stateById: (id: string | number) => `${api}/states/${id}`,
  senatorialDistricts: `${api}/senatorial-districts`,
  senatorialDistrictById: (id: string | number) =>
    `${api}/senatorial-districts/${id}`,
  federalConstituencies: `${api}/federal-constituencies`,
  federalConstituencyById: (id: string | number) =>
    `${api}/federal-constituencies/${id}`,
  stateAssemblyConstituencies: `${api}/state-assembly-constituencies`,
  stateAssemblyConstituencyById: (id: string | number) =>
    `${api}/state-assembly-constituencies/${id}`,
  wards: `${api}/wards`,
  wardById: (id: string | number) => `${api}/wards/${id}`,
  pollingUnits: `${api}/polling-units`,
  pollingUnitById: (id: string | number) => `${api}/polling-units/${id}`,
  electionGroups: `${api}/election-groups`,
  electionGroupById: (id: string | number) => `${api}/election-groups/${id}`,
  electionGroupElections: (id: string | number) => `${api}/election-groups/${id}/elections`,
  elections: `${api}/elections`,
  electionById: (id: string | number) => `${api}/elections/${id}`,
  electionCandidates: (id: string | number) =>
    `${api}/elections/${id}/candidates`,
  electionsNationwide: `${api}/elections/nationwide`,
  electionsState: `${api}/elections/state`,
  electionsSenatorialDistrict: `${api}/elections/senatorial-district`,
  electionsFederalConstituency: `${api}/elections/federal-constituency`,
  electionsStateConstituency: `${api}/elections/state-constituency`,
  electionsLga: `${api}/elections/lga`,
  electionsWard: `${api}/elections/ward`,
  electionsBulkGroup: `${api}/elections/bulk-group`,
  electionsBulk: `${api}/elections/bulk`,

  manageUserById: (id: string | number) => `${api}/admin/users/${id}`,
  manageUserMoreInfo: (id: string | number) =>
    `${api}/admin/users/${id}/more-info`,
  userRoles: (id: string | number) => `${api}/admin/users/${id}/roles`,
  userPhoneNumbers: (id: string | number) => `${api}/admin/users/${id}/phones`,
  manageUserPhoneNumber: (id: string | number) =>
    `${api}/admin/users/phones/${id}`,
  users: `${api}/users`,
  recalculateBodies: `${api}/bodies/recalculate`,
  syncElectoralUnits: `${api}/bodies/sync-electoral-units`,
  syncElectoralUnitsStateFlow: `${api}/bodies/sync-electoral-units-state-flow`,
  syncElectoralUnitsStatus: `${api}/bodies/sync-status`,
  verificationTypes: `${api}/verifications/types`,
  adminVerifications: `${api}/admin/verifications`,
  occupations: `${api}/getOccupations`,
  plans: (type?: string, isActive?: boolean) =>
    withQueryParams(`${api}/plans`, {
      type,
      is_active: isActive,
    }),
  systemSettings: {
    get: (key: string) => `${api}/admin/settings/${key}`,
    update: (key: string) => `${api}/admin/settings/${key}`,
  },
  userPreferences: `${api}/user_preferences`,
  inecResultGrabbers: (args?: {
    limit?: number;
    cursor?: string | number;
    election_group_ids?: number[];
    scopes?: string[];
    statuses?: string[];
    state_ids?: number[];
    office_ids?: number[];
    date_from?: string;
    date_to?: string;
  }) =>
    withQueryParams(`${api}/admin/inec-result-grabbers`, {
      limit: args?.limit || undefined,
      cursor: args?.cursor || undefined,
      election_group_ids: args?.election_group_ids?.length ? args.election_group_ids.join(",") : undefined,
      scopes: args?.scopes?.length ? args.scopes.join(",") : undefined,
      statuses: args?.statuses?.length ? args.statuses.join(",") : undefined,
      state_ids: args?.state_ids?.length ? args.state_ids.join(",") : undefined,
      office_ids: args?.office_ids?.length ? args.office_ids.join(",") : undefined,
      date_from: args?.date_from,
      date_to: args?.date_to,
    }),
  inecResultGrabberLogs: (args?: {
    grabberId?: number | string;
    limit?: number;
    cursor?: string | number;
  }) =>
    withQueryParams(`${api}/admin/inec-result-grabber-logs`, {
      grabber_id: args?.grabberId || undefined,
      limit: args?.limit || undefined,
      cursor: args?.cursor || undefined,
    }),
  syncINECResultGrabber: (
    id: number | string,
    uploadToR2?: boolean,
    aiExtract?: boolean,
  ) =>
    withQueryParams(`${api}/admin/inec-result-grabbers/${id}/sync`, {
      upload_to_r2: uploadToR2,
      ai_extract: aiExtract,
    }),
  toggleINECResultGrabberPause: (id: number | string) => {
    return `${api}/admin/inec-result-grabbers/${id}/toggle-pause`;
  },
  syncINECMongoIDs: `${api}/admin/inec-result-grabbers/sync-lga-ward-ids`,
  previewINECElections: (id: number | string, year?: number) => {
    const qs = year ? `?year=${year}` : "";
    return `${api}/admin/inec-result-grabbers/${id}/preview-elections${qs}`;
  },
  discoverINECElections: (args: {
    officeId: number | string;
    stateId?: number | string;
    year?: number;
  }) =>
    withQueryParams(`${api}/admin/inec-result-grabbers/discover-elections`, {
      office_id: args.officeId,
      state_id: args.stateId || undefined,
      year: args.year || undefined,
    }),
  submitINECMockEEc8a: `${api}/admin/inec-e-ec8a`,
  adminAgentPayments: {
    overview: (electionGroupId?: number | string) => {
      const qs = electionGroupId ? `?election_group_id=${electionGroupId}` : "";
      return `${api}/admin/agent-payments/overview${qs}`;
    },
    electionPay: (args?: {
      electionGroupId?: number | string;
      status?: string;
      partyId?: number | string;
      role?: string;
      search?: string;
      limit?: number;
      offset?: number;
    }) =>
      withQueryParams(`${api}/admin/agent-payments/election-pay`, {
        election_group_id: args?.electionGroupId || undefined,
        status: args?.status,
        party_id: args?.partyId || undefined,
        role: args?.role,
        search: args?.search,
        limit: args?.limit || undefined,
        offset: args?.offset,
      }),
    payElection: (id: number | string) => `${api}/admin/agent-payments/election-pay/${id}/pay`,
    referralPay: (args?: {
      electionGroupId?: number | string;
      status?: string;
      partyId?: number | string;
      search?: string;
      limit?: number;
      offset?: number;
    }) =>
      withQueryParams(`${api}/admin/agent-payments/referral-pay`, {
        election_group_id: args?.electionGroupId || undefined,
        status: args?.status,
        party_id: args?.partyId || undefined,
        search: args?.search,
        limit: args?.limit || undefined,
        offset: args?.offset,
      }),
    payReferral: (id: number | string) => `${api}/admin/agent-payments/referral-pay/${id}/pay`,
    payAll: `${api}/admin/agent-payments/pay-all`,
  },
  assets: {
    folders: (parentId?: number) =>
      withQueryParams(`${api}/admin/assets/folders`, {
        parent_id: parentId || undefined,
      }),
    folderById: (id: number) => `${api}/admin/assets/folders/${id}`,
    createFolder: `${api}/admin/assets/folders`,
    deleteFolder: (id: number) => `${api}/admin/assets/folders/${id}`,
    listAssets: (args?: {
      folderId?: number;
      fileType?: string;
      search?: string;
      page?: number;
      limit?: number;
    }) =>
      withQueryParams(`${api}/admin/assets`, {
        folder_id: args?.folderId,
        file_type: args?.fileType,
        search: args?.search,
        page: args?.page || undefined,
        limit: args?.limit || undefined,
      }),
    assetById: (id: number) => `${api}/admin/assets/${id}`,
    uploadUrl: `${api}/admin/assets/upload-url`,
    confirmUpload: `${api}/admin/assets/confirm`,
    deleteAsset: (id: number) => `${api}/admin/assets/${id}`,
    syncR2: `${api}/admin/assets/sync`,
  },
  simulation: {
    stats: `${api}/admin/simulation/updates/stats`,
    runDemo: `${api}/admin/simulation/updates/run`,
    jobStatus: (electionGroupId: number, partyId: number) =>
      `${api}/admin/simulation/updates/status?election_group_id=${electionGroupId}&party_id=${partyId}`,
    resetUpdates: `${api}/admin/simulation/updates/reset`,
    resetAgents: `${api}/admin/simulation/agents/reset`,
    resultsStats: `${api}/admin/simulation/results/stats`,
    runResults: `${api}/admin/simulation/results/run`,
    resetResults: `${api}/admin/simulation/results/reset`,
    truncateAllResults: `${api}/admin/simulation/results/truncate-all`,
    rebuildRollups: `${api}/admin/simulation/results/rebuild-rollups`,
  },
  seed: {
    approvedPartyAgents: `${api}/admin/seed/approved-party-agents`,
  },
};

export const QUERY_KEYS = {
  auth: {
    session: ["authSession"],
  },
  countries: ["countries"],
  states: ["states"],
  parties: ["parties"],
  bodies: {
    states: ["states"],
    senatorialDistricts: ["senatorial-districts"],
    federalConstituencies: ["federal-constituencies"],
    stateConstituencies: ["state-constituencies"],
    lgas: ["lgas"],
    wards: ["wards"],
    pollingUnits: ["polling-units"],
    syncStatus: ["bodies", "sync-status"],
    all: [
      ["states"],
      ["senatorial-districts"],
      ["federal-constituencies"],
      ["state-constituencies"],
      ["lgas"],
      ["wards"],
      ["polling-units"],
    ],
  },
  offices: {
    all: ["offices"],
    contested: ["offices", "contested"],
  },
  electionGroups: {
    all: ["election-groups"],
    select: ["election-groups-select"],
  },
  elections: {
    all: ["elections"],
    instances: (searchQuery?: string, filters?: unknown) =>
      filters !== undefined
        ? ["elections", searchQuery, filters]
        : searchQuery !== undefined
          ? ["elections", searchQuery]
          : ["elections"],
    candidates: (electionId?: number) =>
      electionId !== undefined ? ["election-candidates", electionId] : ["election-candidates"],
  },
  assets: {
    folders: (parentId?: number) => ["assets", "folders", parentId ?? "root"],
    folderById: (id: number) => ["assets", "folder", id],
    list: (args?: {
      folderId?: number;
      fileType?: string;
      search?: string;
      page?: number;
    }) => {
      const key: unknown[] = ["assets", "list", args?.folderId ?? "root"];
      if (args?.fileType || args?.search || args?.page) {
        key.push({
          ...(args.fileType ? { fileType: args.fileType } : {}),
          ...(args.search ? { search: args.search } : {}),
          ...(args.page ? { page: args.page } : {}),
        });
      }
      return key;
    },
  },
  simulation: {
    statsAll: ["simulationStats"] as const,
    stats: (electionGroupId: number, partyId: number) => ["simulationStats", electionGroupId, partyId] as const,
    jobStatusAll: ["simulationJobStatus"] as const,
    jobStatus: (electionGroupId: number, partyId: number) => ["simulationJobStatus", electionGroupId, partyId] as const,
    resultsStatsAll: ["resultsSimulationStats"] as const,
    resultsStats: (
      electionGroupId: number,
      electionId: number,
      partyId: number,
      stateIds: number[],
    ) => ["resultsSimulationStats", electionGroupId, electionId, partyId, stateIds] as const,
  },
};
