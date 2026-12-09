import { Link } from "@tanstack/react-router";
import { MoveRight } from "lucide-react";

type AgentNotUploadedCardProps = {
  item: any;
};

// Shows one polling unit where the party agent has not uploaded results yet.
export function AgentNotUploadedCard({ item }: AgentNotUploadedCardProps) {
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
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group text-right"
        >
          <span>see your agent update</span>
          <MoveRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
        </Link>
      </div>
    </article>
  );
}
