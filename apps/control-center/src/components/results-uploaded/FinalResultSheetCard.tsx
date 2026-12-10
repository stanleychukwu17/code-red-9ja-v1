import { CheckCircle2, XCircle } from "lucide-react";
import type { ResultSheetPreviewData } from "./ResultSheetPreviewDialog";

type BreakdownScore = {
  party: string;
  barColor: string;
  votes: number;
};

// Shows each party's vote bar and count
function CandidateBreakdownList({ results }: { results: BreakdownScore[] }) {
  // Find the highest vote count so bars fit nicely
  const maxVotes = Math.max(...results.map((r) => r.votes), 1);

  return (
    <div className="space-y-4">
      {results.map((row) => {
        // Make the bar width at least 12% so small numbers still show
        const widthPct = Math.max(12, Math.round((row.votes / maxVotes) * 100));

        return (
          <div key={row.party} className="flex items-center gap-3">
            <div className="flex-1 min-w-0 space-y-1.5">
              {/* Vote bar */}
              <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${widthPct}%`, backgroundColor: row.barColor }}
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

// Uses Cloudflare Image Transformations for grid thumbnails on free9ja.com CDN URLs.
function getCloudflareThumbnailUrl(url: string, width = 400): string {
  try {
    const parsed = new URL(url);
    const isFree9jaCdn = parsed.hostname === "free9ja.com" || parsed.hostname.endsWith(".free9ja.com");
    const isPdf = parsed.pathname.toLowerCase().endsWith(".pdf");
    if (!isFree9jaCdn || isPdf || parsed.pathname.startsWith("/cdn-cgi/image/")) {
      return url;
    }
    return `${parsed.origin}/cdn-cgi/image/format=auto,width=${width},quality=75${parsed.pathname}${parsed.search}`;
  } catch {
    return url;
  }
}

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
      barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
      votes: sc.vote_count ?? 0,
    }));

  const imageUrl = item.result_sheet_image_url || "/nigerian_result_sheet_mockup.png";
  const thumbnailUrl = getCloudflareThumbnailUrl(imageUrl);
  const matchesInecVal = item.matches_inec ?? item.matches_inec_result;
  const matchedInec = matchesInecVal === true;
  const mismatchedInec = matchesInecVal === false;
  const isFlagged =
    item.status === "disputed" ||
    item.status === "nullified" ||
    item.pu_outcome === "disrupted" ||
    Boolean(item.is_disrupted) ||
    matchesInecVal === false;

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
            electionGroupId: item.election_group_id,
            electionId: item.election_id,
            partyId: item.party_id,
            pollingUnitId: item.polling_unit_id,
            scores: sortedScores.map((sc: any) => ({
              partyShortName: sc.party_short_name,
              barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
              agentVotes: sc.vote_count ?? 0,
            })),
          })
        }
        }
        className="relative w-full rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60 cursor-pointer block"
      >
        {isFlagged && (
          <span className="absolute top-2 right-2 rounded-full bg-red-600 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            Flagged
          </span>
        )}
        {matchedInec && (
          <span className="absolute bottom-2 right-2 inline-flex items-center gap-1 rounded-full bg-emerald-600 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            <CheckCircle2 className="size-3" />
            Matched INEC
          </span>
        )}
        {mismatchedInec && (
          <span className="absolute bottom-2 right-2 inline-flex items-center gap-1 rounded-full bg-red-600 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white shadow-sm">
            <XCircle className="size-3" />
            Does Not Match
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
