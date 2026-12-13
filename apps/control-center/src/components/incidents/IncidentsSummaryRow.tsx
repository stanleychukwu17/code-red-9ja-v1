export type IncidentsSummaryData = {
  total_count: number;
  active_count: number;
  resolved_count: number;
};

export type TopIssueItem = {
  issue_option_id: number;
  issue_name: string;
  severity: string;
  issue_count: number;
};

type DonutSegment = {
  value: number;
  color: string;
};

function DonutRing({ segments, fallbackColor }: { segments: DonutSegment[]; fallbackColor: string }) {
  const total = segments.reduce((acc, s) => acc + s.value, 0);
  const radius = 34;
  const circumference = 2 * Math.PI * radius;

  if (total === 0) {
    return (
      <svg viewBox="0 0 88 88" className="size-24 shrink-0 -rotate-90">
        <circle
          cx="44"
          cy="44"
          r={radius}
          fill="none"
          stroke={fallbackColor}
          strokeWidth="14"
          strokeOpacity="0.25"
        />
      </svg>
    );
  }

  let offset = 0;
  return (
    <svg viewBox="0 0 88 88" className="size-24 shrink-0 -rotate-90">
      {segments.map((seg, idx) => {
        if (seg.value <= 0) return null;
        const dash = (seg.value / total) * circumference;
        const currentOffset = offset;
        offset += dash;
        return (
          <circle
            key={idx}
            cx="44"
            cy="44"
            r={radius}
            fill="none"
            stroke={seg.color}
            strokeWidth="14"
            strokeDasharray={`${dash} ${circumference - dash}`}
            strokeDashoffset={-currentOffset}
          />
        );
      })}
    </svg>
  );
}

const TOP_ISSUE_COLORS = ["#06b6d4", "#f97316", "#a855f7", "#a16207"];

type IncidentsSummaryRowProps = {
  locationLabel: string;
  summary?: IncidentsSummaryData;
  topIssues: TopIssueItem[];
};

/**
 * Top 3-column summary row for /incidents:
 * 1) Issues breakdown in current area, 2) Top 4 issues donut, 3) Active issues hero counter.
 */
export function IncidentsSummaryRow({
  locationLabel,
  summary,
  topIssues,
}: IncidentsSummaryRowProps) {
  const total = summary?.total_count ?? 0;
  const active = summary?.active_count ?? 0;
  const resolved = summary?.resolved_count ?? 0;

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 items-center">
      {/* Left: Issues in location */}
      <div className="space-y-3">
        <h2 className="text-sm font-bold text-foreground inline-block border-b-2 border-blue-500 pb-0.5">
          Issues in {locationLabel}
        </h2>
        <div className="flex items-center gap-5">
          <DonutRing
            fallbackColor="#a3e635"
            segments={[
              { value: active, color: "#f97316" },
              { value: resolved, color: "#a855f7" },
              { value: Math.max(0, total - active - resolved), color: "#06b6d4" },
            ]}
          />
          <div className="space-y-2 text-xs font-medium text-foreground">
            <div className="flex items-center gap-2">
              <span className="size-2.5 rounded-full bg-cyan-500 shrink-0" />
              <span className="tabular-nums">{total.toLocaleString()} total issues today</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="size-2.5 rounded-full bg-orange-500 shrink-0" />
              <span className="tabular-nums">{active.toLocaleString()} active issues ongoing</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="size-2.5 rounded-full bg-purple-500 shrink-0" />
              <span className="tabular-nums">{resolved.toLocaleString()} resolved issues so far</span>
            </div>
          </div>
        </div>
      </div>

      {/* Middle: Top Issues so far */}
      <div className="space-y-2">
        <h2 className="text-sm font-bold text-foreground">Top Issues so far</h2>
        <div className="rounded-2xl bg-muted/45 border border-border/50 p-4 flex items-center gap-5">
          <DonutRing
            fallbackColor="#0284c7"
            segments={topIssues.map((item, idx) => ({
              value: item.issue_count,
              color: TOP_ISSUE_COLORS[idx % TOP_ISSUE_COLORS.length],
            }))}
          />
          {topIssues.length === 0 ? (
            <p className="text-xs text-muted-foreground">No reported issues yet.</p>
          ) : (
            <div className="space-y-1.5 text-xs font-medium text-foreground min-w-0">
              {topIssues.map((item, idx) => (
                <div key={item.issue_option_id} className="flex items-center gap-2">
                  <span
                    className="size-2.5 rounded-full shrink-0"
                    style={{ backgroundColor: TOP_ISSUE_COLORS[idx % TOP_ISSUE_COLORS.length] }}
                  />
                  <span className="truncate" title={item.issue_name}>
                    {item.issue_name}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Right: Active Issues Hero Counter */}
      <div className="lg:justify-self-end space-y-1 min-w-[200px]">
        <div className="flex items-baseline gap-2">
          <span className="text-4xl font-black tabular-nums text-red-500">
            {active.toLocaleString()}
          </span>
          <span className="text-xs font-semibold text-red-500">Active</span>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-3xl font-black tracking-tight text-foreground">Issues</span>
          <span className="size-4 rounded-full bg-red-500 shrink-0" />
        </div>
        <div className="h-1.5 w-full rounded-full bg-linear-to-r from-foreground to-red-600" />
      </div>
    </div>
  );
}
