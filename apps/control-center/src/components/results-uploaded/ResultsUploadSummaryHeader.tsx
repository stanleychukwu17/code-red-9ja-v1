import { useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import * as d3 from "d3";
import { RefreshCw } from "lucide-react";
import { Button } from "@repo/ui/components/button";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_REFETCH_INTERVAL_MS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getResultsUploadedSummary } from "#/lib/server/election-results";

type UploadStatItem = {
  label: string;
  value: number;
  color: string;
  isTotal?: boolean;
  excludeFromPie?: boolean;
};

const AGENT_UPLOAD_STATS: UploadStatItem[] = [
  { label: "0 Agents", value: 0, color: "#94A3B8", isTotal: true },
  { label: "0 pu uploaded", value: 0, color: "#00B8C9" },
  { label: "0 not uploaded", value: 0, color: "#FF8A1E" },
  { label: "0 pu canceled/disrupted", value: 0, color: "#C828E8" },
  { label: "0 flagged with issues", value: 0, color: "#EF4444", excludeFromPie: true },
  { label: "0 results mismatch inec result", value: 0, color: "#A67C52", excludeFromPie: true },
];

const INEC_UPLOAD_STATS: UploadStatItem[] = [
  { label: "0 polling units", value: 0, color: "#94A3B8", isTotal: true },
  { label: "0 results uploaded", value: 0, color: "#00B8C9" },
  { label: "0 not uploaded", value: 0, color: "#FF8A1E" },
  { label: "0 flagged with issues from inec", value: 0, color: "#A67C52", excludeFromPie: true },
  { label: "0 disrupted but inec uploaded", value: 0, color: "#ff4757", excludeFromPie: true },
];

function D3DonutChart({ stats }: { stats: UploadStatItem[] }) {
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);

  // Chart width and ring sizes
  const size = 180;
  const radius = size / 2;
  const innerRadius = 56;
  const outerRadius = 82;

  // Pick the total row and the rows to draw as slices
  const totalItem = useMemo(() => stats.find((s) => s.isTotal), [stats]);
  const sliceStats = useMemo(
    () => stats.filter((s) => !s.isTotal && !s.excludeFromPie),
    [stats],
  );

  // Turn numbers into donut slice shapes
  const arcs = useMemo(() => {
    const pie = d3
      .pie<UploadStatItem>()
      .value((d) => d.value)
      .sort(null)
      .padAngle(0.02);

    const arcGenerator = d3
      .arc<d3.PieArcDatum<UploadStatItem>>()
      .innerRadius(innerRadius)
      .outerRadius(outerRadius)
      .cornerRadius(4);

    return pie(sliceStats).map((datum) => ({
      datum,
      path: arcGenerator(datum) ?? "",
    }));
  }, [sliceStats]);

  // Show the hovered slice, or the total by default
  const activeItem = hoveredIndex !== null ? sliceStats[hoveredIndex] : totalItem;

  return (
    <div className="relative size-45 shrink-0 flex items-center justify-center">
      <svg
        viewBox={`0 0 ${size} ${size}`}
        className="size-full overflow-visible"
        role="img"
        aria-label="Upload breakdown donut chart"
      >
        <g transform={`translate(${radius}, ${radius})`}>
          {arcs.map(({ datum, path }, idx) => {
            const isHovered = hoveredIndex === idx;
            return (
              <path
                key={datum.data.label}
                d={path}
                fill={datum.data.color}
                opacity={hoveredIndex === null || isHovered ? 1 : 0.45}
                className="transition-all duration-150 cursor-pointer"
                transform={isHovered ? "scale(1.04)" : undefined}
                onMouseEnter={() => setHoveredIndex(idx)}
                onMouseLeave={() => setHoveredIndex(null)}
              />
            );
          })}
        </g>
      </svg>

      {activeItem && (
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center px-6 text-center">
          <span className="text-sm font-bold text-foreground tabular-nums leading-tight">
            {activeItem.value.toLocaleString()}
          </span>
          <span className="text-[10px] text-muted-foreground line-clamp-2 leading-tight mt-0.5">
            {activeItem.label}
          </span>
        </div>
      )}
    </div>
  );
}

type UploadDonutCardProps = {
  title: string;
  stats: UploadStatItem[];
  highlighted?: boolean;
};

// Shows one donut chart card with its title and list of numbers.
function UploadDonutCard({ title, stats, highlighted = false }: UploadDonutCardProps) {
  return (
    <div className="col-span-5 space-y-2.5 mt-5">
      <h2 className="text-lg font-bold text-foreground px-1 py-2">{title}</h2>
      <div
        className={`rounded-2xl p-5 flex items-center gap-6 ${highlighted ? "bg-sidebar-softer/50" : ""}`}
      >
        <D3DonutChart stats={stats} />
        <ul className="space-y-4 text-sm font-medium text-foreground">
          {stats.map((item) => (
            <li key={item.label} className="flex items-center gap-2.5">
              <span
                className="size-2.5 rounded-full shrink-0"
                style={{ backgroundColor: item.color }}
              />
              <span>{item.label}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}

/**
 * 3-panel summary header showing party agent uploads, INEC uploads, and mismatch count.
 */
export function ResultsUploadSummaryHeader({ displayParty }: { displayParty: string }) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, selectorType, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId, pollingUnitId, resultType } = useOperationalFilters();

  // All the filter choices to send to the server.
  const summaryFilters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    officeId: selectedElection?.office_id,
    resultType,
    stateId,
    selectorType,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  };
  const fetchSummary = useServerFn(getResultsUploadedSummary);

  // Ask the server for the summary numbers when party and election group are ready.
  const { data: summaryResponse } = useQuery({
    queryKey: [...QUERY_KEYS.resultsUploaded.summary, summaryFilters],
    queryFn: () => fetchSummary({
      data: { ...summaryFilters, partyId: party?.id as number },
    }),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
    refetchInterval: RESULTS_REFETCH_INTERVAL_MS,
  });
  const summary = summaryResponse?.data;

  // Put real numbers and labels into a chart list
  const buildUploadStats = (defaults: UploadStatItem[], values: number[], suffixes: string[]): UploadStatItem[] => defaults.map((item, idx) => {
    const count = values[idx] ?? 0;
    return {
      ...item,
      label: `${count.toLocaleString()} ${suffixes[idx]}`,
      value: count,
    };
  });

  // Build the list for the party agents chart
  const agentUploadStats = useMemo<UploadStatItem[]>(() => {
    if (!summary) {
      return AGENT_UPLOAD_STATS;
    }

    return buildUploadStats(
      AGENT_UPLOAD_STATS,
      [
        summary.total_party_agents ?? 0,
        summary.uploaded_count ?? 0,
        summary.not_uploaded_count ?? 0,
        summary.disrupted_count ?? 0,
        summary.agents_flagged_count ?? 0,
        summary.inec_mismatch_count ?? 0,
      ],
      [
        "Agents",
        "pu uploaded",
        "not uploaded",
        "pu canceled/disrupted",
        "flagged with issues",
        "results mismatch inec result",
      ],
    );
  }, [summary]);

  // Build the list for the INEC officers chart
  const inecUploadStats = useMemo<UploadStatItem[]>(() => {
    if (!summary) {
      return INEC_UPLOAD_STATS;
    }

    return buildUploadStats(
      INEC_UPLOAD_STATS,
      [
        summary.total_polling_units ?? 0,
        summary.inec_uploaded_count ?? 0,
        summary.inec_not_uploaded_count ?? 0,
        summary.inec_flagged_count ?? 0,
        summary.disrupted_inec_uploaded_count ?? 0,
      ],
      [
        "polling units",
        "results uploaded",
        "not uploaded",
        "flagged with issues from inec",
        "disrupted but inec uploaded",
      ],
    );
  }, [summary]);

  // Query client and spinner state for the manual refresh button
  const queryClient = useQueryClient();
  const [isRefreshing, setIsRefreshing] = useState(false);

  // Mark all results-uploaded queries stale and refetch only the currently mounted summary and active tab
  const handleRefresh = async () => {
    if (isRefreshing) return;
    setIsRefreshing(true);
    try {
      await Promise.all(
        Object.values(QUERY_KEYS.resultsUploaded).map((queryKey) =>
          queryClient.invalidateQueries({ queryKey, refetchType: "active" }),
        ),
      );
    } finally {
      setIsRefreshing(false);
    }
  };

  return (
    <div className="space-y-3">
      <div className="flex justify-end">
        <Button
          type="button"
          variant="black"
          onClick={handleRefresh}
          disabled={isRefreshing}
          className="gap-1.5 rounded-lg h-8 px-3 text-xs"
        >
          <RefreshCw className={`size-3.5 ${isRefreshing ? "animate-spin" : ""}`} />
          <span>Refresh Results</span>
        </Button>
      </div>

      <div className="grid grid-cols-13 gap-10 items-center">
        <UploadDonutCard
          title={`${displayParty} agents uploads`}
          stats={agentUploadStats}
        />

        <UploadDonutCard
          title="INEC officers uploads"
          stats={inecUploadStats}
          highlighted
        />

        {/* Mismatch & INEC Flagged Callout */}
        <div className="col-span-3 flex flex-col justify-center gap-4 px-1">
          <div className="mt-10 flex flex-col justify-center cursor-pointer group">
            <div className="flex items-baseline gap-2">
              <span className="text-4xl sm:text-5xl font-bold tracking-tight text-[#FF3B30] tabular-nums">
                {(summary?.inec_mismatch_count ?? 0).toLocaleString()}
              </span>
              <span className="text-xs font-semibold text-[#FF3B30]">
                results
              </span>
            </div>
            <span className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground mt-0.5">
              Mismatch
            </span>
            <div className="mt-2 h-1.5 w-full max-w-44 rounded-full bg-linear-to-r from-foreground to-[#D80000]" />
          </div>

          <div className="flex items-baseline gap-2">
            <span className="text-3xl font-bold tracking-tight text-coral tabular-nums">
              {(summary?.inec_flagged_count ?? 0).toLocaleString()}
            </span>
            <span className="text-xs font-semibold text-muted-foreground">
              INEC results flagged
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
