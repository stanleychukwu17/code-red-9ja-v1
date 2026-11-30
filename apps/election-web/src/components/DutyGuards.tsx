import { CalendarClock, Loader2, ShieldAlert } from "lucide-react";
import { PageHeader } from "#/components/Headers";
import { PageWrapper } from "#/components/Wrappers";
import { Button } from "@repo/ui/components/button";

export function AssignmentsLoadingScreen() {
  return (
    <div className="flex h-screen items-center justify-center">
      <Loader2 className="w-8 h-8 animate-spin text-emerald-500" />
    </div>
  );
}

export function NoActiveElectionGroup({ onBack }: { onBack?: () => void }) {
  return (
    <PageWrapper>
      {onBack && <PageHeader onBackClick={onBack} />}
      <div className="flex flex-col items-center justify-center px-6 py-16 text-center max-w-md mx-auto space-y-4">
        <div className="size-12 rounded-2xl bg-muted/60 text-muted-foreground flex items-center justify-center">
          <CalendarClock className="size-6" />
        </div>
        <div className="space-y-1.5">
          <h2 className="text-lg font-bold text-foreground">
            No Active Election Group
          </h2>
          <p className="text-sm text-muted-foreground">
            Please select an active election group from the dashboard to proceed.
          </p>
        </div>
        {onBack && (
          <Button variant="outline" onClick={onBack}>
            Back to Home
          </Button>
        )}
      </div>
    </PageWrapper>
  );
}

export function NoDutyAssignment({
  title = "No Duty Assignment Found",
  description = "You do not have an active polling unit or supervisor assignment for this election. This section is only accessible to accredited election personnel.",
  onBack,
}: {
  title?: string;
  description?: string;
  onBack: () => void;
}) {
  return (
    <PageWrapper>
      <PageHeader onBackClick={onBack} />
      <div className="flex flex-col items-center justify-center px-6 py-16 text-center max-w-md mx-auto space-y-4">
        <div className="size-12 rounded-2xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center">
          <ShieldAlert className="size-6" />
        </div>
        <div className="space-y-1.5">
          <h2 className="text-lg font-bold text-foreground">
            {title}
          </h2>
          <p className="text-sm text-muted-foreground">
            {description}
          </p>
        </div>
        <Button variant="outline" onClick={onBack}>
          Back to Home
        </Button>
      </div>
    </PageWrapper>
  );
}

export function DutyUnavailable({
  title = "Duty Unavailable",
  description = "This action is only available on election day.",
  onBack,
}: {
  title?: string;
  description?: string;
  onBack: () => void;
}) {
  return (
    <PageWrapper>
      <PageHeader onBackClick={onBack} />
      <div className="flex flex-col items-center justify-center px-6 py-16 text-center max-w-md mx-auto space-y-4">
        <div className="size-12 rounded-2xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center">
          <CalendarClock className="size-6" />
        </div>
        <div className="space-y-1.5">
          <h2 className="text-lg font-bold text-foreground">
            {title}
          </h2>
          <p className="text-sm text-muted-foreground">
            {description}
          </p>
        </div>
        <Button variant="outline" onClick={onBack}>
          Back to Home
        </Button>
      </div>
    </PageWrapper>
  );
}
