import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { AlertTriangle, CheckCircle2, Clock, MoveRight } from "lucide-react";
import { useUserParty } from "#/hooks/useUserParty";
import { PUAgentsContactModal } from "./PUAgentsContactModal";

type InecNotUploadedCardProps = {
  item: any;
  inecElectionIdForThatYear?: string;
};

// Shows one polling unit missing an INEC result with location metadata and quick action links.
export function InecNotUploadedCard({ item, inecElectionIdForThatYear }: InecNotUploadedCardProps) {
  const [isAgentsModalOpen, setIsAgentsModalOpen] = useState(false);
  const { party } = useUserParty();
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
      <div className="flex flex-col divide-y divide-red-500/15 rounded-2xl bg-red-500/10 px-3 py-1">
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
      {/* Agent upload status */}
      <div
        className={`flex items-center gap-2.5 rounded-xl px-3 py-2 text-xs font-semibold ${item.agent_uploaded
          ? item.agent_pu_outcome === "disrupted"
            ? "bg-amber-500/10 text-amber-700 dark:text-amber-400"
            : item.agent_result_status === "disputed"
              ? "bg-coral/10 text-coral"
              : "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
          : "bg-sidebar-softer/50 text-red-600 dark:text-red-400"
          }`}
      >
        {party?.logo && (
          <div className="size-6 rounded-full bg-white border border-border/60 flex items-center justify-center shrink-0 p-0.5 overflow-hidden">
            <img
              src={party.logo}
              alt={party.short_name || "Party"}
              className="size-full object-cover rounded-full"
            />
          </div>
        )}
        <div className="flex items-center gap-1.5 min-w-0">
          {item.agent_uploaded ? (
            item.agent_pu_outcome === "disrupted" ? (
              <>
                <AlertTriangle className="size-3.5 shrink-0" />
                <span>Agent: Reported Disrupted</span>
              </>
            ) : item.agent_result_status === "disputed" ? (
              <>
                <AlertTriangle className="size-3.5 shrink-0" />
                <span>Agent: Uploaded (Flagged)</span>
              </>
            ) : (
              <>
                <CheckCircle2 className="size-3.5 shrink-0" />
                <span>Agent uploaded</span>
              </>
            )
          ) : (
            <>
              <Clock className="size-3.5 shrink-0" />
              <span>Agent not uploaded</span>
            </>
          )}
        </div>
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
        <button
          type="button"
          onClick={() => setIsAgentsModalOpen(true)}
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group text-right cursor-pointer"
        >
          <span>see agents at this pu</span>
          <MoveRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
        </button>
      </div>

      <PUAgentsContactModal
        open={isAgentsModalOpen}
        onOpenChange={setIsAgentsModalOpen}
        pollingUnitId={item.polling_unit_id ?? item.id}
        pollingUnitName={item.polling_unit_name}
        pollingUnitCode={item.polling_unit_code}
      />
    </article>
  );
}
