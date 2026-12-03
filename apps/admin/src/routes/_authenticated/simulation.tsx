import { createFileRoute } from "@tanstack/react-router";
import { getPageHeader } from "#/lib/shared/meta";
import { useState } from "react";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { ResetUpdatesSection } from "#/components/simulation/ResetUpdatesSection";
import { DemoRunnerSection } from "#/components/simulation/DemoRunnerSection";
import { TargetScopeSection, TWO_PER_ZONE_STATE_IDS } from "#/components/simulation/TargetScopeSection";

export const Route = createFileRoute("/_authenticated/simulation")({
  head: () => getPageHeader({ title: "Election Simulation" }),
  component: SimulationPage,
});

function SimulationPage() {
  // Scope state
  const [electionGroupId, setElectionGroupId] = useState<number>(0);
  const [partyId, setPartyId] = useState<number>(0);
  const [selectedStateIds, setSelectedStateIds] = useState<number[]>(
    TWO_PER_ZONE_STATE_IDS,
  );
  const [maxPerState, setMaxPerState] = useState<number>(250);
  const [includeAgents, setIncludeAgents] = useState<boolean>(true);
  const [includeSupervisors, setIncludeSupervisors] = useState<boolean>(true);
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
          selectedStateIds={selectedStateIds}
          setSelectedStateIds={setSelectedStateIds}
          maxPerState={maxPerState}
          setMaxPerState={setMaxPerState}
          includeAgents={includeAgents}
          setIncludeAgents={setIncludeAgents}
          includeSupervisors={includeSupervisors}
          setIncludeSupervisors={setIncludeSupervisors}
        />

        {/* SECTION 2: Full-Day Scripted Demo Engine */}
        <DemoRunnerSection
          electionGroupId={electionGroupId}
          partyId={partyId}
          selectedStateIds={selectedStateIds}
          maxPerState={maxPerState}
          includeAgents={includeAgents}
          includeSupervisors={includeSupervisors}
          onRunningChange={setIsRunning}
        />

        {/* SECTION 3: Reset Demo Updates */}
        <ResetUpdatesSection
          electionGroupId={electionGroupId}
          partyId={partyId}
          selectedStateIds={selectedStateIds}
          isRunning={isRunning}
        />
      </div>
    </Layout>
  );
}
