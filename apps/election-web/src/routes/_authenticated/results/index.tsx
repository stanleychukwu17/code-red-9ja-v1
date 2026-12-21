import { useEffect, useState } from "react";
import { getPageHeader } from "#/lib/shared/meta";
import { PageHeader } from "#/components/Headers";
import { PageWrapper } from "#/components/Wrappers";
import { useAssignments } from "#/hooks/useAssignments";
import { HeaderAccent } from "@repo/ui/components/header-accent";
import { ScrollableNavTabs, type ScrollableTabItem } from "@repo/ui/components/custom/ScrollableNavTabs";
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

function ResultsPage() {
  const navigate = useNavigate();
  const { supervisorAssignment, pollingUnitAssignment, role_type } = useAssignments();
  const [activeTab, setActiveTab] = useState<ResultsTabId>("pu");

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

  // Sync initial territory filter IDs from active assignment
  useEffect(() => {
    if (state_id && filters.stateId === null) {
      setFilters((prev) => ({
        ...prev,
        stateId: state_id,
        lgaId: lga_id ?? null,
        wardId: ward_id ?? null,
        pollingUnitId: polling_unit_id ?? null,
      }));
    }
  }, [state_id, lga_id, ward_id, polling_unit_id]);

  const tabs: ScrollableTabItem[] = RESULTS_TABS.map((tab) => ({
    id: tab.id,
    label: tab.label,
    icon: tab.icon,
    isActive: activeTab === tab.id,
    onClick: () => setActiveTab(tab.id),
  }));

  const activeLabel = RESULTS_TABS.find((t) => t.id === activeTab)?.label ?? "Results";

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

        <div className="rounded-2xl border border-border bg-card p-8 text-center space-y-3">
          <div className="size-12 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mx-auto">
            <FileCheck className="size-6" />
          </div>
          <p className="text-sm font-semibold text-foreground">
            {activeLabel} coming soon
          </p>
          <p className="text-xs text-muted-foreground max-w-sm mx-auto">
            Live polling unit tallies and collated election results will appear here.
          </p>
        </div>
      </div>
    </PageWrapper>
  );
}
