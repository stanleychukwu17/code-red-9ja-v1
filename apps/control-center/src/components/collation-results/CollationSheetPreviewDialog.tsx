import { useEffect, useState } from "react";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { AlertTriangle, Award, Calendar, Camera, CheckCircle2, FileCode, FileText, HardDrive, Image as ImageIcon, MapPin, Phone, Play, ShieldAlert, User, X } from "lucide-react";
import { formatPhoneWithDashes } from "#/components/results-uploaded/PUAgentsContactModal";
import { PreviewZoomableImage } from "#/components/results-uploaded/PreviewZoomableImage";
import { useActiveParties } from "#/hooks/useActiveParties";
import type { CollationResultRow } from "./CollationResultsTabView";

type ParsedMediaMeta = {
  captured_at?: string;
  device_model?: string;
  make?: string;
  model?: string;
  software?: string;
  creator?: string;
  producer?: string;
  mime_type?: string;
  file_name?: string;
  size_bytes?: number;
  width?: number;
  height?: number;
  duration_seconds?: number;
  latitude?: number;
  longitude?: number;
  file_last_modified?: string;
  date_time_original?: string;
};

function readText(val: any): string {
  if (typeof val === "string") return val.trim();
  if (val && typeof val === "object" && "String" in val && val.Valid) {
    return String(val.String ?? "").trim();
  }
  return "";
}

function readDate(val: any): string {
  if (typeof val === "string") return val.slice(0, 10);
  if (val && typeof val === "object" && "Time" in val && val.Valid) {
    return String(val.Time ?? "").slice(0, 10);
  }
  return "";
}

function parseMetaJSON(raw: any): ParsedMediaMeta {
  if (!raw) return {};
  if (typeof raw === "object") return raw as ParsedMediaMeta;
  if (typeof raw === "string") {
    try {
      const parsed = JSON.parse(raw);
      return parsed && typeof parsed === "object" ? (parsed as ParsedMediaMeta) : {};
    } catch {
      return {};
    }
  }
  return {};
}

function formatDateTime(iso: string): string {
  if (!iso) return "";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleString("en-NG", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function getPrimaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return row.ward_name || row.lga_name || row.state_name;
  if (row.form_type === "EC8C") return row.lga_name || row.state_name;
  return row.state_name;
}

function getSecondaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return [row.lga_name, row.state_name].filter(Boolean).join(" • ");
  if (row.form_type === "EC8C") return row.state_name;
  return "State Collation";
}

function MatchBadge({ label, matched }: { label: string; matched: boolean | null }) {
  if (matched === null || matched === undefined) {
    return (
      <span className="px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-muted text-muted-foreground border border-border">
        {label}: Pending
      </span>
    );
  }

  return (
    <span
      className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${matched
        ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20"
        : "bg-red-500/10 text-red-700 dark:text-red-400 border-red-500/20"
        }`}
    >
      {label}: {matched ? "Match" : "Mismatch"}
    </span>
  );
}

function StatusBadge({ status }: { status: CollationResultRow["status"] }) {
  if (status === "ai_verified") {
    return (
      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20">
        <CheckCircle2 className="size-3.5" />
        AI Verified
      </span>
    );
  }

  if (status === "disputed") {
    return (
      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20">
        <AlertTriangle className="size-3.5" />
        Disputed
      </span>
    );
  }

  return (
    <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-muted text-muted-foreground border border-border">
      Submitted
    </span>
  );
}

type CollationSheetPreviewDialogProps = {
  row: CollationResultRow | null;
  onOpenChange: (open: boolean) => void;
};

// Full-screen preview dialog for EC8B/EC8C/EC8D collation sheets with zoom, video toggle,
// party vote bars, ballot accounting, sheet certification, and capture metadata.
export function CollationSheetPreviewDialog({ row, onOpenChange }: CollationSheetPreviewDialogProps) {
  const { partyColorMap, partyLogoMap } = useActiveParties();
  const [showVideo, setShowVideo] = useState(false);

  useEffect(() => {
    setShowVideo(false);
  }, [row?.id]);

  const parties = row?.candidate_results ?? [];
  const maxVotes = Math.max(...parties.map((p) => p.vote_count ?? 0), 1);

  const hasVideo = Boolean(row?.result_sheet_video_url);
  const metaCapturedAt = readText(
    showVideo && hasVideo ? row?.video_captured_at : row?.image_captured_at,
  ) || readDate(showVideo && hasVideo ? row?.video_captured_at : row?.image_captured_at);
  const metaDeviceModel = readText(
    showVideo && hasVideo ? row?.video_device_model : row?.image_device_model,
  );
  const meta = parseMetaJSON(showVideo && hasVideo ? row?.video_metadata : row?.image_metadata);

  const effectiveCaptured = metaCapturedAt || meta.captured_at || meta.date_time_original || "";
  const effectiveDevice =
    metaDeviceModel || meta.device_model || [meta.make, meta.model].filter(Boolean).join(" ").trim();
  const software = [meta.software, meta.creator, meta.producer]
    .filter((v, i, arr) => Boolean(v) && arr.indexOf(v) === i)
    .join(" · ");
  const dimensions = meta.width && meta.height ? `${meta.width} × ${meta.height}` : "";

  const fileDetails = [
    dimensions,
    formatBytes(meta.size_bytes),
    meta.mime_type,
    meta.duration_seconds ? `${meta.duration_seconds.toFixed(1)}s` : "",
  ]
    .filter(Boolean)
    .join(" · ");

  const hasGps =
    typeof meta.latitude === "number" &&
    typeof meta.longitude === "number" &&
    Number.isFinite(meta.latitude) &&
    Number.isFinite(meta.longitude);

  const gpsText = hasGps ? `${meta.latitude!.toFixed(5)}, ${meta.longitude!.toFixed(5)}` : "";
  const lastModified = meta.file_last_modified ? formatDateTime(meta.file_last_modified) : "";
  const hasAnyMeta =
    Boolean(effectiveCaptured) ||
    Boolean(effectiveDevice) ||
    Boolean(software) ||
    Boolean(fileDetails) ||
    hasGps ||
    Boolean(lastModified) ||
    Boolean(meta.file_name);

  const sheetDate = row ? readDate(row.sheet_date) : "";

  return (
    <Dialog open={Boolean(row)} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="w-screen h-screen max-w-none max-h-none rounded-none border-0 p-0 bg-card gap-0 flex flex-col overflow-hidden"
      >
        <button
          type="button"
          onClick={() => onOpenChange(false)}
          aria-label="Close preview"
          className="absolute top-3 right-3 z-50 size-9 rounded-full bg-background/90 hover:bg-muted border border-border flex items-center justify-center text-foreground shadow-sm cursor-pointer transition-colors"
        >
          <X className="size-4" />
        </button>

        <DialogHeader className="px-5 py-3 pr-14 border-b border-border shrink-0">
          {row && (
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <DialogTitle className="text-sm font-semibold text-foreground">
                  {row.form_type} • {getPrimaryLocation(row)}
                </DialogTitle>
                <p className="text-xs text-muted-foreground mt-0.5">
                  {getSecondaryLocation(row)}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-1.5">
                <StatusBadge status={row.status} />
                <MatchBadge label="Agent" matched={row.matches_agent} />
                <MatchBadge label="INEC" matched={row.matches_inec} />
              </div>
            </div>
          )}
        </DialogHeader>

        {row && (
          <div className="flex-1 min-h-0 flex flex-col overflow-y-auto">
            {/* Top: Sheet Viewer + Extracted Party Scores Sidebar */}
            <div className="relative flex flex-col lg:flex-row shrink-0">
              <div className="flex-1 min-w-0 h-[78vh] bg-neutral-950 p-3 relative flex items-center justify-center">
                <span className="absolute top-5 left-5 z-10 rounded-full bg-indigo-600 px-3 py-1 text-[11px] font-semibold text-white shadow-sm">
                  {row.form_type} supervisor upload
                </span>

                {showVideo && row.result_sheet_video_url ? (
                  <video
                    src={row.result_sheet_video_url}
                    controls
                    autoPlay
                    className="max-h-[72vh] w-full object-contain rounded-lg"
                  />
                ) : (
                  <div className="w-full h-full rounded-lg overflow-hidden bg-black flex items-center justify-center">
                    <PreviewZoomableImage
                      src={row.result_sheet_image_url}
                      alt={`${row.form_type} result sheet for ${getPrimaryLocation(row)}`}
                    />
                  </div>
                )}

                {hasVideo && (
                  <button
                    type="button"
                    onClick={() => setShowVideo((prev) => !prev)}
                    className="absolute bottom-5 right-5 z-10 group flex items-center gap-2 rounded-xl border border-white/25 bg-black/80 hover:bg-black px-3 py-2 text-white shadow-lg backdrop-blur-sm cursor-pointer transition-all"
                  >
                    <span className="size-7 rounded-full bg-indigo-600 group-hover:bg-indigo-500 flex items-center justify-center shrink-0 transition-colors">
                      {showVideo ? (
                        <ImageIcon className="size-3.5" />
                      ) : (
                        <Play className="size-3.5 fill-white ml-0.5" />
                      )}
                    </span>
                    <span className="text-xs font-semibold tracking-tight">
                      {showVideo ? "See image" : "See video"}
                    </span>
                  </button>
                )}
              </div>

              {/* Right: Party votes sidebar */}
              <aside className="w-full lg:w-[24%] shrink-0 bg-card p-5 border-t lg:border-t-0 lg:border-l border-border space-y-5 lg:max-h-[78vh] lg:overflow-y-auto">
                <div>
                  <h3 className="text-base font-semibold text-foreground inline-block border-b-2 border-emerald-400 pb-0.5">
                    Party totals
                  </h3>
                </div>

                {row.disputed_reason && (
                  <div className="rounded-lg border border-amber-500/25 bg-amber-500/10 p-3 text-xs text-amber-800 dark:text-amber-300 space-y-1">
                    <p className="font-semibold">
                      Flagged
                      {row.dispute_codes?.length > 0 && (
                        <span className="ml-1 font-normal opacity-80">
                          ({row.dispute_codes.join(", ")})
                        </span>
                      )}
                    </p>
                    <p>{row.disputed_reason}</p>
                  </div>
                )}

                {parties.length === 0 ? (
                  <p className="text-xs text-muted-foreground">No party scores extracted yet.</p>
                ) : (
                  <div className="space-y-4">
                    {parties.map((p, idx) => {
                      const votes = p.vote_count ?? 0;
                      const widthPct = Math.max(8, Math.round((votes / maxVotes) * 100));
                      const key = p.party_short_name?.toUpperCase() ?? "";
                      const badgeColor = partyColorMap.get(key) || "#10b981";
                      const logoUrl = partyLogoMap.get(key);
                      const isLeader = votes > 0 && votes === maxVotes;

                      return (
                        <div key={`${p.party_short_name}-${idx}`} className="flex items-start gap-3">
                          {logoUrl ? (
                            <img
                              src={logoUrl}
                              alt={p.party_short_name}
                              className="size-9 rounded-full object-cover border border-border bg-muted shrink-0"
                            />
                          ) : (
                            <span className="size-9 rounded-full border border-border bg-muted flex items-center justify-center text-[10px] font-bold text-foreground shrink-0">
                              {p.party_short_name}
                            </span>
                          )}

                          <div className="flex-1 min-w-0 space-y-1">
                            <div className="flex items-center justify-between gap-2 text-xs">
                              <span className="font-semibold text-foreground inline-flex items-center gap-1.5 truncate">
                                {p.party_short_name}
                                {isLeader && (
                                  <span className="inline-flex items-center gap-0.5 rounded bg-emerald-500 px-1.5 py-0.5 text-[9px] font-semibold text-white">
                                    <Award className="size-2.5" />
                                    Lead
                                  </span>
                                )}
                                {p.has_signature && (
                                  <span className="text-[10px] font-normal text-emerald-600 dark:text-emerald-400">
                                    signed
                                  </span>
                                )}
                              </span>
                              <span className="font-bold text-foreground tabular-nums shrink-0">
                                {votes.toLocaleString()}
                              </span>
                            </div>

                            <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                              <div
                                className="h-full rounded-full"
                                style={{ width: `${widthPct}%`, backgroundColor: badgeColor }}
                              />
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </aside>
            </div>

            {/* Middle: Ballot Accounting & Sheet Certification */}
            <section className="px-5 py-4 border-t border-border bg-card space-y-3 shrink-0">
              <div className="flex items-center gap-2">
                <FileText className="size-4 text-emerald-500 shrink-0" />
                <h3 className="text-sm font-semibold text-foreground">
                  Totals &amp; Sheet Details
                </h3>
              </div>

              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                <div className="rounded-lg border border-border bg-muted/20 px-3 py-2">
                  <p className="text-[10px] uppercase font-medium text-muted-foreground">Serial Number</p>
                  <p className="text-xs font-semibold text-foreground mt-0.5 truncate">
                    {row.serial_number || "—"}
                  </p>
                </div>
                <div className="rounded-lg border border-border bg-muted/20 px-3 py-2">
                  <p className="text-[10px] uppercase font-medium text-muted-foreground">Sheet Date</p>
                  <p className="text-xs font-semibold text-foreground mt-0.5 tabular-nums">
                    {sheetDate || "—"}
                  </p>
                </div>
                <div className="rounded-lg border border-border bg-muted/20 px-3 py-2">
                  <p className="text-[10px] uppercase font-medium text-muted-foreground">Collation Officer</p>
                  <p className="text-xs font-semibold text-foreground mt-0.5 truncate">
                    {row.collation_officer_name || "—"}
                  </p>
                </div>
                <div className="rounded-lg border border-border bg-muted/20 px-3 py-2">
                  <p className="text-[10px] uppercase font-medium text-muted-foreground">Officer Signature</p>
                  <p className="text-xs font-semibold text-foreground mt-0.5">
                    {row.has_collation_officer_signature ? "Signed" : "Not detected"}
                  </p>
                </div>
              </div>

              <div className="grid grid-cols-2 sm:grid-cols-5 gap-2.5 font-mono tabular-nums">
                {[
                  { label: "Registered Voters", value: row.registered_voters },
                  { label: "Accredited Voters", value: row.accredited_voters },
                  { label: "Total Valid Votes", value: row.valid_votes },
                  { label: "Rejected Votes", value: row.rejected_votes },
                  { label: "Total Votes Cast", value: row.votes_cast },
                ].map((item) => (
                  <div key={item.label} className="rounded-lg border border-border bg-muted/20 px-3 py-2">
                    <p className="font-sans text-[10px] font-medium text-muted-foreground uppercase">
                      {item.label}
                    </p>
                    <p className="text-sm font-bold text-foreground mt-0.5">
                      {(item.value ?? 0).toLocaleString()}
                    </p>
                  </div>
                ))}
              </div>
            </section>

            {/* Capture & File Metadata */}
            <section className="px-5 py-4 border-t border-border bg-card space-y-3 shrink-0">
              <div className="flex items-center gap-2">
                <ShieldAlert className="size-4 text-emerald-500 shrink-0" />
                <h3 className="text-sm font-semibold text-foreground">
                  Capture &amp; File Metadata
                </h3>
                <span className="inline-flex items-center rounded-full bg-indigo-600 px-2 py-0.5 text-[10px] font-semibold text-white">
                  {showVideo && hasVideo ? "Video" : "Image"}
                </span>
              </div>

              {!hasAnyMeta ? (
                <p className="text-xs text-muted-foreground rounded-lg border border-border bg-muted/20 px-3.5 py-2.5">
                  No capture metadata extracted for this sheet yet.
                </p>
              ) : (
                <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
                  {effectiveCaptured && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <Calendar className="size-3" /> Captured At
                      </span>
                      <p className="text-xs font-semibold text-foreground tabular-nums">
                        {formatDateTime(effectiveCaptured)}
                      </p>
                    </div>
                  )}
                  {effectiveDevice && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <Camera className="size-3" /> Device / Model
                      </span>
                      <p className="text-xs font-semibold text-foreground truncate" title={effectiveDevice}>
                        {effectiveDevice}
                      </p>
                    </div>
                  )}
                  {software && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <FileCode className="size-3" /> Software
                      </span>
                      <p className="text-xs font-semibold text-foreground truncate" title={software}>
                        {software}
                      </p>
                    </div>
                  )}
                  {fileDetails && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <HardDrive className="size-3" /> File Details
                      </span>
                      <p className="text-xs font-semibold text-foreground tabular-nums">
                        {fileDetails}
                      </p>
                    </div>
                  )}
                  {hasGps && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <MapPin className="size-3" /> GPS Location
                      </span>
                      <a
                        href={`https://www.google.com/maps?q=${meta.latitude},${meta.longitude}`}
                        target="_blank"
                        rel="noreferrer"
                        className="block text-xs font-semibold text-blue-600 hover:underline tabular-nums truncate"
                      >
                        {gpsText}
                      </a>
                    </div>
                  )}
                  {lastModified && (
                    <div className="rounded-lg border border-border bg-muted/20 px-3 py-2 space-y-0.5">
                      <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground">
                        <Calendar className="size-3" /> File Modified
                      </span>
                      <p className="text-xs font-semibold text-foreground tabular-nums">
                        {lastModified}
                      </p>
                    </div>
                  )}
                </div>
              )}
            </section>

            {/* Bottom: Supervisor Contact */}
            <section className="px-5 py-4 mb-6 border-t border-border bg-card flex flex-wrap items-center justify-between gap-3 shrink-0">
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <User className="size-4 text-emerald-500 shrink-0" />
                <span>Uploaded by</span>
                <strong className="text-foreground font-semibold">
                  {row.supervisor_name || "Unknown supervisor"}
                </strong>
              </div>
              {row.supervisor_phone && (
                <a
                  href={`tel:${row.supervisor_phone.replace(/\s+/g, "")}`}
                  className="inline-flex items-center gap-1.5 rounded-full border border-border bg-background px-3 py-1 text-xs font-medium text-foreground hover:text-primary transition-colors tabular-nums"
                >
                  <Phone className="size-3 text-primary" />
                  {formatPhoneWithDashes(row.supervisor_phone)}
                </a>
              )}
            </section>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
