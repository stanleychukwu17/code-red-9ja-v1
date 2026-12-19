import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useState } from "react";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { ResetUpdatesSection } from "#/components/simulation/ResetUpdatesSection";
import { DemoRunnerSection } from "#/components/simulation/DemoRunnerSection";
import { ResultsSimulationSection } from "#/components/simulation/ResultsSimulationSection";
import { TargetScopeSection } from "#/components/simulation/TargetScopeSection";

type SimulationTab = "updates" | "results";

type SimulationSearch = {
  tab: SimulationTab;
};

export const Route = createFileRoute("/_authenticated/simulation")({
  validateSearch: (search: Record<string, unknown>): SimulationSearch => ({
    tab: search.tab === "results" ? "results" : "updates",
  }),
  head: () => getPageHeader({ title: "Election Simulation" }),
  component: SimulationPage,
});

function SimulationPage() {
  const { tab: activeTab } = Route.useSearch();
  const navigate = Route.useNavigate();
  const setActiveTab = (tab: SimulationTab) =>
    navigate({ search: (prev) => ({ ...prev, tab }), replace: true });
  const [electionGroupId, setElectionGroupId] = useState<number>(0);
  const [partyId, setPartyId] = useState<number>(0);
  const [isRunning, setIsRunning] = useState<boolean>(false);

  return (
    <Layout>
      <PageHeader
        title="Election Simulation"
        activeTab={activeTab}
        tabs={[
          { id: "updates", label: "Updates", onClick: () => setActiveTab("updates") },
          { id: "results", label: "Results", onClick: () => setActiveTab("results") },
        ]}
      />

      <div className="max-w-7xl space-y-6 py-6">
        {activeTab === "updates" ? (
          <>
            {/* SECTION 1: Target Scope */}
            <TargetScopeSection
              electionGroupId={electionGroupId}
              setElectionGroupId={setElectionGroupId}
              partyId={partyId}
              setPartyId={setPartyId}
            />

            {/* SECTION 2: Full-Day Scripted Demo Engine */}
            <DemoRunnerSection
              electionGroupId={electionGroupId}
              partyId={partyId}
              onRunningChange={setIsRunning}
            />

            {/* SECTION 3: Reset Demo Updates */}
            <ResetUpdatesSection
              electionGroupId={electionGroupId}
              partyId={partyId}
              isRunning={isRunning}
            />
          </>
        ) : (
          <ResultsSimulationSection
            electionGroupId={electionGroupId}
            setElectionGroupId={setElectionGroupId}
            partyId={partyId}
            setPartyId={setPartyId}
          />
        )}
      </div>
    </Layout>
  );
}
