import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Loader2 } from "lucide-react";
import { ContactListSection } from "#/components/results-uploaded/PUAgentsContactModal";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { getCollationSupervisors } from "#/lib/server/election-results";
import type { CollationFormType } from "./CollationResultsTabView";

type CollationSupervisorsContactModalProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  formType: CollationFormType;
  scopeId: number;
  unitName: string;
  subtitle?: string;
  stateId?: number;
  lgaId?: number;
};

const LABELS = {
  EC8B: {
    title: "Ward Supervisors",
    empty: "No ward supervisor assigned to this ward.",
    parentTitle: "LGA Supervisors (Escalation)",
    parentEmpty: "No LGA supervisor assigned to this LGA.",
  },
  EC8C: {
    title: "LGA Supervisors",
    empty: "No LGA supervisor assigned to this LGA.",
    parentTitle: "State Supervisors (Escalation)",
    parentEmpty: "No state supervisor assigned to this state.",
  },
  EC8D: {
    title: "State Supervisors",
    empty: "No state supervisor assigned to this state.",
    parentTitle: "",
    parentEmpty: "",
  },
} as const;

// Displays a modal listing assigned supervisors (and next-tier escalation contacts) for a missing collation area.
export function CollationSupervisorsContactModal({
  open,
  onOpenChange,
  formType,
  scopeId,
  unitName,
  subtitle,
  stateId,
  lgaId,
}: CollationSupervisorsContactModalProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();

  const electionGroupId = selectedGroup?.id;
  const partyId = party?.id;
  const label = LABELS[formType];

  // Lazy-fetch assigned supervisors and next-tier escalation contacts only when the modal is opened
  const fetchSupervisors = useServerFn(getCollationSupervisors);
  const { data: res, isLoading } = useQuery({
    queryKey: ["collation-supervisors", electionGroupId, partyId, formType, scopeId],
    queryFn: () => fetchSupervisors({
      data: {
        partyId: partyId as number,
        electionGroupId: electionGroupId as number,
        formType,
        scopeId,
        stateId,
        lgaId,
      },
    }),
    enabled: Boolean(open && partyId && electionGroupId && scopeId),
    staleTime: Infinity,
  });

  const supervisors: any[] = res?.data?.supervisors ?? [];
  const parentSupervisors: any[] = res?.data?.parent_supervisors ?? [];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl w-[95vw] p-5 rounded-2xl bg-card border border-border">
        <DialogHeader className="space-y-1">
          <DialogTitle className="text-base font-bold text-foreground">
            Supervisors for {unitName}
          </DialogTitle>
          {subtitle && (
            <p className="text-xs text-muted-foreground">{subtitle}</p>
          )}
        </DialogHeader>

        <div className="space-y-5 pt-1">
          {isLoading ? (
            <div className="py-8 flex justify-center">
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            </div>
          ) : (
            <>
              <ContactListSection
                title={label.title}
                people={supervisors}
                emptyText={label.empty}
              />
              {formType !== "EC8D" && (
                <ContactListSection
                  title={label.parentTitle}
                  people={parentSupervisors}
                  emptyText={label.parentEmpty}
                />
              )}
            </>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
