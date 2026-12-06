const AGENT_UPLOAD_STATS = [
  { label: "365,000 Agents", dotClass: "bg-[#00B8C9]" },
  { label: "20,000 pu uploaded", dotClass: "bg-[#FF8A1E]" },
  { label: "3,000 pu canceled/disrupted", dotClass: "bg-[#C828E8]" },
  { label: "10 results mismatch inec result", dotClass: "bg-[#A67C52]" },
];

const INEC_UPLOAD_STATS = [
  { label: "176,000 polling units", dotClass: "bg-[#00B8C9]" },
  { label: "145,000 results uploaded", dotClass: "bg-[#FF8A1E]" },
  { label: "3,000 not uploaded", dotClass: "bg-[#C828E8]" },
  { label: "10 flagged with issues from inec", dotClass: "bg-[#A67C52]" },
];

function DonutRing({ strokeColor }: { strokeColor: string }) {
  return (
    <svg viewBox="0 0 100 100" className="size-45 shrink-0" aria-hidden="true">
      <circle
        cx="50"
        cy="50"
        r="38"
        fill="none"
        stroke={strokeColor}
        strokeWidth="16"
      />
    </svg>
  );
}

type UploadStatItem = {
  label: string;
  dotClass: string;
};

function UploadDonutCard({
  title,
  strokeColor,
  stats,
  highlighted = false,
}: {
  title: string;
  strokeColor: string;
  stats: UploadStatItem[];
  highlighted?: boolean;
}) {
  return (
    <div className="lg:col-span-5 space-y-2.5">
      <h2 className="text-lg font-bold text-foreground px-1">{title}</h2>
      <div
        className={`rounded-2xl p-5 flex items-center gap-6 ${
          highlighted ? "bg-sidebar-softer/50" : ""
        }`}
      >
        <DonutRing strokeColor={strokeColor} />
        <ul className="space-y-4 text-sm font-medium text-foreground">
          {stats.map((item) => (
            <li key={item.label} className="flex items-center gap-2.5">
              <span className={`size-2.5 rounded-full shrink-0 ${item.dotClass}`} />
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
  return (
    <div className="grid grid-cols-13 gap-10 items-center">
      <UploadDonutCard
        title={`${displayParty} agents uploads`}
        strokeColor="#9BFF4D"
        stats={AGENT_UPLOAD_STATS}
      />

      <UploadDonutCard
        title="INEC officers uploads"
        strokeColor="#0080FF"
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
