import { AlertTriangle, ExternalLink, Eye, Video } from "lucide-react";
import { EXTERNAL_URLS } from "#/lib/config";
import { getCloudflareThumbnailUrl } from "#/lib/shared/media";
import type { ResultSheetPreviewData } from "./ResultSheetPreviewDialog";

// Friendly names for each disruption code
const DISRUPTION_LABELS: Record<string, string> = {
  violence_thugs: "Violence / Thugs",
  materials_snatched: "Materials Snatched",
  bvas_failure: "BVAS / Tech Failure",
  officials_absent: "Officials Absent",
  inec_official_cancelled_election: "INEC Cancelled Election",
  other: "Other",
};

type CanceledPollingUnitCardProps = {
  item: any;
  inecElectionIdForThatYear?: string;
  onPreview: (sheet: ResultSheetPreviewData) => void;
};

/**
 * Horizontal card for canceled/disrupted polling units:
 * Left: optional photo/video evidence preview, Middle: PU location details, Right: disruption code & reason.
 */
export function CanceledPollingUnitCard({ item, inecElectionIdForThatYear, onPreview }: CanceledPollingUnitCardProps) {
  const imageUrl: string = item.result_sheet_image_url || "";
  const videoUrl: string = item.result_sheet_video_url || "";
  const hasMedia = Boolean(imageUrl || videoUrl);
  const thumbnailUrl = imageUrl ? getCloudflareThumbnailUrl(imageUrl) : "";
  const irevUrl = EXTERNAL_URLS.irevWardPUs(
    inecElectionIdForThatYear,
    item.inec_lga_id,
    item.inec_ward_id,
  );

  // Location details to display in the middle column
  const metadataRows = [
    { label: "State", value: item.state_name },
    { label: "LGA", value: item.lga_name },
    { label: "Ward", value: item.ward_name },
    { label: "PU", value: item.polling_unit_name },
    { label: "PU Code", value: item.polling_unit_code, tabular: true },
  ];

  // Turn the disruption code into a readable label and grab any reason text
  const disruptionCode: string = item.disruption_code || "";
  const disruptionLabel =
    DISRUPTION_LABELS[disruptionCode] ||
    (disruptionCode ? disruptionCode.replace(/_/g, " ") : "Disrupted");
  const disputedReason: string = item.disputed_reason || "";

  // Check if this report is older than 7 days
  const createdAtMs = item.created_at ? new Date(item.created_at).getTime() : NaN;
  const isOlderThan7Days = Number.isFinite(createdAtMs) && Date.now() - createdAtMs > 7 * 24 * 60 * 60 * 1000;

  // Pick badge text and color based on whether INEC uploaded a sheet for this disrupted PU
  const redBadgeClass = "bg-coral/10 text-coral";
  const hasInecUpload = item.matches_inec !== null && item.matches_inec !== undefined;
  let inecStatusLabel = isOlderThan7Days ? "INEC: Did Not Upload" : "INEC: Has Not Uploaded";
  let inecStatusClass = isOlderThan7Days ? redBadgeClass : "bg-muted text-muted-foreground";
  if (hasInecUpload) {
    inecStatusLabel = "INEC: Uploaded";
    inecStatusClass = redBadgeClass;
  }

  // Open the preview modal when there is photo or video evidence
  const handleOpenPreview = () => {
    if (!hasMedia) return;
    onPreview({
      pu_data: item,
      scores: [],
    });
  };

  return (
    <article className="flex flex-col sm:flex-row gap-4 border-b border-border pb-6 mt-6">
      {/* Left: Optional Photo or Video Evidence */}
      {imageUrl ? (
        <button
          type="button"
          onClick={handleOpenPreview}
          className="relative w-full sm:w-36 md:w-40 shrink-0 rounded-xl overflow-hidden bg-muted aspect-4/5 border border-border/60 cursor-pointer block"
        >
          {videoUrl && (
            <span className="absolute top-2 left-2 inline-flex items-center gap-1 rounded-full bg-black/75 px-2 py-0.5 text-[10px] font-semibold text-white">
              <Video className="size-3" />
              Video
            </span>
          )}
          <img
            src={thumbnailUrl}
            alt={`Disruption evidence for PU ${item.polling_unit_code}`}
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
      ) : videoUrl ? (
        <button
          type="button"
          onClick={handleOpenPreview}
          className="w-full sm:w-36 md:w-40 shrink-0 rounded-xl bg-muted/70 aspect-4/5 border border-border flex flex-col items-center justify-center gap-2 text-xs font-semibold text-foreground hover:bg-muted cursor-pointer transition"
        >
          <Video className="size-7 text-cyan" />
          <span>Watch Video</span>
        </button>
      ) : (
        <div className="w-full sm:w-36 md:w-40 shrink-0 rounded-xl bg-muted/40 aspect-4/5 border border-dashed border-border flex flex-col items-center justify-center gap-2 px-3 text-center">
          <AlertTriangle className="size-6 text-muted-foreground/60" />
          <span className="text-[11px] font-medium text-muted-foreground">No media attached</span>
        </div>
      )}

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

      {/* Right: Disruption Reason & Evidence Action */}
      <div className="flex-1 min-w-0 flex flex-col justify-between gap-4">
        <div className="space-y-2.5">
          {/* Disruption Code + INEC Status */}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-xs font-medium text-muted-foreground">Disruption:</span>
              <span className="inline-flex items-center gap-1 rounded-md bg-coral/10 px-2 py-0.5 text-xs font-semibold text-coral">
                <AlertTriangle className="size-3" />
                {disruptionLabel}
              </span>
            </div>

            <span
              className={`inline-flex items-center rounded-md px-2 py-0.5 text-[12px] font-semibold ${inecStatusClass}`}
            >
              {inecStatusLabel}
            </span>
          </div>

          {/* Agent Disruption Details */}
          <div className="space-y-1 text-xs leading-relaxed">
            <span className="font-medium text-muted-foreground">Details:</span>
            {disputedReason ? (
              <p className="text-[13px] font-medium text-foreground">{disputedReason}</p>
            ) : (
              <p className="text-muted-foreground">No additional details recorded</p>
            )}
          </div>
        </div>

        {/* Footer: Reported Time + Preview Evidence */}
        <div className="flex flex-wrap items-center justify-between gap-2 pt-1 text-xs text-muted-foreground">
          <span>
            {item.created_at ? `Reported ${new Date(item.created_at).toLocaleString()}` : ""}
          </span>

          <div className="flex items-center gap-4">
            {irevUrl && (
              <a
                href={irevUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 font-semibold text-foreground hover:underline"
              >
                <span>View on IReV</span>
                <ExternalLink className="size-3.5" />
              </a>
            )}
            {hasMedia && (
              <button
                type="button"
                onClick={handleOpenPreview}
                className="inline-flex items-center gap-1.5 font-semibold text-cyan hover:underline cursor-pointer"
              >
                <Eye className="size-3.5" />
                <span>View Evidence</span>
              </button>
            )}
          </div>
        </div>
      </div>
    </article>
  );
}
