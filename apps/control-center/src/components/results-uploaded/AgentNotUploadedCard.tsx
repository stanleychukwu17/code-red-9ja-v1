import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { CheckCircle2, Clock, MoveRight } from "lucide-react";
import { PUAgentsContactModal } from "./PUAgentsContactModal";

type AgentNotUploadedCardProps = {
  item: any;
};

// Shows one polling unit where the party agent has not uploaded results yet.
export function AgentNotUploadedCard({ item }: AgentNotUploadedCardProps) {
  const [isAgentsModalOpen, setIsAgentsModalOpen] = useState(false);

  const pollingUnitId = item.polling_unit_id ?? item.id;
  const metadataRows = [
    { label: "State", value: item.state_name },
    { label: "LGA", value: item.lga_name },
    { label: "Ward", value: item.ward_name },
    { label: "PU", value: item.polling_unit_name },
    { label: "PU Code", value: item.polling_unit_code, tabular: true },
  ];

  return (
    <article className="space-y-4 w-50 mb-5">
      {/* Location Metadata Strip */}
      <div className="flex flex-col divide-y divide-red-500/15 rounded-2xl  bg-red-500/10 px-3 py-1">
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

      {/* if inec uploaded or not */}
      <div
        className={`flex items-center gap-2 rounded-lg px-2.5 py-2 text-xs font-medium ${item.inec_uploaded
            ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
            : "bg-muted/60 text-red-600 dark:text-red-400"
          }`}
      >
        <div className="size-5 rounded-full bg-background/80 flex items-center justify-center shrink-0 p-0.5">
          <img
            src="https://upload.wikimedia.org/wikipedia/commons/b/bc/Coat_of_arms_of_Nigeria.svg"
            alt="INEC"
            className="size-full object-contain"
          />
        </div>
        <div className="flex items-center gap-1.5 min-w-0">
          {item.inec_uploaded ? (
            <>
              <CheckCircle2 className="size-3.5 shrink-0" />
              <span>INEC uploaded</span>
            </>
          ) : (
            <>
              <Clock className="size-3.5 shrink-0" />
              <span>INEC not uploaded</span>
            </>
          )}
        </div>
      </div>

      <div className="flex flex-col items-end gap-2 px-1">
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline group text-right"
        >
          <span>see agents update</span>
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
        pollingUnitId={pollingUnitId}
        pollingUnitName={item.polling_unit_name}
        pollingUnitCode={item.polling_unit_code}
      />
    </article>
  );
}
