import { Loader2 } from "lucide-react";

// Message shown when no election is picked or none exist
export function ResultFiguresElectionRequired({ hasElections }: { hasElections: boolean }) {
  return (
    <div className="rounded-2xl border border-destructive/25 bg-destructive/10 p-6 text-center">
      <p className="text-sm font-medium text-destructive">
        {hasElections
          ? "Please select an election above to view the result uploaded."
          : "No eligible elections found for your assignment."}
      </p>
    </div>
  );
}

// Message shown when no area is picked yet
export function ResultFiguresMissingScope({ missingScopeLabel, formType }: { missingScopeLabel: string; formType?: string }) {
  const article = missingScopeLabel === "LGA" ? "an" : "a";
  const targetLabel = formType ? `its ${formType} sheet` : "result figures";
  return (
    <div className="rounded-2xl border border-border bg-card p-8 text-center">
      <p className="text-sm text-muted-foreground">
        Select {article} {missingScopeLabel} above to view {targetLabel}.
      </p>
    </div>
  );
}

// Spinner shown while loading result totals
export function ResultFiguresLoading() {
  return (
    <div className="flex items-center justify-center gap-2 rounded-2xl border border-border bg-card p-10 text-muted-foreground">
      <Loader2 className="size-4 animate-spin" />
      <span className="text-sm">Loading result figures...</span>
    </div>
  );
}

// Error box shown when loading fails
export function ResultFiguresError({ message }: { message?: string }) {
  return (
    <div className="rounded-2xl border border-destructive/25 bg-destructive/10 p-6 text-center">
      <p className="text-sm font-medium text-destructive">
        {message || "Failed to load result figures"}
      </p>
    </div>
  );
}

type ResultFiguresEmptyProps = {
  isRollup?: boolean;
  scopeType?: string;
  formType?: string;
  missingScopeLabel: string;
};

// Message shown when no result has been uploaded yet
export function ResultFiguresEmpty({ isRollup, scopeType, formType, missingScopeLabel }: ResultFiguresEmptyProps) {
  return (
    <div className="rounded-2xl border border-border bg-card p-8 text-center space-y-1">
      <p className="text-sm font-semibold text-foreground">No result uploaded yet</p>
      <p className="text-xs text-muted-foreground">
        {isRollup
          ? `Once polling unit EC8A sheets are uploaded and rolled up for this ${scopeType ?? missingScopeLabel}, the totals will appear here.`
          : `Once a ${formType ?? "result"} sheet is uploaded and extracted for this ${missingScopeLabel}, the totals will appear here.`}
      </p>
    </div>
  );
}
