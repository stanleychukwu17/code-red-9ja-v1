import { Link } from "@tanstack/react-router";
import { MoveRight } from "lucide-react";

type InecNotUploadedCardProps = {
  item: any;
  inecElectionIdForThatYear?: string;
};

// Shows one polling unit missing an INEC result with location metadata and quick action links.
export function InecNotUploadedCard({ item, inecElectionIdForThatYear }: InecNotUploadedCardProps) {
  const irevUrl =
    inecElectionIdForThatYear && item.inec_lga_id && item.inec_ward_id
      ? `https://www.inecelectionresults.ng/elections/${inecElectionIdForThatYear}/context/pus/lga/${item.inec_lga_id}/ward/${item.inec_ward_id}`
      : null;

  const metadataRows = [
    { label: "State", value: item.state_name },
    { label: "LGA", value: item.lga_name },
    { label: "Ward", value: item.ward_name },
    { label: "PU", value: item.polling_unit_name },
    { label: "PU Code", value: item.polling_unit_code, tabular: true },
  ];

  return (
    <article className="space-y-4 w-50">
      {/* Location Metadata Strip */}
      <div className="flex flex-col divide-y divide-red-500/15 rounded-2xl border border-red-500/20 bg-red-500/10 px-3 py-1">
        {metadataRows.map((row) => (
          <div key={row.label} className="flex items-center justify-between gap-2 py-2">
            <p className="text-[11px] text-muted-foreground">{row.label}</p>
            <p
              className={`text-xs font-semibold text-foreground truncate ${row.tabular ? "tabular-nums" : ""}`}
            >
              {row.value}
            </p>
          </div>
        ))}
      </div>
      <div className="flex flex-col items-end gap-1.5 px-1">
        {irevUrl && (
          <a
            href={irevUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group"
          >
            <span>see it on irev</span>
            <MoveRight className="size-3.5 transition-transform group-hover:translate-x-0.5" />
          </a>
        )}
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group text-right"
        >
          <span>see agent update</span>
          <MoveRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
        </Link>
      </div>
    </article>
  );
}
