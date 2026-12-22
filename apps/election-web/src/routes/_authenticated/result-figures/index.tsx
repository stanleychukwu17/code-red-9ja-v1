import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { getPageHeader } from "#/lib/shared/meta";
import { PageHeader } from "#/components/Headers";
import { PageWrapper } from "#/components/Wrappers";
import { useAssignments } from "#/hooks/useAssignments";
import { useParties } from "#/hooks/useParties";
import { QUERY_KEYS } from "#/lib/config";
import { getResultFigures, type ResultFigureDetail } from "#/lib/server/polling_unit_results";
import { HeaderAccent } from "@repo/ui/components/header-accent";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { FilterSelect } from "@repo/ui/components/selects/filter-select";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { AlertTriangle, CheckCircle2, Clock, FileCheck, Landmark, Loader2, Map, MapPin } from "lucide-react";
import { TeamFilters, type TeamFilterValues } from "#/components/TeamFilters";

export const Route = createFileRoute("/_authenticated/result-figures/")({
  head: () => getPageHeader({ title: "Result Figures" }),
  component: ResultFiguresPage,
});

const RESULT_FIGURES_TABS = [
  { id: "pu", label: "PU results", formType: "EC8A", icon: FileCheck },
  { id: "ward", label: "Ward results", formType: "EC8B", icon: MapPin },
  { id: "lga", label: "LGA results", formType: "EC8C", icon: Map },
  { id: "state", label: "State results", formType: "EC8D", icon: Landmark },
] as const;

type ResultFiguresTabId = (typeof RESULT_FIGURES_TABS)[number]["id"];

const ALLOWED_TABS_BY_ROLE: Record<string, ResultFiguresTabId[]> = {
  polling_agent: ["pu"],
  ward_election_supervisor: ["pu", "ward"],
  lga_election_supervisor: ["pu", "ward", "lga"],
  state_election_supervisor: ["pu", "ward", "lga", "state"],
};

function ResultFiguresPage() {
  const navigate = useNavigate();
  const { hasActiveAssignment, supervisorAssignment, pollingUnitAssignment, role_type, electionGroupId, elections, isLoading } = useAssignments();
  const [activeTab, setActiveTab] = useState<ResultFiguresTabId>("pu");
  const [selectedElectionId, setSelectedElectionId] = useState<string>("");

  // Only expose result tiers at or below the user's assigned role
  const allowedTabs = useMemo(() => {
    const allowedIds = (role_type && ALLOWED_TABS_BY_ROLE[role_type]) || [];
    return RESULT_FIGURES_TABS.filter((tab) => allowedIds.includes(tab.id));
  }, [role_type]);

  // Keep activeTab valid when role_type resolves or changes
  useEffect(() => {
    const firstTab = allowedTabs[0];
    if (firstTab && !allowedTabs.some((t) => t.id === activeTab)) {
      setActiveTab(firstTab.id);
    }
  }, [allowedTabs, activeTab]);

  // Auto-select the first eligible election (never mix votes across different elections)
  useEffect(() => {
    const firstElection = elections[0];
    if (firstElection && !elections.some((e) => String(e.id) === selectedElectionId)) {
      setSelectedElectionId(String(firstElection.id));
    }
  }, [elections, selectedElectionId]);

  // Derive default territory location IDs from the user's active assignment
  const state_id = supervisorAssignment?.data?.state_id ?? pollingUnitAssignment?.state_id;
  const lga_id = supervisorAssignment?.data?.lga_id ?? pollingUnitAssignment?.lga_id;
  const ward_id = supervisorAssignment?.data?.ward_id ?? pollingUnitAssignment?.ward_id;
  const polling_unit_id = pollingUnitAssignment?.polling_unit_id;

  // Stores the picked state, LGA, ward, and polling unit
  const [filters, setFilters] = useState<TeamFilterValues>({
    state: "Select state",
    stateId: null,
    lga: "Select LGA",
    lgaId: null,
    ward: "Select ward",
    wardId: null,
    pollingUnit: "Select polling unit",
    pollingUnitId: null,
  });

  // Sync territory filters whenever the active assignment or role changes (locks agents to their assigned PU)
  useEffect(() => {
    if (!state_id) return;

    setFilters((prev) => ({
      ...prev,
      stateId: state_id,
      lgaId: lga_id ?? null,
      wardId: ward_id ?? null,
      pollingUnitId: role_type === "polling_agent" ? (polling_unit_id ?? null) : null,
    }));
  }, [state_id, lga_id, ward_id, polling_unit_id, role_type]);

  // Resolve the active scope ID required for the selected tab;
  // on the PU tab, supervisors without a selected PU fetch the deepest rollup scope (ward -> lga -> state)
  const numericElectionId = selectedElectionId ? Number(selectedElectionId) : 0;
  const activeScopeId = useMemo(() => {
    switch (activeTab) {
      case "pu":
        if (filters.pollingUnitId) return Number(filters.pollingUnitId);
        if (role_type === "polling_agent") return 0;
        if (filters.wardId) return Number(filters.wardId);
        if (filters.lgaId) return Number(filters.lgaId);
        return filters.stateId ? Number(filters.stateId) : 0;
      case "ward":
        return filters.wardId ? Number(filters.wardId) : 0;
      case "lga":
        return filters.lgaId ? Number(filters.lgaId) : 0;
      case "state":
        return filters.stateId ? Number(filters.stateId) : 0;
    }
  }, [activeTab, role_type, filters.pollingUnitId, filters.wardId, filters.lgaId, filters.stateId]);

  // Distinguish single-PU fetches from ward/lga/state rollups in the query cache key
  const puCacheKeyPart = activeTab === "pu" && filters.pollingUnitId ? `pu:${filters.pollingUnitId}` : `scope:${activeScopeId}`;


  // Load cached party logos mapped by upper-cased short_name
  const { partyLogos } = useParties();

  // Only load data when we have everything we need
  const canFetchFigures = Boolean(hasActiveAssignment && role_type && electionGroupId && numericElectionId > 0 && activeScopeId > 0);

  // Load the result totals from the server
  const fetchResultFigures = useServerFn(getResultFigures);
  const { data: figuresRes, isLoading: isFiguresLoading, isError: isFiguresError, error: figuresError } = useQuery({
    queryKey: [...QUERY_KEYS.resultFigures(activeTab, electionGroupId ?? 0, numericElectionId, activeScopeId), puCacheKeyPart],
    queryFn: async () => {
      const res = await fetchResultFigures({
        data: {
          tab: activeTab,
          election_group_id: electionGroupId!,
          election_id: numericElectionId,
          state_id: filters.stateId ? Number(filters.stateId) : undefined,
          lga_id: activeTab !== "state" && filters.lgaId ? Number(filters.lgaId) : undefined,
          ward_id: (activeTab === "pu" || activeTab === "ward") && filters.wardId ? Number(filters.wardId) : undefined,
          polling_unit_id: activeTab === "pu" && filters.pollingUnitId ? Number(filters.pollingUnitId) : undefined,
        },
      });
      if (!res?.success) {
        throw new Error(res?.message || "Failed to fetch result figures");
      }
      return res.data ?? null;
    },
    enabled: canFetchFigures,
    staleTime: 2 * 60 * 1000, // 2 minutes
  });

  // Block loading/unassigned users from selecting filters or viewing any result figures
  if (isLoading) {
    return (
      <PageWrapper>
        <PageHeader onBackClick={() => navigate({ to: "/" })} />
        <div className="px-4 py-16 max-w-2xl md:min-w-200 mx-auto text-center">
          <p className="text-sm text-muted-foreground">Loading assignments...</p>
        </div>
      </PageWrapper>
    );
  }

  // Show message if user has no job
  if (!hasActiveAssignment || !role_type || allowedTabs.length === 0) {
    return (
      <PageWrapper>
        <PageHeader onBackClick={() => navigate({ to: "/" })} />
        <div className="px-4 py-16 max-w-2xl md:min-w-200 mx-auto text-center">
          <p className="text-base font-medium text-foreground">You do not have an active assignment</p>
        </div>
      </PageWrapper>
    );
  }

  // Build the tabs the user can click
  const tabs: ScrollableTabItem[] = allowedTabs.map((tab) => ({
    id: tab.id,
    label: tab.label,
    icon: tab.icon,
    isActive: activeTab === tab.id,
    onClick: () => setActiveTab(tab.id),
  }));

  // Word to show if nothing is picked
  const missingScopeLabel = activeTab === "pu" ? "polling unit" : activeTab === "ward" ? "ward" : activeTab === "lga" ? "LGA" : "state";
  const activeFormType = RESULT_FIGURES_TABS.find((tab) => tab.id === activeTab)?.formType ?? "EC8A";

  return (
    <PageWrapper>
      <PageHeader onBackClick={() => navigate({ to: "/" })} />
      <div className="px-4 py-2 pb-16 space-y-6 max-w-2xl md:min-w-200 mx-auto">
        <HeaderAccent
          as="h1"
          title={`Result Figures ${activeFormType}`}
          titleClassName="text-3xl font-extrabold tracking-tight text-foreground"
          accentClassName="top-6 h-3 w-44"
        />

        {/* NavBar */}
        <div className="mt-2">
          <ScrollableNavTabs ariaLabel="Result figures navigation tabs" tabs={tabs} />
        </div>

        {/* Territory Filters */}
        <TeamFilters
          filters={filters}
          roleType={role_type}
          showAllPollingUnits={role_type !== "polling_agent"}
          level={activeTab}
          onStateChange={(stateObj) => {
            setFilters((prev) => ({
              ...prev,
              state: stateObj?.name || "Select state",
              stateId: stateObj?.id ?? null,
              lga: "Select LGA",
              lgaId: null,
              ward: "Select ward",
              wardId: null,
              pollingUnit: "Select polling unit",
              pollingUnitId: null,
            }));
          }}
          onLgaChange={(lgaObj) => {
            setFilters((prev) => ({
              ...prev,
              lga: lgaObj?.name || "Select LGA",
              lgaId: lgaObj?.id ?? null,
              ward: "Select ward",
              wardId: null,
              pollingUnit: "Select polling unit",
              pollingUnitId: null,
            }));
          }}
          onWardChange={(wardObj) => {
            setFilters((prev) => ({
              ...prev,
              ward: wardObj?.name || "Select ward",
              wardId: wardObj?.id ?? null,
              pollingUnit: "Select polling unit",
              pollingUnitId: null,
            }));
          }}
          onPollingUnitChange={(puObj) => {
            setFilters((prev) => ({
              ...prev,
              pollingUnit: puObj?.name || "Select polling unit",
              pollingUnitId: puObj?.id ?? null,
            }));
          }}
        />

        {/* Election Filter */}
        <div className="-mt-3">
          <FilterSelect
            label="Election"
            value={selectedElectionId}
            onValueChange={setSelectedElectionId}
            searchable
            placeholder="Select election"
            options={elections.map((election) => ({
              value: String(election.id),
              label: election.name,
            }))}
            className="h-10 max-w-none px-4 pr-9 text-sm font-semibold text-foreground hover:bg-hover-10"
            labelClassName="ml-0 text-sm text-foreground"
          />
        </div>

        {/* Figures Content */}
        {!numericElectionId ? (
          <div className="rounded-2xl border border-border bg-card p-8 text-center">
            <p className="text-sm text-muted-foreground">No eligible elections found for your assignment.</p>
          </div>
        ) : activeScopeId <= 0 ? (
          <div className="rounded-2xl border border-border bg-card p-8 text-center">
            <p className="text-sm text-muted-foreground">Select a {missingScopeLabel} above to view result figures.</p>
          </div>
        ) : isFiguresLoading ? (
          <div className="flex items-center justify-center gap-2 rounded-2xl border border-border bg-card p-10 text-muted-foreground">
            <Loader2 className="size-4 animate-spin" />
            <span className="text-sm">Loading result figures...</span>
          </div>
        ) : isFiguresError ? (
          <div className="rounded-2xl border border-destructive/25 bg-destructive/10 p-6 text-center">
            <p className="text-sm font-medium text-destructive">
              {(figuresError as Error)?.message || "Failed to load result figures"}
            </p>
          </div>
        ) : !figuresRes?.found || !figuresRes.result ? (
          <div className="rounded-2xl border border-border bg-card p-8 text-center space-y-1">
            <p className="text-sm font-semibold text-foreground">No result uploaded yet</p>
            <p className="text-xs text-muted-foreground">
              {figuresRes?.is_rollup
                ? `Once polling unit EC8A sheets are uploaded and rolled up for this ${figuresRes.scope_type ?? missingScopeLabel}, the totals will appear here.`
                : `Once a ${figuresRes?.form_type ?? "result"} sheet is uploaded and extracted for this ${missingScopeLabel}, the totals will appear here.`}
            </p>
          </div>
        ) : (
          <ResultFiguresSummary
            formType={figuresRes.form_type}
            isRollup={figuresRes.is_rollup}
            scopeType={figuresRes.scope_type}
            uploadedCount={figuresRes.uploaded_count}
            result={figuresRes.result}
            partyLogos={partyLogos}
          />
        )}
      </div>
    </PageWrapper>
  );
}

const ROLLUP_SCOPE_LABEL: Record<string, string> = {
  ward: "Ward rollup",
  lga: "LGA rollup",
  state: "State rollup",
};

type ResultFiguresSummaryProps = {
  formType: string;
  isRollup: boolean;
  scopeType?: string;
  uploadedCount?: number;
  result: ResultFigureDetail;
  partyLogos: Record<string, string>;
};

function ResultFiguresSummary({ formType, isRollup, scopeType, uploadedCount, result, partyLogos }: ResultFiguresSummaryProps) {
  const statusMeta =
    result.status === "ai_verified"
      ? { label: "AI Verified", icon: CheckCircle2, className: "bg-emerald-500/10 text-emerald-600 border-emerald-500/20" }
      : result.status === "disputed"
        ? { label: "Disputed", icon: AlertTriangle, className: "bg-destructive/10 text-destructive border-destructive/20" }
        : { label: "Processing", icon: Clock, className: "bg-amber-500/10 text-amber-600 border-amber-500/20" };

  const StatusIcon = statusMeta.icon;
  const stats = [
    { label: "Registered", value: result.registered_voters },
    { label: "Accredited", value: result.accredited_voters },
    { label: "Votes Cast", value: result.votes_cast },
    { label: "Valid Votes", value: result.valid_votes },
    { label: "Rejected", value: result.rejected_votes },
  ];

  const rollupLabel = (scopeType && ROLLUP_SCOPE_LABEL[scopeType]) || "PU rollup";
  const count = uploadedCount ?? 0;

  return (
    <div className="space-y-4 mt-10">
      {/* Header status bar */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        {isRollup ? (
          <div className="flex items-center gap-2">
            <span className="text-md font-bold uppercase tracking-wide text-foreground">
              {rollupLabel}
            </span>
            <span className="text-md text-muted-foreground">
              · {count.toLocaleString()} {count === 1 ? "PU" : "PUs"} uploaded
            </span>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <span className="text-md font-bold uppercase tracking-wide text-muted-foreground">Form {formType}</span>
            <span className={`inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-semibold ${statusMeta.className}`}>
              <StatusIcon className="size-3.5" />
              {statusMeta.label}
            </span>
          </div>
        )}
      </div>

      {/* Dispute notice (single sheet only) */}
      {!isRollup && result.status === "disputed" && result.disputed_reason && (
        <div className="rounded-xl border border-destructive/25 bg-destructive/10 p-3.5 text-xs text-destructive leading-relaxed">
          {result.disputed_reason}
        </div>
      )}

      {/* Ballot totals */}
      <div className="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
        {stats.map((item) => (
          <div key={item.label} className="rounded-xl border border-border bg-card p-3">
            <p className="text-[11px] font-medium text-muted-foreground">{item.label}</p>
            <p className="mt-1 text-lg font-bold tabular-nums text-foreground">
              {item.value.toLocaleString()}
            </p>
          </div>
        ))}
      </div>

      {/* Party vote breakdown */}
      <div className="rounded-2xl border border-border bg-card overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h2 className="text-sm font-bold text-foreground">Party Votes</h2>
          <span className="text-xs text-muted-foreground">{result.parties.length} parties</span>
        </div>

        {result.parties.length === 0 ? (
          <div className="p-6 text-center text-xs text-muted-foreground">
            {result.status === "submitted" ? "AI extraction is still in progress. Check back shortly." : "No party vote counts were extracted from this sheet."}
          </div>
        ) : (
          <div className="divide-y divide-border">
            {result.parties.map((party, idx) => (
              <div key={party.party_short_name} className="flex items-center justify-between gap-3 px-4 py-2.5">
                <div className="flex items-center gap-2.5 min-w-0">
                  <span className="w-5 text-xs font-semibold tabular-nums text-muted-foreground">
                    {idx + 1}
                  </span>
                  <img
                    src={partyLogos[party.party_short_name]}
                    alt={party.party_short_name}
                    className="size-6 rounded-full object-contain border border-border bg-background shrink-0"
                  />
                  <span className="text-sm font-semibold text-foreground">{party.party_short_name}</span>
                </div>
                <div className="flex items-center gap-3">
                  <span className="text-xs tabular-nums text-muted-foreground">
                    {party.vote_share.toFixed(2)}%
                  </span>
                  <span className="min-w-12 text-right text-sm font-bold tabular-nums text-foreground">
                    {party.vote_count.toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
