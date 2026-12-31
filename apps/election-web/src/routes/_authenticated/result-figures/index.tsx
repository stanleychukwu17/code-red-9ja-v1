import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { getPageHeader } from "#/lib/shared/meta";
import { PageHeader } from "#/components/Headers";
import { PageWrapper } from "#/components/Wrappers";
import { useAssignments } from "#/hooks/useAssignments";
import { useParties } from "#/hooks/useParties";
import { QUERY_KEYS } from "#/lib/config";
import { getResultFigures } from "#/lib/server/polling_unit_results";
import { ResultFiguresSummary } from "./components/ResultFiguresSummary";
import { ResultFiguresElectionRequired, ResultFiguresEmpty, ResultFiguresError, ResultFiguresLoading, ResultFiguresMissingScope } from "./components/ResultFiguresStates";
import { HeaderAccent } from "@repo/ui/components/header-accent";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { FilterSelect } from "@repo/ui/components/selects/filter-select";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { FileCheck, Landmark, Map, MapPin } from "lucide-react";
import { TeamFilters, type TeamFilterValues } from "#/components/TeamFilters";

export const Route = createFileRoute("/_authenticated/result-figures/")({
  head: () => getPageHeader({ title: "Result Figures" }),
  component: ResultFiguresPage,
});

// Tabs the user can switch between
const RESULT_FIGURES_TABS = [
  { id: "pu", label: "PU results", formType: "EC8A", icon: FileCheck },
  { id: "ward", label: "Ward results", formType: "EC8B", icon: MapPin },
  { id: "lga", label: "LGA results", formType: "EC8C", icon: Map },
  { id: "state", label: "State results", formType: "EC8D", icon: Landmark },
] as const;

type ResultFiguresTabId = (typeof RESULT_FIGURES_TABS)[number]["id"];

// Which tabs each role is allowed to see
const ALLOWED_TABS_BY_ROLE: Record<string, ResultFiguresTabId[]> = {
  polling_agent: ["pu"],
  ward_election_supervisor: ["pu", "ward"],
  lga_election_supervisor: ["pu", "ward", "lga"],
  state_election_supervisor: ["pu", "ward", "lga", "state"],
};

// Main page showing result totals
function ResultFiguresPage() {
  const navigate = useNavigate();
  const { hasActiveAssignment, supervisorAssignment, pollingUnitAssignment, role_type, electionGroupId, elections, isLoading } = useAssignments();
  const [activeTab, setActiveTab] = useState<ResultFiguresTabId>("pu");
  const [source, setSource] = useState<"agent" | "inec">("agent");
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
  const puCacheKeyPart =
    activeTab !== "pu"
      ? `scope:${activeScopeId}`
      : filters.pollingUnitId
        ? `pu:${filters.pollingUnitId}`
        : filters.wardId
          ? `ward:${filters.wardId}`
          : filters.lgaId
            ? `lga:${filters.lgaId}`
            : `state:${activeScopeId}`;

  // Load cached party logos mapped by upper-cased short_name
  const { partyLogos } = useParties();

  // Only load data when we have everything we need
  const effectiveSource = activeTab === "pu" ? source : "agent";
  const canFetchFigures = Boolean(hasActiveAssignment && role_type && electionGroupId && numericElectionId > 0 && activeScopeId > 0);

  // Load the result totals from the server
  const fetchResultFigures = useServerFn(getResultFigures);
  const { data: figuresRes, isLoading: isFiguresLoading, isError: isFiguresError, error: figuresError } = useQuery({
    queryKey: [...QUERY_KEYS.resultFigures(activeTab, electionGroupId ?? 0, numericElectionId, activeScopeId, effectiveSource), puCacheKeyPart],
    queryFn: async () => {
      const res = await fetchResultFigures({
        data: {
          tab: activeTab,
          source: effectiveSource,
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
          showAllLgas={activeTab === "pu"}
          showAllWards={activeTab === "pu"}
          showAllPollingUnits={activeTab === "pu" && role_type !== "polling_agent"}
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

        {/* Source toggle (Agents vs INEC) on the PU tab */}
        {activeTab === "pu" && numericElectionId > 0 && activeScopeId > 0 && (
          <div className="flex bg-[#e9ecef] dark:bg-white/10 p-1 rounded-xl w-fit gap-1 select-none items-center h-9 mt-6">
            {(["agent", "inec"] as const).map((tabSource) => (
              <button
                key={tabSource}
                type="button"
                onClick={() => setSource(tabSource)}
                className={`px-4 rounded-lg text-sm font-medium transition-all duration-200 flex items-center justify-center h-full cursor-pointer ${source === tabSource ? "bg-[#222] text-white shadow-sm" : "text-c-50 hover:text-c-80"}`}
              >
                {tabSource === "agent" ? "Agents" : "INEC"}
              </button>
            ))}
          </div>
        )}

        {/* Figures Content */}
        {!numericElectionId ? (
          <ResultFiguresElectionRequired hasElections={elections.length > 0} />
        ) : activeScopeId <= 0 ? (
          <ResultFiguresMissingScope missingScopeLabel={missingScopeLabel} formType={activeFormType} />
        ) : isFiguresLoading ? (
          <ResultFiguresLoading />
        ) : isFiguresError ? (
          <ResultFiguresError message={(figuresError as Error)?.message} />
        ) : !figuresRes?.found || !figuresRes.result ? (
          <ResultFiguresEmpty
            isRollup={figuresRes?.is_rollup}
            scopeType={figuresRes?.scope_type}
            formType={figuresRes?.form_type}
            missingScopeLabel={missingScopeLabel}
          />
        ) : (
          <ResultFiguresSummary
            formType={figuresRes.form_type}
            isRollup={figuresRes.is_rollup}
            scopeType={figuresRes.scope_type}
            source={effectiveSource}
            uploadedCount={figuresRes.uploaded_count}
            result={figuresRes.result}
            partyLogos={partyLogos}
          />
        )}
      </div>
    </PageWrapper>
  );
}
