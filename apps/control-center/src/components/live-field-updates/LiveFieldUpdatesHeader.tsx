/**
 * Editorial header for the Live Field Updates feed view.
 */
export function LiveFieldUpdatesHeader() {
  return (
    <header className="flex flex-col gap-3 border-b border-border pb-4 sm:flex-row sm:items-end sm:justify-between">
      <div className="space-y-1.5">
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground">
          Live Field Updates
        </h1>
        <p className="text-xs sm:text-sm text-muted-foreground">
          Real-time polling unit reports, collation briefs, and supervisor dispatches.
        </p>
      </div>

      <div className="flex items-center gap-3 text-xs text-muted-foreground shrink-0">
        <span className="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-2.5 py-1 font-medium text-foreground">
          <span className="w-1 h-3 rounded-xs bg-primary" />
          36 States &amp; FCT
        </span>
        <span>Updated just now</span>
      </div>
    </header>
  );
}
