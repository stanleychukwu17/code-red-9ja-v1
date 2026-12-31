import { useEffect, useRef, useState } from "react";
import { AlertTriangle, ArrowDown, CheckCircle2, Clock, ExternalLink, Image as ImageIcon, Play } from "lucide-react";
import type { ResultFigureDetail } from "#/lib/server/polling_unit_results";

// Titles for ward, LGA, and state totals
const ROLLUP_SCOPE_LABEL: Record<string, string> = {
  ward: "Ward rollup",
  lga: "LGA rollup",
  state: "State rollup",
};

type ResultFiguresSummaryProps = {
  formType: string;
  isRollup: boolean;
  scopeType?: string;
  source?: "agent" | "inec";
  uploadedCount?: number;
  result: ResultFigureDetail;
  partyLogos: Record<string, string>;
};

// Shows vote totals, parties, and proof media
export function ResultFiguresSummary({ formType, isRollup, scopeType, source = "agent", uploadedCount, result, partyLogos }: ResultFiguresSummaryProps) {
  const mediaRef = useRef<HTMLDivElement | null>(null);
  const hasImage = !isRollup && Boolean(result.result_sheet_image_url);
  const hasVideo = !isRollup && Boolean(result.result_sheet_video_url);
  const showMedia = hasImage || hasVideo;

  // Picks whether to show the image or video
  const [activeMedia, setActiveMedia] = useState<"image" | "video">(hasImage ? "image" : "video");

  // Reset active media tab cleanly when switching to a different result row
  useEffect(() => {
    setActiveMedia(hasImage ? "image" : "video");
  }, [result.id, hasImage, hasVideo]);

  // URL of the currently selected media tab (video or image)
  const activeMediaUrl = activeMedia === "video" ? result.result_sheet_video_url : result.result_sheet_image_url;
  // Label for the jump-to-media button based on what media is attached
  const scrollButtonLabel = hasImage && hasVideo ? "See media" : hasVideo ? "See video" : "See image";

  // Badge label, icon, and styling for the sheet's verification status
  const statusMeta =
    result.status === "ai_verified" || result.status === "verified"
      ? { label: "Verified", icon: CheckCircle2, className: "bg-emerald-500/10 text-emerald-600 border-emerald-500/20" }
      : result.status === "disputed"
        ? { label: "Disputed", icon: AlertTriangle, className: "bg-destructive/10 text-destructive border-destructive/20" }
        : { label: "Processing", icon: Clock, className: "bg-amber-500/10 text-amber-600 border-amber-500/20" };

  const StatusIcon = statusMeta.icon;
  // Ballot numbers to show in cards
  const stats = [
    { label: "Registered", value: result.registered_voters },
    { label: "Accredited", value: result.accredited_voters },
    { label: "Votes Cast", value: result.votes_cast },
    { label: "Valid Votes", value: result.valid_votes },
    { label: "Rejected", value: result.rejected_votes },
  ];

  // Label and count for rollup totals
  const baseRollupLabel = (scopeType && ROLLUP_SCOPE_LABEL[scopeType]) || "PU rollup";
  const rollupLabel = source === "inec" ? `INEC ${baseRollupLabel}` : baseRollupLabel;
  const count = uploadedCount ?? 0;

  return (
    <div className="space-y-4 mt-4">
      {/* Header status bar */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        {isRollup ? (
          <div className="flex items-center gap-2">
            <span className="text-md font-bold uppercase tracking-wide text-foreground">
              {rollupLabel}
            </span>
            <span className="text-md text-muted-foreground">
              · {count.toLocaleString()} {count === 1 ? "PU" : "PUs"} uploaded
            </span>
          </div>
        ) : (
          <>
            <div className="flex items-center gap-2">
              <span className="text-md font-bold uppercase tracking-wide text-muted-foreground">Form {formType}</span>
              <span className={`inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-semibold ${statusMeta.className}`}>
                <StatusIcon className="size-3.5" />
                {statusMeta.label}
              </span>
            </div>
            {showMedia && (
              <button
                type="button"
                onClick={() => mediaRef.current?.scrollIntoView({ behavior: "smooth", block: "start" })}
                className="inline-flex items-center gap-1 text-xs font-semibold text-primary hover:underline cursor-pointer"
              >
                {scrollButtonLabel}
                <ArrowDown className="size-3.5" />
              </button>
            )}
          </>
        )}
      </div>

      {/* Dispute notice (single sheet only) */}
      {!isRollup && result.status === "disputed" && result.disputed_reason && (
        <div className="rounded-xl border border-destructive/25 bg-destructive/10 p-3.5 text-xs text-destructive leading-relaxed">
          {result.disputed_reason}
        </div>
      )}

      {/* Ballot totals */}
      <div className="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
        {stats.map((item) => (
          <div key={item.label} className="rounded-xl border border-border bg-card p-3">
            <p className="text-[11px] font-medium text-muted-foreground">{item.label}</p>
            <p className="mt-1 text-lg font-bold tabular-nums text-foreground">
              {item.value.toLocaleString()}
            </p>
          </div>
        ))}
      </div>

      {/* Party vote breakdown */}
      <div className="rounded-2xl border border-border bg-card overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h2 className="text-sm font-bold text-foreground">Party Votes</h2>
          <span className="text-xs text-muted-foreground">{result.parties.length} parties</span>
        </div>

        {result.parties.length === 0 ? (
          <div className="p-6 text-center text-xs text-muted-foreground">
            {result.status === "submitted" ? "AI extraction is still in progress. Check back shortly." : "No party vote counts were extracted from this sheet."}
          </div>
        ) : (
          <div className="divide-y divide-border">
            {result.parties.map((party, idx) => (
              <div key={party.party_short_name} className="flex items-center justify-between gap-3 px-4 py-2.5">
                <div className="flex items-center gap-2.5 min-w-0">
                  <span className="w-5 text-xs font-semibold tabular-nums text-muted-foreground">
                    {idx + 1}
                  </span>
                  <img
                    src={partyLogos[party.party_short_name]}
                    alt={party.party_short_name}
                    className="size-6 rounded-full object-contain border border-border bg-background shrink-0"
                  />
                  <span className="text-sm font-semibold text-foreground">{party.party_short_name}</span>
                </div>
                <div className="flex items-center gap-3">
                  <span className="text-xs tabular-nums text-muted-foreground">
                    {party.vote_share.toFixed(2)}%
                  </span>
                  <span className="min-w-12 text-right text-sm font-bold tabular-nums text-foreground">
                    {party.vote_count.toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Inline result media (image / video tabs for single sheet only) */}
      {showMedia && (
        <div
          ref={mediaRef}
          className="rounded-2xl border border-border bg-card overflow-hidden scroll-mt-4"
        >
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-3">
            <div className="flex items-center gap-2">
              {hasImage && hasVideo ? (
                <div className="inline-flex items-center rounded-lg border border-border bg-muted/40 p-0.5">
                  <button
                    type="button"
                    onClick={() => setActiveMedia("image")}
                    className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-semibold transition-colors cursor-pointer ${activeMedia === "image"
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                      }`}
                  >
                    <ImageIcon className="size-3.5" />
                    Sheet Image
                  </button>
                  <button
                    type="button"
                    onClick={() => setActiveMedia("video")}
                    className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-semibold transition-colors cursor-pointer ${activeMedia === "video"
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                      }`}
                  >
                    <Play className="size-3.5" />
                    Video
                  </button>
                </div>
              ) : (
                <h2 className="text-sm font-bold text-foreground">
                  {hasVideo ? `Result Video (Form ${formType})` : `Result Sheet (Form ${formType})`}
                </h2>
              )}
            </div>

            {activeMediaUrl && (
              <a
                href={activeMediaUrl}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 text-xs font-semibold text-primary hover:underline"
              >
                Open full size
                <ExternalLink className="size-3.5" />
              </a>
            )}
          </div>

          {/* Show the selected video or image */}
          <div className="bg-muted/30 p-2 sm:p-4">
            {activeMedia === "video" && result.result_sheet_video_url ? (
              <video
                src={result.result_sheet_video_url}
                controls
                playsInline
                preload="metadata"
                className="w-full max-h-[70vh] rounded-lg bg-black"
              />
            ) : (
              <img
                src={result.result_sheet_image_url}
                alt={`Form ${formType} result sheet`}
                loading="lazy"
                className="w-full h-auto rounded-lg object-contain"
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
}
