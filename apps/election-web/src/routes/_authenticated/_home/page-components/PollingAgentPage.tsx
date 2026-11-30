import { useAssignments } from "#/hooks/useAssignments";
import { useNavigate } from "@tanstack/react-router";
import { ElectionUpdatesProgressCard } from "../components/ElectionUpdatesProgressCard";

/**
 * Polling Unit Agent Dashboard.
 *
 * Manages pre-election referrals/practice and the sequential election-day workflow:
 * arrival check-in, 30-min updates, EC8A result upload, and payout request.
 */
export function PollingAgentPage() {
  const navigate = useNavigate();

  const { pollingUnitAssignment: currentPollingUnitAssignment } = useAssignments();

  return (
    <>
      {/* Main Action Flow Body */}
      <div className="flex flex-col gap-6 px-4 mt-5">
        {currentPollingUnitAssignment && (
          <ElectionUpdatesProgressCard
            assignment={currentPollingUnitAssignment}
            onPostUpdateClick={() => navigate({ to: "/give-update" })}
          />
        )}
      </div>
    </>
  );
}
