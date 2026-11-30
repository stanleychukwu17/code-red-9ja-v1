import { useElection } from "#/hooks/useElection";
import { useAssignments } from "#/hooks/useAssignments";
import { APP_URL } from "#/lib/config";
import { useNavigate } from "@tanstack/react-router";
import { ElectionStatusCard } from "../components/ElectionStatusCard";
import { ElectionUpdatesProgressCard } from "../components/ElectionUpdatesProgressCard";

// Development bypass flag: ignores 2PM/4PM constraints for local UI testing
const BYPASS_TIME_CONSTRAINTS = process.env.NODE_ENV === "development";

/**
 * Polling Unit Agent Dashboard.
 *
 * Manages pre-election referrals/practice and the sequential election-day workflow:
 * arrival check-in, poll start, 30-min updates, EC8A result upload, poll close, and payout request.
 */
export function PollingAgentPage() {
  const navigate = useNavigate();

  const { selectedElectionGroup, daysLeft, diffDays } = useElection();
  const { pollingUnitAssignment: currentPollingUnitAssignment } = useAssignments();

  // Check if agent has successfully submitted election results
  const resultsUploaded = !!currentPollingUnitAssignment?.completed_at;

  // Time-gated constraint: election end unlocks at 4PM
  const currentHour = new Date().getHours();
  const isAfter4PM = currentHour >= 16 || BYPASS_TIME_CONSTRAINTS;

  return (
    <>
      {/* Main Action Flow Body */}
      <div className="flex flex-col gap-6 px-4 mt-5">
        {/* Stage 2-4: Start Election, Upload Results, and End Election Workflow */}
        {currentPollingUnitAssignment && currentPollingUnitAssignment.arrived_at &&
          !currentPollingUnitAssignment.election_ended_at && (
            <>
              {/* Show Start Election card if election hasn't started */}
              {!currentPollingUnitAssignment.election_started_at && (
                <ElectionStatusCard
                  hasStarted={false}
                  onStartClick={() => {
                    navigate({ to: APP_URL.giveUpdate });
                  }}
                />
              )}

              {/* Show End Election card ONLY if started, results uploaded, and after 4pm (or bypass) */}
              {currentPollingUnitAssignment.election_started_at &&
                resultsUploaded &&
                isAfter4PM && (
                  <ElectionStatusCard
                    hasStarted={true}
                    onEndClick={() => {
                      navigate({ to: APP_URL.giveUpdate });
                    }}
                  />
                )}

              {/* Periodic Situation Updates Progress & Interval Tracker */}
              <ElectionUpdatesProgressCard
                assignment={currentPollingUnitAssignment}
                onPostUpdateClick={() => navigate({ to: "/give-update" })}
              />
            </>
          )}
      </div>
    </>
  );
}
