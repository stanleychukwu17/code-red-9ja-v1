type ResultsPageHeaderProps = {
  title: string;
  description: string;
  shownCount?: number;
  totalCount?: number;
};

// Renders the title, subtitle, and optional result counts for results-uploaded pages.
export function ResultsPageHeader({
  title,
  description,
  shownCount,
  totalCount,
}: ResultsPageHeaderProps) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 className="text-2xl font-black text-foreground">{title}</h1>
        <p className="text-xs text-muted-foreground mt-1">{description}</p>
      </div>

      {totalCount !== undefined && (
        <div className="flex flex-col items-end text-right mr-5">
          <span className="text-sm font-bold text-foreground tabular-nums">
            {totalCount.toLocaleString()} found
          </span>
          {shownCount !== undefined && (
            <span className="text-xs text-muted-foreground tabular-nums">
              Showing {shownCount.toLocaleString()} / {totalCount.toLocaleString()}
            </span>
          )}
        </div>
      )}
    </div>
  );
}
