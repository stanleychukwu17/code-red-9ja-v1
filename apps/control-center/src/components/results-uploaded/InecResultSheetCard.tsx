import { ExternalLink } from "lucide-react";
import { EXTERNAL_URLS } from "#/lib/config";
import { getCloudflareThumbnailUrl } from "#/lib/shared/media";
import type { ResultSheetPreviewData } from "./ResultSheetPreviewDialog";

type BreakdownScore = {
  party: string;
  votes: number;
};

// Shows each party's vote bar and count
function CandidateBreakdownList({ results }: { results: BreakdownScore[] }) {
  // Find the highest vote count so bars fit nicely
  const maxVotes = Math.max(...results.map((r) => r.votes), 1);

  return (
    <div className="space-y-4">
      {results.map((row, idx) => {
        // Make the bar width at least 12% so small numbers still show
        const widthPct = Math.max(12, Math.round((row.votes / maxVotes) * 100));
        const isLeader = idx === 0 && row.votes > 0;

        return (
          <div key={row.party} className="flex items-center gap-3">
            <div className="flex-1 min-w-0 space-y-1.5">
              {/* Vote bar */}
              <div className="h-2 w-full rounded-full bg-sidebar-mobile overflow-hidden">
                <div
                  className={`h-full rounded-full ${isLeader ? "bg-cyan" : "bg-foreground/10"}`}
                  style={{ width: `${widthPct}%` }}
                />
              </div>

              {/* Party and votes */}
              <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                <span className="tabular-nums">
                  {row.party} - {row.votes}
                </span>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

type InecResultSheetCardProps = {
  item: any;
  partyColorMap: Map<string, string>;
  onPreview: (sheet: ResultSheetPreviewData) => void;
  inecElectionIdForThatYear?: string;
};

// Shows one INEC uploaded EC8A sheet card with location info and top 2 parties
export function InecResultSheetCard({
  item,
  partyColorMap,
  onPreview,
  inecElectionIdForThatYear,
}: InecResultSheetCardProps) {
  const mappedScores: BreakdownScore[] = (item.scores ?? []).slice(0, 2).map((sc: any) => ({
    party: sc.party_short_name,
    votes: sc.vote_count ?? 0,
  }));

  const imageUrl = item.result_sheet_image_url || "/nigerian_result_sheet_mockup.png";
  const thumbnailUrl = getCloudflareThumbnailUrl(imageUrl);
  const isFlagged = item.status === "disputed" || item.status === "nullified";
  const irevUrl = EXTERNAL_URLS.irevWardPUs(
    inecElectionIdForThatYear,
    item.inec_lga_id,
    item.inec_ward_id,
  );

  const metadataRows = [
    { label: "State", value: item.state_name },
    { label: "LGA", value: item.lga_name },
    { label: "Ward", value: item.ward_name },
    { label: "PU", value: item.polling_unit_name },
    { label: "PU Code", value: item.polling_unit_code, tabular: true },
  ];

  return (
    <article className="space-y-4 w-50">
      {/* Uploaded EC8A Sheet Image */}
      <div className="group relative w-full rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60">
        <button
          type="button"
          onClick={() =>
            onPreview({
              inec_data: item,
              scores: (item.scores ?? []).map((sc: any) => ({
                partyShortName: sc.party_short_name,
                barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
                inecPartyVote: sc.vote_count ?? 0,
              })),
            })
          }
          className="w-full h-full cursor-pointer block"
        >
          <img
            src={thumbnailUrl}
            alt={`Result sheet for PU ${item.polling_unit_code}`}
            loading="lazy"
            decoding="async"
            onError={(e) => {
              if (e.currentTarget.src !== imageUrl) {
                e.currentTarget.src = imageUrl;
              }
            }}
            className="w-full h-full object-cover"
          />
        </button>

        {isFlagged && (
          <span className="pointer-events-none absolute top-2 right-2 rounded-full bg-coral px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            Flagged
          </span>
        )}

        {irevUrl && (
          <a
            href={irevUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="absolute inset-x-2 bottom-2 flex items-center justify-center gap-1.5 rounded-xl bg-black/75 px-2.5 py-1.5 text-[11px] font-semibold text-white backdrop-blur-sm opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity duration-200 hover:bg-black/90"
          >
            <span>See on IReV</span>
            <ExternalLink className="size-3 shrink-0" />
          </a>
        )}
      </div>

      {/* Location Metadata Strip */}
      <div className="flex flex-col divide-y divide-border rounded-2xl bg-muted/60 px-3 py-1">
        {metadataRows.map((row) => (
          <div key={row.label} className="flex items-center justify-between gap-2 py-2">
            <p className="text-[11px] text-muted-foreground">{row.label}</p>
            <p
              className={`text-xs font-semibold text-foreground truncate ${row.tabular ? "tabular-nums" : ""
                }`}
            >
              {row.value}
            </p>
          </div>
        ))}
      </div>

      {/* Party / Candidate Breakdown */}
      {mappedScores.length > 0 && (
        <div className="px-1">
          <CandidateBreakdownList results={mappedScores} />
        </div>
      )}
    </article>
  );
}
