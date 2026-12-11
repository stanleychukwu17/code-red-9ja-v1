import { Award, CheckCircle2, XCircle } from "lucide-react";
import { useActiveParties } from "#/hooks/useActiveParties";
import type { PreviewPartyScore } from "./ResultSheetPreviewDialog";

type PreviewPartyScoresSidebarProps = {
  scores: PreviewPartyScore[];
};

// Shows the party-by-party vote bars and agent vs INEC comparison in the preview modal.
export function PreviewPartyScoresSidebar({ scores }: PreviewPartyScoresSidebarProps) {
  const { partyColorMap, partyLogoMap } = useActiveParties();
  const maxVotes = Math.max(
    ...scores.map((s) => Math.max(s.agentPartyVote ?? 0, s.inecPartyVote ?? 0)),
    1,
  );

  return (
    <aside className="w-full lg:w-[320px] xl:w-[360px] shrink-0 bg-card p-5 border-t lg:border-t-0 lg:border-l border-border space-y-5">
      <div>
        <h3 className="text-base font-semibold text-foreground inline-block border-b-2 border-emerald-400 pb-0.5">
          Parties scores
        </h3>
      </div>

      {scores.length === 0 ? (
        <p className="text-xs text-muted-foreground">No party scores extracted yet.</p>
      ) : (
        <div className="space-y-5">
          {scores.map((sc, idx) => {
            const primaryVotes = sc.agentPartyVote ?? sc.inecPartyVote ?? 0;
            const widthPct = Math.max(12, Math.round((primaryVotes / maxVotes) * 100));
            const badgeColor = sc.barColor || partyColorMap.get(sc.partyShortName.toUpperCase()) || "#10b981";
            const logoUrl = partyLogoMap.get(sc.partyShortName.toUpperCase());
            const hasBoth = sc.agentPartyVote !== undefined && sc.inecPartyVote !== undefined;
            const isMatch = hasBoth && sc.agentPartyVote === sc.inecPartyVote;

            return (
              <div key={sc.partyShortName} className="flex items-start gap-3">
                <img
                  src={logoUrl}
                  alt={sc.partyShortName}
                  className="size-10 rounded-full object-cover border border-border bg-muted shrink-0"
                />

                <div className="flex-1 min-w-0 space-y-1.5">
                  {idx === 0 && (
                    <span className="inline-flex items-center gap-1 rounded-md bg-emerald-500 px-2 py-0.5 text-[10px] font-semibold text-white">
                      <Award className="size-3" />
                      Leader
                    </span>
                  )}

                  <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                    <div
                      className="h-full rounded-full"
                      style={{ width: `${widthPct}%`, backgroundColor: badgeColor }}
                    />
                  </div>

                  <div className="flex items-center justify-between gap-2 text-[11px]">
                    {sc.agentPartyVote !== undefined && (
                      <div className="min-w-0">
                        <p className="text-[10px] text-muted-foreground">Your agent</p>
                        <p className="font-semibold text-foreground tabular-nums">
                          {sc.partyShortName} - {sc.agentPartyVote}
                        </p>
                      </div>
                    )}

                    {hasBoth && (
                      <span
                        className={`inline-flex items-center gap-1 text-[10px] font-semibold shrink-0 ${
                          isMatch ? "text-blue-600" : "text-red-600"
                        }`}
                      >
                        {isMatch ? (
                          <CheckCircle2 className="size-3" />
                        ) : (
                          <XCircle className="size-3" />
                        )}
                        {isMatch ? "matches" : "mismatch"}
                      </span>
                    )}

                    {sc.inecPartyVote !== undefined && (
                      <div className="min-w-0 text-right ml-auto">
                        <p className="text-[10px] text-muted-foreground">Inec upload</p>
                        <p className="font-semibold text-foreground tabular-nums">
                          {sc.partyShortName} - {sc.inecPartyVote}
                        </p>
                      </div>
                    )}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </aside>
  );
}
