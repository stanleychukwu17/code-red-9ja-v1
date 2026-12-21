import { useEffect, useMemo, useState } from "react";
import { getPageHeader } from "#/lib/shared/meta";
import { PageHeader } from "#/components/Headers";
import { PageWrapper } from "#/components/Wrappers";
import { useAssignments } from "#/hooks/useAssignments";
import { HeaderAccent } from "@repo/ui/components/header-accent";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
import { FilterSelect } from "@repo/ui/components/selects/filter-select";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { FileCheck, Landmark, Map, MapPin } from "lucide-react";
import { TeamFilters, type TeamFilterValues } from "#/components/TeamFilters";

export const Route = createFileRoute("/_authenticated/results/")({
  head: () => getPageHeader({ title: "Results Uploaded" }),
  component: ResultsPage,
});

const RESULTS_TABS = [
  { id: "pu", label: "PU results", icon: FileCheck },
  { id: "ward", label: "Ward results", icon: MapPin },
  { id: "lga", label: "LGA results", icon: Map },
  { id: "state", label: "State results", icon: Landmark },
] as const;

type ResultsTabId = (typeof RESULTS_TABS)[number]["id"];

const ALLOWED_TABS_BY_ROLE: Record<string, ResultsTabId[]> = {
  polling_agent: ["pu"],
  ward_election_supervisor: ["pu", "ward"],
  lga_election_supervisor: ["pu", "ward", "lga"],
  state_election_supervisor: ["pu", "ward", "lga", "state"],
};

function ResultsPage() {
  const navigate = useNavigate();
  const { hasActiveAssignment, supervisorAssignment, pollingUnitAssignment, role_type, elections, isLoading } = useAssignments();
  const [activeTab, setActiveTab] = useState<ResultsTabId>("pu");
  const [selectedElectionId, setSelectedElectionId] = useState<string>("all");

  // Only expose result tiers at or below the user's assigned role
  const allowedTabs = useMemo(() => {
    const allowedIds = (role_type && ALLOWED_TABS_BY_ROLE[role_type]) || [];
    return RESULTS_TABS.filter((tab) => allowedIds.includes(tab.id));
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
      pollingUnitId: role_type === "polling_agent" ? (polling_unit_id ?? null) : (polling_unit_id ?? prev.pollingUnitId ?? null),
    }));
  }, [state_id, lga_id, ward_id, polling_unit_id, role_type]);

  // Block loading/unassigned users from selecting filters or viewing any results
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

  const tabs: ScrollableTabItem[] = allowedTabs.map((tab) => ({
    id: tab.id,
    label: tab.label,
    icon: tab.icon,
    isActive: activeTab === tab.id,
    onClick: () => setActiveTab(tab.id),
  }));

  return (
    <PageWrapper>
      <PageHeader onBackClick={() => navigate({ to: "/" })} />
      <div className="px-4 py-2 space-y-6 max-w-2xl md:min-w-200 mx-auto">
        <HeaderAccent
          as="h1"
          title="Results Uploaded"
          titleClassName="text-3xl font-extrabold tracking-tight text-foreground"
          accentClassName="top-6 h-3 w-44"
        />

        {/* NavBar */}
        <div className="mt-2">
          <ScrollableNavTabs ariaLabel="Results navigation tabs" tabs={tabs} />
        </div>

        {/* Territory Filters */}
        <TeamFilters
          filters={filters}
          roleType={role_type}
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

        {/* Election Filter (client-side) */}
        <div className="-mt-3">
          <FilterSelect
            label="Election"
            value={selectedElectionId}
            onValueChange={setSelectedElectionId}
            searchable
            options={[
              { value: "all", label: "All elections" },
              ...elections.map((election) => ({
                value: String(election.id),
                label: election.name,
              })),
            ]}
            className="h-10 max-w-none px-4 pr-9 text-sm font-semibold text-foreground hover:bg-hover-10"
            labelClassName="ml-0 text-sm text-foreground"
          />
        </div>
      </div>
    </PageWrapper>
  );
}
