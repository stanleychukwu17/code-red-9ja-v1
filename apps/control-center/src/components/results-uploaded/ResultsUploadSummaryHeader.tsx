import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import * as d3 from "d3";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getResultsUploadedSummary } from "#/lib/server/election-results";

type UploadStatItem = {
  label: string;
  value: number;
  color: string;
  isTotal?: boolean;
  excludeFromPie?: boolean;
};

const AGENT_UPLOAD_STATS: UploadStatItem[] = [
  { label: "365,000 Agents", value: 365000, color: "#94A3B8", isTotal: true },
  { label: "60,000 pu uploaded", value: 60000, color: "#00B8C9" },
  { label: "302,000 not uploaded", value: 302000, color: "#FF8A1E" },
  { label: "3,000 pu canceled/disrupted", value: 3000, color: "#C828E8" },
  { label: "10 results mismatch inec result", value: 10, color: "#A67C52", excludeFromPie: true },
];

const INEC_UPLOAD_STATS: UploadStatItem[] = [
  { label: "176,000 polling units", value: 176000, color: "#94A3B8", isTotal: true },
  { label: "145,000 results uploaded", value: 145000, color: "#00B8C9" },
  { label: "31,000 not uploaded", value: 31000, color: "#FF8A1E" },
  { label: "10 flagged with issues from inec", value: 10, color: "#A67C52", excludeFromPie: true },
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

function UploadDonutCard({
  title,
  stats,
  highlighted = false,
}: {
  title: string;
  stats: UploadStatItem[];
  highlighted?: boolean;
}) {
  return (
    <div className="lg:col-span-5 space-y-2.5">
      <h2 className="text-lg font-bold text-foreground px-1">{title}</h2>
      <div
        className={`rounded-2xl p-5 flex items-center gap-6 ${highlighted ? "bg-sidebar-softer/50" : ""
          }`}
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

  useQuery({
    queryKey: ["results-uploaded-summary", summaryFilters],
    queryFn: () =>
      fetchSummary({
        data: {
          ...summaryFilters,
          partyId: party?.id as number,
        },
      }),
    enabled: Boolean(party?.id && selectedGroup?.id),
  });

  return (
    <div className="grid grid-cols-13 gap-10 items-center">
      <UploadDonutCard
        title={`${displayParty} agents uploads`}
        stats={AGENT_UPLOAD_STATS}
      />

      <UploadDonutCard
        title="INEC officers uploads"
        stats={INEC_UPLOAD_STATS}
        highlighted
      />

      {/* Mismatch Callout */}
      <div className="lg:col-span-3 flex flex-col justify-center cursor-pointer group px-1">
        <div className="flex items-baseline gap-2">
          <span className="text-4xl sm:text-5xl font-bold tracking-tight text-[#FF3B30] tabular-nums">
            3500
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
    </div>
  );
}
