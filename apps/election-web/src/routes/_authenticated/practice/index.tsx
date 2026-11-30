import { useAssignments } from "#/hooks/useAssignments";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { Button } from "@repo/ui/components/button";
import { Construction } from "lucide-react";
import { PollingAgentPracticePage } from "./page-components/PollingAgentPracticePage";
import { NuqsAdapter } from "nuqs/adapters/tanstack-router";

export const Route = createFileRoute("/_authenticated/practice/")({
  component: RouteComponent,
});

function RouteComponent() {
  return <PracticeComingSoon />;
}

function PracticeComingSoon() {
  const navigate = useNavigate();

  return (
    <div className="min-h-[70vh] w-full max-w-125 mx-auto flex flex-col items-center justify-center px-6 text-center gap-4">
      <div className="size-14 rounded-2xl bg-amber-500/10 border border-amber-500/20 flex items-center justify-center text-amber-500">
        <Construction className="size-7" />
      </div>
      <div className="space-y-1.5">
        <h1 className="text-xl font-bold text-c-100">
          Practice page coming soon, still in development
        </h1>
        <p className="text-sm text-c-50">
          We are polishing the practice experience and will make it available shortly.
        </p>
      </div>
      <Button
        type="button"
        variant="secondary"
        className="mt-2 rounded-xl"
        onClick={() => navigate({ to: "/" })}
      >
        Back to Home
      </Button>
    </div>
  );
}

// Preserved practice route body for when the practice page is re-enabled
export function PracticeContent() {
  const { supervisorAssignment, pollingUnitAssignment } = useAssignments();

  if (supervisorAssignment) {
    if (supervisorAssignment.type === "state") {
      return <>State Supervisor</>;
    }
    if (supervisorAssignment.type === "lga") {
      return <>LGA Supervisor</>;
    }
    if (supervisorAssignment.type === "ward") {
      return <>Ward Supervisor</>;
    }
  }

  if (pollingUnitAssignment) {
    return (
      <NuqsAdapter>
        <PollingAgentPracticePage />
      </NuqsAdapter>
    );
  }

  return (
    <NuqsAdapter>
      <PollingAgentPracticePage />
    </NuqsAdapter>
  );
}
