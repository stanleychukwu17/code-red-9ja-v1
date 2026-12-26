import { Check, Phone, Users } from "lucide-react";
import { formatPhoneWithDashes } from "./PUAgentsContactModal";
import type { PreviewAgentSubmission } from "./ResultSheetPreviewDialog";

type PreviewAgentSubmissionsStripProps = {
  agents: PreviewAgentSubmission[];
  selectedAgentId?: string | number;
};

// Shows the bottom strip of agent submissions with media badges and quick switch action.
export function PreviewAgentSubmissionsStrip({ agents, selectedAgentId }: PreviewAgentSubmissionsStripProps) {
  if (agents.length === 0) return null;

  return (
    <section className="px-5 py-4 mb-6 border-t border-border bg-card space-y-3 shrink-0">
      <div className="flex items-center gap-2">
        <Users className="size-4 text-emerald-500 shrink-0" />
        <h3 className="text-sm font-semibold text-foreground">
          Agents at this PU
        </h3>
        <span className="text-xs text-muted-foreground tabular-nums">
          ({agents.length})
        </span>
      </div>

      <div className="flex flex-wrap gap-3">
        {agents.map((agent) => {
          const isSelected = selectedAgentId !== undefined && selectedAgentId === agent.id;

          return (
            <div
              key={agent.id}
              className={`inline-flex flex-col gap-2 rounded-md border px-4 py-2.5 shadow-xs transition-all ${isSelected
                ? "border-black bg-sidebar-mobile ring-1 ring-black"
                : "border-sidebar-mobile bg-sidebar-mobile/50"
                }`}
            >
              <div className="flex items-center gap-3">
                <img
                  src={agent.avatarUrl}
                  alt={agent.agentName}
                  className="size-12 rounded-full object-cover shrink-0"
                />

                <div className="min-w-0 space-y-0.5">
                  {agent.partyLabel && (
                    <p className="text-[10px] text-muted-foreground leading-none">
                      {agent.partyLabel}
                    </p>
                  )}
                  <p className="text-xs font-semibold text-foreground truncate">
                    {agent.agentName}
                  </p>
                  {agent.username && (
                    <p className="text-[11px] text-muted-foreground truncate leading-none">
                      @{agent.username}
                    </p>
                  )}
                  <div className="flex items-center gap-2 pt-1 text-[10px] text-muted-foreground">
                    {agent.hasImage && (
                      <span className="inline-flex items-center gap-1">
                        <Check className="size-3" />
                        uploaded image
                      </span>
                    )}
                    {agent.hasVideo && (
                      <span className="inline-flex items-center gap-1">
                        <Check className="size-3" />
                        uploaded video
                      </span>
                    )}
                  </div>
                  {agent.phones && agent.phones.length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5 pt-1">
                      {agent.phones.map((phone) => (
                        <a
                          key={phone}
                          href={`tel:${phone.replace(/\s+/g, "")}`}
                          className="inline-flex items-center gap-1 rounded-full border border-border bg-background px-2 py-0.5 text-[10px] font-medium text-foreground hover:text-primary transition-colors tabular-nums"
                        >
                          <Phone className="size-2.5 shrink-0 text-primary" />
                          <span>{formatPhoneWithDashes(phone)}</span>
                        </a>
                      ))}
                    </div>
                  )}
                </div>
              </div>

              {agent.onSelect && (
                <button
                  type="button"
                  onClick={agent.onSelect}
                  className="self-end rounded-lg bg-black px-3 py-1 text-[11px] font-semibold text-white hover:bg-black/85 transition-colors cursor-pointer"
                >
                  {isSelected ? "Viewing" : "See agent uploads"}
                </button>
              )}
            </div>
          );
        })}
      </div>
    </section >
  );
}
