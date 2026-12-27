import { useState } from "react";
import { CheckCircle2, Clock, MoveRight } from "lucide-react";
import type { CollationAreaNotUploadedRow } from "#/lib/server/election-results";
import type { CollationFormType } from "./CollationResultsTabView";
import { CollationSupervisorsContactModal } from "./CollationSupervisorsContactModal";

type CollationAreaNotUploadedCardProps = {
  item: CollationAreaNotUploadedRow;
  formType: CollationFormType;
};

// Displays one Ward, LGA, or State that has not uploaded its collation sheet yet,
// styled similarly to AgentNotUploadedCard with EC8A rollup progress indicators.
export function CollationAreaNotUploadedCard({ item, formType }: CollationAreaNotUploadedCardProps) {
  const [isSupervisorsModalOpen, setIsSupervisorsModalOpen] = useState(false);

  const unitLabel = formType === "EC8B" ? "Ward" : formType === "EC8C" ? "LGA" : "State";
  const ctaLabel = formType === "EC8B" ? "See ward supervisors" : formType === "EC8C" ? "See LGA supervisors" : "See state supervisors";

  // Small text under the popup title
  const modalSubtitle = formType === "EC8B"
    ? [item.lga_name, item.state_name].filter(Boolean).join(" • ")
    : formType === "EC8C"
      ? item.state_name
      : `${formType} State Collation`;

  // Area details shown in the card
  const metadataRows = [
    { label: "State", value: item.state_name },
    ...(formType === "EC8B" ? [{ label: "LGA", value: item.lga_name }] : []),
    ...(formType !== "EC8D" ? [{ label: unitLabel, value: item.unit_name }] : []),
    { label: "Total PUs", value: item.total_pus.toLocaleString(), tabular: true },
  ];

  const agentReady = item.total_pus > 0 && item.agent_ec8a_uploaded >= item.total_pus;
  const hasAgentRollups = item.agent_ec8a_uploaded > 0;
  const hasInecRollups = item.inec_ec8a_uploaded > 0;

  return (
    <article className="space-y-3 rounded-2xl border border-red-500/20 bg-card p-3.5 shadow-xs">
      {/* Location Metadata Strip */}
      <div className="flex flex-col divide-y divide-red-500/15 rounded-xl bg-red-500/10 px-3 py-1">
        {metadataRows.map((row) => (
          <div key={row.label} className="flex items-center justify-between gap-2 py-2">
            <p className="text-[11px] text-muted-foreground shrink-0">{row.label}</p>
            <p
              className={`text-xs font-semibold text-foreground truncate text-right ${row.tabular ? "tabular-nums" : ""}`}
            >
              {row.value || "—"}
            </p>
          </div>
        ))}
      </div>

      {/* EC8A Rollup Progress Indicators */}
      <div className="space-y-1.5">
        <div
          className={`flex items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-xs font-medium ${agentReady
            ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
            : hasAgentRollups
              ? "bg-amber-500/10 text-amber-700 dark:text-amber-400"
              : "bg-muted/60 text-red-700 dark:text-red-400"
            }`}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            {agentReady ? (
              <CheckCircle2 className="size-3.5 shrink-0" />
            ) : (
              <Clock className="size-3.5 shrink-0" />
            )}
            <span className="truncate">Agent EC8A</span>
          </div>
          <span className="font-bold tabular-nums shrink-0">
            {item.agent_ec8a_uploaded.toLocaleString()} / {item.total_pus.toLocaleString()}
          </span>
        </div>

        <div
          className={`flex items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-xs font-medium ${hasInecRollups
            ? "bg-cyan-500/10 text-cyan-700 dark:text-cyan-400"
            : "bg-muted/60 text-muted-foreground"
            }`}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            <img
              src="https://upload.wikimedia.org/wikipedia/commons/b/bc/Coat_of_arms_of_Nigeria.svg"
              alt="INEC"
              className="size-3.5 object-contain shrink-0"
            />
            <span className="truncate">INEC EC8A</span>
          </div>
          <span className="font-bold tabular-nums shrink-0">
            {item.inec_ec8a_uploaded.toLocaleString()} / {item.total_pus.toLocaleString()}
          </span>
        </div>
      </div>

      {/* Badge and button to view supervisors */}
      <div className="flex items-center justify-between gap-2 px-0.5 text-[11px]">
        <span className="inline-flex items-center gap-1 rounded-full border border-red-500/20 bg-red-500/10 px-2 py-0.5 font-semibold text-red-700 dark:text-red-400 shrink-0">
          {formType} Not Uploaded
        </span>
        <button
          type="button"
          onClick={() => setIsSupervisorsModalOpen(true)}
          className="inline-flex items-center gap-1 text-xs font-semibold text-primary hover:underline group cursor-pointer"
        >
          <span>{ctaLabel}</span>
          <MoveRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
        </button>
      </div>

      {/* Popup showing supervisors to contact */}
      {isSupervisorsModalOpen && (
        <CollationSupervisorsContactModal
          open={isSupervisorsModalOpen}
          onOpenChange={setIsSupervisorsModalOpen}
          formType={formType}
          scopeId={item.scope_id}
          unitName={item.unit_name || item.state_name}
          subtitle={modalSubtitle}
          stateId={item.state_id}
          lgaId={item.lga_id}
        />
      )}
    </article>
  );
}
