import { ArrowRight, Award } from "lucide-react";

export type UploadSummaryResultItem = {
  party: string;
  partyColor: string;
  barColor: string;
  votes: number;
  candidate: string;
  isLeader?: boolean;
};

type UploadSummaryCardProps = {
  title: string;
  linkLabel: string;
  results: UploadSummaryResultItem[];
};

export function UploadSummaryCard({ title, linkLabel, results }: UploadSummaryCardProps) {
  const maxVotes = Math.max(...results.map((r) => r.votes), 1);

  return (
    <section className="space-y-3">
      <h3 className="text-sm sm:text-base font-bold text-foreground px-1">{title}</h3>
      <div className="rounded-2xl bg-muted/60 p-4">
        <div className="space-y-4">
          {results.map((row) => {
            const widthPct = Math.max(12, Math.round((row.votes / maxVotes) * 100));
            const initials = row.candidate
              .split(" ")
              .map((n) => n[0])
              .join("")
              .slice(0, 2)
              .toUpperCase();

            return (
              <div key={row.party} className="flex items-center gap-3">
                <span
                  className={`size-10 rounded-full flex items-center justify-center text-[11px] font-bold shrink-0 ${row.partyColor}`}
                >
                  {row.party}
                </span>

                <div className="flex-1 min-w-0 space-y-1.5">
                  {row.isLeader && (
                    <span className="inline-flex items-center gap-1 rounded-md bg-emerald-500 px-2 py-0.5 text-[11px] font-semibold text-white">
                      <Award className="size-3" />
                      Leader
                    </span>
                  )}

                  <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                    <div
                      className={`h-full rounded-full ${row.barColor}`}
                      style={{ width: `${widthPct}%` }}
                    />
                  </div>

                  <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                    <span className="tabular-nums">
                      {row.party} - {row.votes}
                    </span>
                    <span className="inline-flex items-center gap-1.5 text-muted-foreground font-medium truncate">
                      <span className="size-4 rounded-full bg-muted border border-border text-[9px] font-bold text-foreground flex items-center justify-center shrink-0">
                        {initials}
                      </span>
                      <span className="truncate">{row.candidate}</span>
                    </span>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>
      <div className="flex justify-center">
        <button
          type="button"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-blue-600 hover:underline cursor-pointer"
        >
          <span>{linkLabel}</span>
          <ArrowRight className="size-3.5" />
        </button>
      </div>
    </section>
  );
}
