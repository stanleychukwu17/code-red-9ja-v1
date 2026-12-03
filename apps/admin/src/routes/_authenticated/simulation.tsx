import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useState } from "react";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { ResetUpdatesSection } from "#/components/simulation/ResetUpdatesSection";
import { DemoRunnerSection } from "#/components/simulation/DemoRunnerSection";
import { TargetScopeSection } from "#/components/simulation/TargetScopeSection";

export const Route = createFileRoute("/_authenticated/simulation")({
  head: () => getPageHeader({ title: "Election Simulation" }),
  component: SimulationPage,
});

function SimulationPage() {
  // Scope state
  const [electionGroupId, setElectionGroupId] = useState<number>(0);
  const [partyId, setPartyId] = useState<number>(0);
  const [maxPerState, setMaxPerState] = useState<number>(250);
  const [isRunning, setIsRunning] = useState<boolean>(false);

  return (
    <Layout>
      <PageHeader
        title="Give-Updates Simulation"
        activeTab=""
      />

      <div className="max-w-5xl space-y-6 py-6">
        {/* SECTION 1: Target Scope */}
        <TargetScopeSection
          electionGroupId={electionGroupId}
          setElectionGroupId={setElectionGroupId}
          partyId={partyId}
          setPartyId={setPartyId}
          maxPerState={maxPerState}
          setMaxPerState={setMaxPerState}
        />

        {/* SECTION 2: Full-Day Scripted Demo Engine */}
        <DemoRunnerSection
          electionGroupId={electionGroupId}
          partyId={partyId}
          maxPerState={maxPerState}
          onRunningChange={setIsRunning}
        />

        {/* SECTION 3: Reset Demo Updates */}
        <ResetUpdatesSection
          electionGroupId={electionGroupId}
          partyId={partyId}
          isRunning={isRunning}
        />
      </div>
    </Layout>
  );
}
