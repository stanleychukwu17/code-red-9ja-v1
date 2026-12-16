import type { ReactNode } from "react";
import { ResultsPageHeader } from "#/components/results-uploaded/ResultsPageHeader";
import { useElection } from "#/hooks/useElection";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";

type ResultAnalysisTabShellProps = {
  title: string;
  description: string;
  emptyPrompt: string;
  placeholderText: string;
  children?: ReactNode;
};

// Shared wrapper for Result Analysis tabs with location title and election guard.
export function ResultAnalysisTabShell({
  title,
  description,
  emptyPrompt,
  placeholderText,
  children,
}: ResultAnalysisTabShellProps) {
  const { selectedElection } = useElection();
  const { activeLocationLabel } = useOperationalFilters();

  return (
    <div className="space-y-4">
      <ResultsPageHeader
        title={`${title} (${activeLocationLabel})`}
        description={description}
      />

      {!selectedElection?.id ? (
        <div className="py-12 text-center text-sm text-red-600">
          {emptyPrompt}
        </div>
      ) : (
        children ?? (
          <div className="rounded-2xl border border-dashed border-border p-12 text-center text-sm text-muted-foreground">
            {placeholderText}
          </div>
        )
      )}
    </div>
  );
}
