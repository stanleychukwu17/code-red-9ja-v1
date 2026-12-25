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
  ) => {
    const params = new URLSearchParams();
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/countries/${countryId}/states${qs ? `?${qs}` : ""}`;
  },
  getCities: (stateId: number) => `${api}/states/${stateId}/cities`,
  getSenatorialDistricts: (
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (stateId) params.append("state_id", String(stateId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/senatorial-districts${qs ? `?${qs}` : ""}`;
  },
  getFederalConstituencies: (
    stateId?: number,
    senatorialDistrictId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (stateId) params.append("state_id", String(stateId));
    if (senatorialDistrictId)
      params.append("senatorial_district_id", String(senatorialDistrictId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/federal-constituencies${qs ? `?${qs}` : ""}`;
  },
  getStateConstituencies: (
    stateId?: number,
    federalConstituencyId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (stateId) params.append("state_id", String(stateId));
    if (federalConstituencyId)
      params.append("federal_constituency_id", String(federalConstituencyId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/state-constituencies${qs ? `?${qs}` : ""}`;
  },
  getLGAs: (
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (stateId) params.append("state_id", String(stateId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/lgas${qs ? `?${qs}` : ""}`;
  },
  getWards: (
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (localGovernmentId) params.append("lga_id", String(localGovernmentId));
    if (stateId) params.append("state_id", String(stateId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/wards${qs ? `?${qs}` : ""}`;
  },
  getWardsPaginated: (
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (localGovernmentId) params.append("lga_id", String(localGovernmentId));
    if (stateId) params.append("state_id", String(stateId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/wards/paginated${qs ? `?${qs}` : ""}`;
  },
  getPollingUnits: (
    wardId?: number,
    localGovernmentId?: number,
  ) => {
    const params = new URLSearchParams();
    if (wardId) params.append("ward_id", String(wardId));
    if (localGovernmentId) params.append("lga_id", String(localGovernmentId));
    const qs = params.toString();
    return `${api}/polling-units${qs ? `?${qs}` : ""}`;
  },
  getPollingUnitsPaginated: (
    wardId?: number,
    localGovernmentId?: number,
    stateId?: number,
    limit?: number,
    cursor?: string | number,
    search?: string,
  ) => {
    const params = new URLSearchParams();
    if (wardId) params.append("ward_id", String(wardId));
    if (localGovernmentId) params.append("lga_id", String(localGovernmentId));
    if (stateId) params.append("state_id", String(stateId));
    if (limit) params.append("limit", String(limit));
    if (cursor) params.append("cursor", String(cursor));
    if (search) params.append("search", search);
    const qs = params.toString();
    return `${api}/polling-units/paginated${qs ? `?${qs}` : ""}`;
  },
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
  }) => {
    const params = new URLSearchParams();
    if (args?.partyId) params.append("party_id", String(args.partyId));
    if (args?.electionGroupId)
      params.append("election_group_id", String(args.electionGroupId));
    if (args?.status) params.append("status", args.status);
    if (args?.limit) params.append("limit", String(args.limit));
    if (args?.cursor) params.append("cursor", String(args.cursor));
    const qs = params.toString();
    return `${api}/admin/agent-marketing-campaigns${qs ? `?${qs}` : ""}`;
  },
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
  plans: (type?: string, isActive?: boolean) => {
    const params = new URLSearchParams();
    if (type) params.set("type", type);
    if (isActive !== undefined) params.set("is_active", String(isActive));
    const qs = params.toString();
    return `${api}/plans${qs ? `?${qs}` : ""}`;
  },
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
  }) => {
    const params = new URLSearchParams();
    if (args?.limit) params.append("limit", String(args.limit));
    if (args?.cursor) params.append("cursor", String(args.cursor));
    if (args?.election_group_ids?.length) params.append("election_group_ids", args.election_group_ids.join(","));
    if (args?.scopes?.length) params.append("scopes", args.scopes.join(","));
    if (args?.statuses?.length) params.append("statuses", args.statuses.join(","));
    if (args?.state_ids?.length) params.append("state_ids", args.state_ids.join(","));
    if (args?.office_ids?.length) params.append("office_ids", args.office_ids.join(","));
    if (args?.date_from) params.append("date_from", args.date_from);
    if (args?.date_to) params.append("date_to", args.date_to);
    const qs = params.toString();
    return `${api}/admin/inec-result-grabbers${qs ? `?${qs}` : ""}`;
  },
  inecResultGrabberLogs: (args?: {
    grabberId?: number | string;
    limit?: number;
    cursor?: string | number;
  }) => {
    const params = new URLSearchParams();
    if (args?.grabberId) params.append("grabber_id", String(args.grabberId));
    if (args?.limit) params.append("limit", String(args.limit));
    if (args?.cursor) params.append("cursor", String(args.cursor));
    const qs = params.toString();
    return `${api}/admin/inec-result-grabber-logs${qs ? `?${qs}` : ""}`;
  },
  syncINECResultGrabber: (
    id: number | string,
    uploadToR2?: boolean,
    aiExtract?: boolean,
  ) => {
    const params = new URLSearchParams();
    if (uploadToR2 !== undefined)
      params.append("upload_to_r2", String(uploadToR2));
    if (aiExtract !== undefined) params.append("ai_extract", String(aiExtract));
    const qs = params.toString();
    return `${api}/admin/inec-result-grabbers/${id}/sync${qs ? `?${qs}` : ""}`;
  },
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
  }) => {
    const params = new URLSearchParams({ office_id: String(args.officeId) });
    if (args.stateId) params.append("state_id", String(args.stateId));
    if (args.year) params.append("year", String(args.year));
    return `${api}/admin/inec-result-grabbers/discover-elections?${params.toString()}`;
  },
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
    }) => {
      const params = new URLSearchParams();
      if (args?.electionGroupId) params.append("election_group_id", String(args.electionGroupId));
      if (args?.status) params.append("status", args.status);
      if (args?.partyId) params.append("party_id", String(args.partyId));
      if (args?.role) params.append("role", args.role);
      if (args?.search) params.append("search", args.search);
      if (args?.limit) params.append("limit", String(args.limit));
      if (args?.offset !== undefined) params.append("offset", String(args.offset));
      const qs = params.toString();
      return `${api}/admin/agent-payments/election-pay${qs ? `?${qs}` : ""}`;
    },
    payElection: (id: number | string) => `${api}/admin/agent-payments/election-pay/${id}/pay`,
    referralPay: (args?: {
      electionGroupId?: number | string;
      status?: string;
      partyId?: number | string;
      search?: string;
      limit?: number;
      offset?: number;
    }) => {
      const params = new URLSearchParams();
      if (args?.electionGroupId) params.append("election_group_id", String(args.electionGroupId));
      if (args?.status) params.append("status", args.status);
      if (args?.partyId) params.append("party_id", String(args.partyId));
      if (args?.search) params.append("search", args.search);
      if (args?.limit) params.append("limit", String(args.limit));
      if (args?.offset !== undefined) params.append("offset", String(args.offset));
      const qs = params.toString();
      return `${api}/admin/agent-payments/referral-pay${qs ? `?${qs}` : ""}`;
    },
    payReferral: (id: number | string) => `${api}/admin/agent-payments/referral-pay/${id}/pay`,
    payAll: `${api}/admin/agent-payments/pay-all`,
  },
  assets: {
    folders: (parentId?: number) => {
      const params = new URLSearchParams();
      if (parentId) params.append("parent_id", String(parentId));
      const qs = params.toString();
      return `${api}/admin/assets/folders${qs ? `?${qs}` : ""}`;
    },
    folderById: (id: number) => `${api}/admin/assets/folders/${id}`,
    createFolder: `${api}/admin/assets/folders`,
    deleteFolder: (id: number) => `${api}/admin/assets/folders/${id}`,
    listAssets: (args?: {
      folderId?: number;
      fileType?: string;
      search?: string;
      page?: number;
      limit?: number;
    }) => {
      const params = new URLSearchParams();
      if (args?.folderId !== undefined) params.append("folder_id", String(args.folderId));
      if (args?.fileType) params.append("file_type", args.fileType);
      if (args?.search) params.append("search", args.search);
      if (args?.page) params.append("page", String(args.page));
      if (args?.limit) params.append("limit", String(args.limit));
      const qs = params.toString();
      return `${api}/admin/assets${qs ? `?${qs}` : ""}`;
    },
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
