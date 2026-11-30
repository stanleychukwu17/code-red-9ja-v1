import { useElection } from "#/hooks/useElection";
import { useAssignments } from "#/hooks/useAssignments";
import { useElectionGroups } from "#/hooks/useElectionGroups";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { APP_URL } from "#/lib/config";
import { AssignmentRoleCard } from "./components/AssignmentRoleCard";
import { DesignationCard } from "./components/DesignationCard";
import { EarningsTab } from "./components/EarningsTab";
import { GiveUpdateFloatingButton } from "./components/GiveUpdateFloatingButton";
import { HomeHeader } from "./components/HomeHeader";
import { PracticeTestComingSoonCard } from "./components/PracticeTestCard";
import { ReferralCard } from "./components/ReferralCard";
import { UnderYourWatchCard } from "./components/UnderYourWatchCard";
import { UpdateReminderCard } from "./components/UpdateReminderCard";
import { GeneralPage } from "./page-components/GeneralPage";
import { PollingAgentPage } from "./page-components/PollingAgentPage";
import { getPageHeader } from "#/lib/shared/meta";
import { Separator } from "#/components/separator/Separator";
import { ApplicationsCard } from "./components/ApplicationsCard";
import { RequestPayoutCard } from "./components/RequestPayoutCard";
import { UploadResultCard } from "./components/UploadResultCard";
import { toast } from "sonner";

// Development bypass flag: ignores 2PM constraint for local UI testing
const BYPASS_TIME_CONSTRAINTS = process.env.NODE_ENV === "development";

/**
 * Route definition for authenticated dashboard home (`/_authenticated/_home/`).
 */
export const Route = createFileRoute("/_authenticated/_home/")({
  head: () => getPageHeader({ title: "Home" }),
  component: RouteComponent,
});

/**
 * Dashboard Home Route Orchestrator.
 *
 * Dynamically renders the appropriate dashboard view based on the user's role:
 * 1. State Supervisor (`StateElectionSupervisorPage`)
 * 2. LGA Supervisor (`LGAElectionSupervisorPage`)
 * 3. Ward Supervisor (`WardElectionSupervisorPage`)
 * 4. Polling Unit Agent (`PollingAgentPage`)
 * 5. General Citizen / Voter (`GeneralPage`)
 */
function RouteComponent() {
  const navigate = useNavigate();
  const { supervisorAssignment, pollingUnitAssignment, elections, electionGroupId, role_type } = useAssignments();
  const { daysLeft, electionDay } = useElection();
  const { data: electionGroups, isLoading: electionGroupsLoading } = useElectionGroups();
  const isAfter2PM = new Date().getHours() >= 14 || BYPASS_TIME_CONSTRAINTS;

  // Submits duty compensation request to party administration upon task completion
  const handleRequestPayout = async () => {
    const targetElectionGroupId =
      supervisorAssignment?.data?.election_group_id ??
      pollingUnitAssignment?.election_group_id ??
      electionGroupId;
    if (!targetElectionGroupId) {
      toast.error("Election group assignment not found");
      return;
    }

    try {
      const response = await fetch("/api/v1/agent-earnings/request-payout", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${localStorage.getItem("token") || ""}`,
        },
        body: JSON.stringify({
          election_group_id: targetElectionGroupId,
          role_type: role_type || pollingUnitAssignment?.role_type || "polling_agent",
        }),
      });
      if (!response.ok) {
        const errData = await response.json().catch(() => ({}));
        throw new Error(errData.message || "Failed to submit payout request");
      }
      toast.success(
        "Payout request submitted successfully! Your party admin will review your duties.",
      );
    } catch (err: any) {
      toast.error(err.message || "Failed to request payout");
    }
  };


  let content: React.ReactNode = <GeneralPage />;
  let roleLabel: string | null = null;

  // Branch 1: Regional Supervisors (State, LGA, or Ward)
  if (supervisorAssignment) {
    content = null;
    if (supervisorAssignment.type === "state") {
      roleLabel = "State Supervisor";
    } else if (supervisorAssignment.type === "lga") {
      roleLabel = "LGA Supervisor";
    } else if (supervisorAssignment.type === "ward") {
      roleLabel = "Ward Supervisor";
    }
  } else if (pollingUnitAssignment) {
    content = <PollingAgentPage />;
    roleLabel = "Polling-unit Agent";
  }

  return (
    <>
      {/* Top welcome header and election day countdown */}
      < HomeHeader daysLeft={daysLeft} />
      <main className="w-full max-w-125 min-h-screen flex flex-col px-4 mb-30">

        {/* Active duty role badge (only shown when user has an assignment) */}
        {roleLabel && (
          <>
            <AssignmentRoleCard roleLabel={roleLabel} />
            <Separator />
          </>
        )}

        {/* Update posting reminder and quick-action button (election day only) */}
        {roleLabel && electionDay && (
          <>
            <UpdateReminderCard />
            <Separator />
          </>
        )}

        {/* Assigned geographic designation (State, LGA, Ward, PU) */}
        {roleLabel && (
          <>
            <DesignationCard />
            <Separator />
          </>
        )}

        {/* Summary of elections under the user's watch */}
        {elections.length > 0 && (
          <>
            <UnderYourWatchCard />
            <Separator />
          </>
        )}

        {/* Role-specific dashboard body */}
        {content}

        {/* Post-Election Stage: Final result verification and duty payout request */}
        {electionDay && (pollingUnitAssignment || supervisorAssignment) && (
          <>
            {isAfter2PM && (
              <UploadResultCard
                onClick={() => navigate({ to: "/upload-result" })}
              />
            )}
            <RequestPayoutCard onClick={handleRequestPayout} />
          </>
        )}

        {/* Opportunity to apply as an accredited party supervisor or agent */}
        {!electionDay && !electionGroupsLoading && electionGroups && electionGroups.length > 0 && (
          <ApplicationsCard />
        )}

        {/* Pre-election cards (referrals & practice test) */}
        {!electionDay && !electionGroupsLoading && electionGroups && electionGroups.length > 0 && (
          <>
            <ReferralCard onClick={() => navigate({ to: APP_URL.referrals })} />
            <Separator />
            <PracticeTestComingSoonCard />
          </>
        )}

        {roleLabel && <EarningsTab />}

        {/* Quick situation update FAB on election day / grace window */}
        {electionDay && (
          <GiveUpdateFloatingButton
            onClick={() => navigate({ to: APP_URL.giveUpdate })}
          />
        )}
      </main>
    </>
  );
}
