import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { AppAvatar } from "@repo/ui/components/avatar";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Check, Copy, Loader2, Phone } from "lucide-react";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { getControlCenterPUAgents } from "#/lib/server/agents";

// Formats Nigerian E.164 (+2347031093799 -> +234-703-109-3799) or local (0703-109-3799) numbers for readability.
export function formatPhoneWithDashes(phone: string): string {
  const cleaned = phone.replace(/[\s-]+/g, "");
  if (/^\+2340\d{10}$/.test(cleaned)) {
    const rest = cleaned.slice(5);
    return `+234-${rest.slice(0, 3)}-${rest.slice(3, 6)}-${rest.slice(6)}`;
  }
  if (/^\+234\d{10}$/.test(cleaned)) {
    return `${cleaned.slice(0, 4)}-${cleaned.slice(4, 7)}-${cleaned.slice(7, 10)}-${cleaned.slice(10)}`;
  }
  if (/^2340\d{10}$/.test(cleaned)) {
    const rest = cleaned.slice(4);
    return `+234-${rest.slice(0, 3)}-${rest.slice(3, 6)}-${rest.slice(6)}`;
  }
  if (/^234\d{10}$/.test(cleaned)) {
    return `+${cleaned.slice(0, 3)}-${cleaned.slice(3, 6)}-${cleaned.slice(6, 9)}-${cleaned.slice(9)}`;
  }
  if (/^0\d{10}$/.test(cleaned)) {
    return `${cleaned.slice(0, 4)}-${cleaned.slice(4, 7)}-${cleaned.slice(7)}`;
  }
  if (/^\d{10}$/.test(cleaned)) {
    return `0${cleaned.slice(0, 3)}-${cleaned.slice(3, 6)}-${cleaned.slice(6)}`;
  }
  return phone;
}

type ContactListSectionProps = {
  title: string;
  people: any[];
  emptyText: string;
};

export function ContactListSection({ title, people, emptyText }: ContactListSectionProps) {
  const [copiedPhone, setCopiedPhone] = useState<string | null>(null);

  const handleCopy = (phone: string) => {
    navigator.clipboard?.writeText(phone);
    setCopiedPhone(phone);
    setTimeout(() => setCopiedPhone((prev) => (prev === phone ? null : prev)), 1500);
  };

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
                  <div className="min-w-0">
                    <p className="text-sm font-semibold text-foreground leading-tight">{fullName}</p>
                    <p className="text-xs text-muted-foreground truncate">@{person.username}</p>
                  </div>
                </div>
                {phones.length > 0 && (
                  <div className="flex flex-wrap gap-2 pl-10">
                    {phones.map((phone) => (
                      <div
                        key={phone}
                        className="inline-flex items-center gap-1.5 rounded-full border border-border bg-background pl-3 pr-1.5 py-1 text-xs font-semibold text-foreground tabular-nums"
                      >
                        <a
                          href={`tel:${phone.replace(/\s+/g, "")}`}
                          className="inline-flex items-center gap-1.5 hover:text-primary transition-colors"
                        >
                          <Phone className="size-3.5 shrink-0 text-primary" />
                          <span>{formatPhoneWithDashes(phone)}</span>
                        </a>
                        <button
                          type="button"
                          onClick={() => handleCopy(phone)}
                          title="Copy phone number"
                          className="p-1 rounded-full text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
                        >
                          {copiedPhone === phone ? (
                            <Check className="size-3 text-emerald-600" />
                          ) : (
                            <Copy className="size-3" />
                          )}
                        </button>
                      </div>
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

type PUAgentsContactModalProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  pollingUnitId?: number;
  pollingUnitName?: string;
  pollingUnitCode?: string;
};

// Displays a modal listing assigned polling unit agents and ward supervisors with callable phone numbers.
export function PUAgentsContactModal({
  open,
  onOpenChange,
  pollingUnitId,
  pollingUnitName,
  pollingUnitCode,
}: PUAgentsContactModalProps) {
  // Resolve active party and election group for scoping the PU lookup
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();

  const electionGroupId = selectedGroup?.id;
  const partyId = party?.id;

  // Lazy-fetch PU agents and ward supervisors only when the modal is opened
  const fetchPUAgents = useServerFn(getControlCenterPUAgents);
  const { data: puAgentsRes, isLoading: isLoadingAgents } = useQuery({
    queryKey: ["pu-agents", electionGroupId, partyId, pollingUnitId],
    queryFn: () =>
      fetchPUAgents({
        data: {
          partyId: partyId as number,
          electionGroupId: electionGroupId as number,
          pollingUnitId: pollingUnitId as number,
        },
      }),
    enabled: Boolean(open && partyId && electionGroupId && pollingUnitId),
    staleTime: Infinity,
  });

  // Extract both contact lists with safe empty-array fallbacks
  const agents: any[] = puAgentsRes?.data?.agents ?? [];
  const wardSupervisors: any[] = puAgentsRes?.data?.ward_supervisors ?? [];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl w-[95vw] p-5 rounded-2xl bg-card border border-border">
        <DialogHeader className="space-y-1">
          <DialogTitle className="text-base font-bold text-foreground">
            Agents at {pollingUnitName}
          </DialogTitle>
          <p className="text-xs text-muted-foreground tabular-nums">
            PU Code: {pollingUnitCode}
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
  );
}
