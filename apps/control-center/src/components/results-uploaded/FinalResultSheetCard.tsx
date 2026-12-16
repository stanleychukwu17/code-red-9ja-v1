import { AlertTriangle, CheckCircle2, XCircle } from "lucide-react";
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

type FinalResultSheetCardProps = {
  item: any;
  partyColorMap: Map<string, string>;
  onPreview: (sheet: ResultSheetPreviewData) => void;
};

// Shows one final polling unit EC8A sheet card with location info and top 2 parties.
export function FinalResultSheetCard({ item, partyColorMap, onPreview }: FinalResultSheetCardProps) {
  const rawScores = Array.isArray(item.scores)
    ? item.scores
    : Array.isArray(item.candidate_results)
      ? item.candidate_results
      : [];

  const sortedScores = [...rawScores].sort((a: any, b: any) => (b.vote_count ?? 0) - (a.vote_count ?? 0));
  const mappedScores: BreakdownScore[] = sortedScores
    .slice(0, 2)
    .map((sc: any) => ({
      party: sc.party_short_name,
      votes: sc.vote_count ?? 0,
    }));

  const imageUrl = item.result_sheet_image_url || "/nigerian_result_sheet_mockup.png";
  const thumbnailUrl = getCloudflareThumbnailUrl(imageUrl);
  const matchesInecVal = item.matches_inec ?? item.matches_inec_result;
  const matchedInec = matchesInecVal === true;
  const mismatchedInec = matchesInecVal === false;
  const isDisrupted = item.pu_outcome === "disrupted" || Boolean(item.is_disrupted);
  const isFlagged = item.status === "disputed" || item.status === "nullified";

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
      <button
        type="button"
        onClick={() => {
          onPreview({
            pu_data: item,
            scores: sortedScores.map((sc: any) => ({
              partyShortName: sc.party_short_name,
              barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
              agentPartyVote: sc.vote_count ?? 0,
            })),
          })
        }
        }
        className="relative w-full rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60 cursor-pointer block"
      >
        {isFlagged && (
          <span className="absolute top-2 right-2 rounded-full bg-coral px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            Flagged
          </span>
        )}
        {isDisrupted && (
          <span className="absolute bottom-2 left-2 inline-flex items-center gap-1 rounded-full bg-amber-500 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            <AlertTriangle className="size-3" />
            Disrupted
          </span>
        )}
        {matchedInec && (
          <span className="absolute bottom-2 right-2 inline-flex items-center gap-1 rounded-full bg-emerald-600 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            <CheckCircle2 className="size-3" />
            Matches INEC
          </span>
        )}
        {mismatchedInec && (
          <span className="absolute bottom-2 right-2 inline-flex items-center gap-1 rounded-full bg-coral px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            <XCircle className="size-3" />
            Does Not Match INEC
          </span>
        )}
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
