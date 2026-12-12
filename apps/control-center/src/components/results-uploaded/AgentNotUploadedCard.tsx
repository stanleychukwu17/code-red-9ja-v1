import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { AppAvatar } from "@repo/ui/components/avatar";
import { CheckCircle2, Clock, Loader2, MoveRight, Phone } from "lucide-react";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { getControlCenterPUAgents } from "#/lib/server/agents";

type AgentNotUploadedCardProps = {
  item: any;
};

type ContactListSectionProps = {
  title: string;
  people: any[];
  emptyText: string;
};

function ContactListSection({ title, people, emptyText }: ContactListSectionProps) {
  return (
    <div className="space-y-2">
      <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">{title}</p>
      {people.length === 0 ? (
        <p className="py-3 text-xs text-muted-foreground">{emptyText}</p>
      ) : (
        <div className="space-y-2.5">
          {people.map((person) => {
            const fullName = person.user_name || "Party Agent";
            const phones: string[] = person.phones?.length ? person.phones : person.phone ? [person.phone] : [];

            return (
              <div
                key={person.id ?? person.user_id}
                className="rounded-xl bg-sidebar-softer/70 p-3.5 space-y-2.5"
              >
                <div className="flex items-center gap-2.5">
                  <AppAvatar
                    src={person.avatar_url}
                    alt={fullName}
                    className="size-8 shrink-0 rounded-full"
                  />
                  <p className="text-sm font-semibold text-foreground">{fullName}</p>
                </div>
                {phones.length > 0 && (
                  <div className="flex flex-wrap gap-2 pl-10">
                    {phones.map((phone) => (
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
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

// Shows one polling unit where the party agent has not uploaded results yet.
export function AgentNotUploadedCard({ item }: AgentNotUploadedCardProps) {
  const [isAgentsModalOpen, setIsAgentsModalOpen] = useState(false);
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();

  const pollingUnitId = item.polling_unit_id ?? item.id;
  const electionGroupId = selectedGroup?.id;
  const partyId = party?.id;

  const fetchPUAgents = useServerFn(getControlCenterPUAgents);
  const { data: puAgentsRes, isLoading: isLoadingAgents } = useQuery({
    queryKey: ["pu-agents", electionGroupId, partyId, pollingUnitId],
    queryFn: () => fetchPUAgents({
      data: {
        partyId: partyId as number,
        electionGroupId: electionGroupId as number,
        pollingUnitId: pollingUnitId as number,
      },
    }),
    enabled: Boolean(isAgentsModalOpen && partyId && electionGroupId && pollingUnitId),
    staleTime: Infinity,
  });

  const agents: any[] = puAgentsRes?.data?.agents ?? [];
  const wardSupervisors: any[] = puAgentsRes?.data?.ward_supervisors ?? [];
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

      {/* if inec uploaded or not */}
      <div
        className={`flex items-center justify-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-semibold ${
          item.inec_uploaded
            ? "border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
            : "border-border bg-muted/50 text-muted-foreground"
        }`}
      >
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
          <div className="space-y-5 pt-1">
            {isLoadingAgents ? (
              <div className="py-8 flex justify-center">
                <Loader2 className="size-5 animate-spin text-muted-foreground" />
              </div>
            ) : (
              <>
                <ContactListSection
                  title="Polling Unit Agents"
                  people={agents}
                  emptyText="No agents assigned to this polling unit."
                />
                <ContactListSection
                  title="Ward Supervisors"
                  people={wardSupervisors}
                  emptyText="No ward supervisor assigned to this ward."
                />
              </>
            )}
          </div>
        </DialogContent>
      </Dialog>
    </article>
  );
}
