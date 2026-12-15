import { Trophy } from "lucide-react";
import { getCloudflareThumbnailUrl } from "#/lib/shared/media";
import type { ResultSheetPreviewData } from "./ResultSheetPreviewDialog";

type AgentFlaggedResultCardProps = {
  item: any;
  partyColorMap: Map<string, string>;
  partyLogoMap: Map<string, string>;
  onPreview: (sheet: ResultSheetPreviewData) => void;
};

/**
 * Horizontal card for flagged/disputed polling unit agent result sheets:
 * Left: clickable EC8A thumbnail, Middle: PU location details, Right: dispute info & winner summary.
 */
export function AgentFlaggedResultCard({ item, partyColorMap, partyLogoMap, onPreview }: AgentFlaggedResultCardProps) {
  const imageUrl = item.result_sheet_image_url || "/nigerian_result_sheet_mockup.png";
  const thumbnailUrl = getCloudflareThumbnailUrl(imageUrl);

  // Location details to display in the middle column
  const metadataRows = [
    { label: "State", value: item.state_name },
    { label: "LGA", value: item.lga_name },
    { label: "Ward", value: item.ward_name },
    { label: "PU", value: item.polling_unit_name },
    { label: "PU Code", value: item.polling_unit_code, tabular: true },
  ];

  // Dispute codes and reason explaining why this sheet was flagged
  const disputeCodes: string[] = Array.isArray(item.dispute_codes) ? item.dispute_codes : [];
  const disputedReason: string = item.disputed_reason || "";

  // Pick badge label and color based on whether this matches INEC
  let inecStatusLabel = "INEC: Pending";
  let inecStatusClass = "bg-muted text-muted-foreground";
  if (item.matches_inec === true) {
    inecStatusLabel = "Matched INEC";
    inecStatusClass = "bg-emerald-500/10 text-emerald-700";
  } else if (item.matches_inec === false) {
    inecStatusLabel = "Does Not Match INEC";
    inecStatusClass = "bg-red-500/10 text-red-600";
  }

  // Find the highest vote count and check if there is a tie
  const allScores: any[] = Array.isArray(item.candidate_results) ? item.candidate_results : [];
  const maxVotes = allScores.reduce((max, sc) => Math.max(max, Number(sc.vote_count ?? 0)), 0);
  const topScores = maxVotes > 0 ? allScores.filter((sc) => Number(sc.vote_count ?? 0) === maxVotes) : [];
  const isTie = topScores.length > 1;

  return (
    <article className="flex flex-col sm:flex-row gap-4 border-b border-border pb-6 mt-6">
      {/* Left: Uploaded EC8A Sheet Thumbnail */}
      <button
        type="button"
        onClick={() =>
          onPreview({
            pu_data: item,
            scores: allScores.map((sc: any) => ({
              partyShortName: sc.party_short_name,
              barColor: partyColorMap.get(sc.party_short_name?.toUpperCase()) ?? "",
              agentPartyVote: sc.vote_count ?? 0,
            })),
          })
        }
        className="relative w-full sm:w-36 md:w-40 shrink-0 rounded-xl overflow-hidden bg-muted aspect-4/5 border border-border/60 cursor-pointer block"
      >
        <img
          src={thumbnailUrl}
          alt={`Flagged agent result sheet for PU ${item.polling_unit_code}`}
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

      {/* Middle: Location Metadata Box */}
      <div className="sm:w-52 shrink-0 flex flex-col justify-between divide-y divide-border rounded-xl border border-border bg-muted/40 px-3 py-1">
        {metadataRows.map((row) => (
          <div key={row.label} className="flex items-center justify-between gap-2 py-2">
            <span className="text-[11px] text-muted-foreground shrink-0">{row.label}</span>
            <span
              className={`text-xs font-semibold text-foreground truncate text-right ${row.tabular ? "tabular-nums" : ""}`}
              title={row.value}
            >
              {row.value || "—"}
            </span>
          </div>
        ))}
      </div>

      {/* Right: Dispute Details & Winner Summary */}
      <div className="flex-1 min-w-0 flex flex-col justify-between gap-4">
        <div className="space-y-2.5">
          {/* Dispute Codes + INEC Match Status */}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-xs font-medium text-muted-foreground">Dispute Code:</span>
              {disputeCodes.length > 0 ? (
                disputeCodes.map((code) => (
                  <span
                    key={code}
                    className="inline-flex items-center rounded-md bg-red-500/10 px-2 py-0.5 text-[13px] font-semibold text-red-600"
                  >
                    {code}
                  </span>
                ))
              ) : (
                <span className="text-xs text-muted-foreground">—</span>
              )}
            </div>

            <span
              className={`inline-flex items-center rounded-md px-2 py-0.5 text-[11px] font-semibold ${inecStatusClass}`}
            >
              {inecStatusLabel}
            </span>
          </div>

          {/* Dispute Reason */}
          <div className="space-y-1 text-xs leading-relaxed">
            <span className="font-medium text-muted-foreground">Dispute Reason:</span>
            {disputedReason ? (
              <ul className="space-y-2 text-foreground pl-2 py-1 font-medium">
                {disputedReason
                  .split(";")
                  .map((reason) => reason.trim())
                  .filter(Boolean)
                  .map((reason, idx) => (
                    <li key={`${idx}-${reason}`} className="flex gap-1.5 text-[13px]">
                      <span className="text-muted-foreground shrink-0">-</span>
                      <span>{reason}</span>
                    </li>
                  ))}
              </ul>
            ) : (
              <p className="text-muted-foreground">No reason recorded</p>
            )}
          </div>
        </div>

        {/* Winner / Tie Summary */}
        {topScores.length > 0 && (
          <div className="flex flex-wrap items-center gap-2.5 pt-1">
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-amber-600 dark:text-amber-400">
              <Trophy className="size-3.5 shrink-0" />
              <span>{isTie ? "Tie:" : "Winner:"}</span>
            </span>
            {topScores.map((sc: any) => {
              const partyName = sc.party_short_name ?? "—";
              const logoUrl = partyLogoMap.get(partyName.toUpperCase());
              const votes = sc.vote_count ?? 0;

              return (
                <div
                  key={partyName}
                  className="inline-flex items-center gap-2 rounded-lg bg-muted/60 px-2.5 py-1.5 text-xs"
                >
                  <img
                    src={logoUrl}
                    alt={partyName}
                    className="size-5 rounded-full object-cover bg-background shrink-0"
                  />
                  <span className="font-semibold text-foreground">{partyName}</span>
                  <span className="tabular-nums font-medium text-muted-foreground">
                    {votes.toLocaleString()}
                  </span>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </article>
  );
}
