import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { MoveRight, Phone } from "lucide-react";

type AgentNotUploadedCardProps = {
  item: any;
};

const MOCK_PU_AGENTS = [
  { id: 1, name: "Chinedu Okafor", phones: ["+234 803 412 8890", "+234 812 555 0194"] },
  { id: 2, name: "Amina Bello", phones: ["+234 809 774 3312"] },
];

// Shows one polling unit where the party agent has not uploaded results yet.
export function AgentNotUploadedCard({ item }: AgentNotUploadedCardProps) {
  const [isAgentsModalOpen, setIsAgentsModalOpen] = useState(false);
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

      <Dialog open={isAgentsModalOpen} onOpenChange={setIsAgentsModalOpen}>
        <DialogContent className="max-w-2xl w-[95vw] p-5 rounded-2xl bg-card border border-border">
          <DialogHeader className="space-y-1">
            <DialogTitle className="text-base font-bold text-foreground">
              Agents at {item.polling_unit_name}
            </DialogTitle>
            <p className="text-xs text-muted-foreground tabular-nums">
              PU Code: {item.polling_unit_code}
            </p>
          </DialogHeader>
          <div className="space-y-3 pt-1">
            {MOCK_PU_AGENTS.map((agent) => {
              const initials = agent.name
                .split(" ")
                .map((n) => n[0])
                .join("")
                .slice(0, 2)
                .toUpperCase();

              return (
                <div
                  key={agent.id}
                  className="rounded-xl bg-sidebar-softer/70 p-3.5 space-y-2.5"
                >
                  <div className="flex items-center gap-2.5">
                    <span className="size-8 rounded-full bg-primary/10 text-primary text-xs font-bold flex items-center justify-center shrink-0">
                      {initials}
                    </span>
                    <p className="text-sm font-semibold text-foreground">{agent.name}</p>
                  </div>
                  <div className="flex flex-wrap gap-2 pl-10">
                    {agent.phones.map((phone) => (
                      <a
                        key={phone}
                        href={`tel:${phone.replace(/\s+/g, "")}`}
                        className="inline-flex items-center gap-1.5 rounded-full border border-border bg-background px-3 py-1.5 text-xs font-semibold text-foreground hover:border-primary/40 hover:text-primary transition-colors tabular-nums"
                      >
                        <Phone className="size-3.5 shrink-0 text-primary" />
                        <span>{phone}</span>
                      </a>
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
        </DialogContent>
      </Dialog>
    </article>
  );
}
