import {
  AssignmentsLoadingScreen,
  NoActiveElectionGroup,
  NoDutyAssignment,
  DutyUnavailable,
} from "#/components/DutyGuards";

export { AssignmentsLoadingScreen, NoActiveElectionGroup };

export function ResultUploadUnavailable({ onBack }: { onBack: () => void }) {
  return (
    <DutyUnavailable
      title="Result Upload Unavailable"
      description="You can only upload election results on election day."
      onBack={onBack}
    />
  );
}

export function NoEligibleElections({ onBack }: { onBack: () => void }) {
  return (
    <NoDutyAssignment
      title="No Eligible Elections"
      description="No eligible elections were found under your watch for this assignment."
      onBack={onBack}
    />
  );
}
