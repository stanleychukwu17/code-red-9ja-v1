import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { AlertTriangle, Award, Calendar, Camera, Check, CheckCircle2, FileCode, FileText, HardDrive, Image as ImageIcon, MapPin, Phone, Play, ShieldAlert, User, Users, X } from "lucide-react";
import { formatPhoneWithDashes } from "#/components/results-uploaded/PUAgentsContactModal";
import { PreviewZoomableImage } from "#/components/results-uploaded/PreviewZoomableImage";
import { useActiveParties } from "#/hooks/useActiveParties";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getCollationRollupComparison } from "#/lib/server/election-results";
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
      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-red-500/10 text-red-700 dark:text-red-400 border border-red-500/20">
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

function readInt(val: any): number | undefined {
  if (typeof val === "number" && Number.isFinite(val) && val > 0) return val;
  if (val && typeof val === "object" && "Int32" in val && val.Valid && Number(val.Int32) > 0) {
    return Number(val.Int32);
  }
  return undefined;
}

function getScopeId(row: CollationResultRow | null): number | undefined {
  if (!row) return undefined;
  if (row.form_type === "EC8B") return readInt(row.ward_id);
  if (row.form_type === "EC8C") return readInt(row.lga_id);
  return readInt(row.state_id);
}

// Full-screen preview dialog for EC8B/EC8C/EC8D collation sheets with zoom, video toggle,
// party vote bars, ballot accounting, sheet certification, and capture metadata.
export function CollationSheetPreviewDialog({ row, onOpenChange }: CollationSheetPreviewDialogProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { partyColorMap, partyLogoMap } = useActiveParties();
  const [showVideo, setShowVideo] = useState(false);

  useEffect(() => {
    setShowVideo(false);
  }, [row?.id]);

  const scopeId = getScopeId(row);
  const partyId = row?.party_id ?? party?.id;
  const electionGroupId = row?.election_group_id ?? selectedGroup?.id;
  const fetchRollups = useServerFn(getCollationRollupComparison);
  const { data: rollupRes, isLoading: isLoadingRollups } = useQuery({
    queryKey: [...QUERY_KEYS.collationResults.rollupComparison, partyId, electionGroupId, row?.election_id, row?.form_type, scopeId],
    queryFn: () => fetchRollups({
      data: {
        partyId: partyId as number,
        electionGroupId: electionGroupId as number,
        electionId: row?.election_id as number,
        formType: row?.form_type as "EC8B" | "EC8C" | "EC8D",
        scopeId: scopeId as number,
      },
    }),
    enabled: Boolean(row && partyId && electionGroupId && row.election_id && scopeId),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const agentRollup = rollupRes?.data?.agent ?? null;
  const inecRollup = rollupRes?.data?.inec ?? null;

  // Build unified party comparison rows across the uploaded sheet, agent rollup, and INEC rollup
  const { partyRows, maxVotes } = useMemo(() => {
    const sheetParties = row?.candidate_results ?? [];
    const sheetMap = new Map<string, { votes: number; hasSignature: boolean }>();
    for (const p of sheetParties) {
      const key = p.party_short_name?.trim().toUpperCase();
      if (!key) continue;
      sheetMap.set(key, {
        votes: p.vote_count ?? 0,
        hasSignature: Boolean(p.has_signature),
      });
    }

    const agentMap = new Map<string, number>();
    for (const v of agentRollup?.party_votes ?? []) {
      const key = v.party_short_name?.trim().toUpperCase();
      if (key) agentMap.set(key, v.vote_count ?? 0);
    }

    const inecMap = new Map<string, number>();
    for (const v of inecRollup?.party_votes ?? []) {
      const key = v.party_short_name?.trim().toUpperCase();
      if (key) inecMap.set(key, v.vote_count ?? 0);
    }

    const allKeys = new Set<string>([
      ...sheetMap.keys(),
      ...agentMap.keys(),
      ...inecMap.keys(),
    ]);

    const merged = Array.from(allKeys).map((key) => {
      const sheetEntry = sheetMap.get(key);
      const sheetVotes = sheetEntry?.votes;
      const agentVotes = agentRollup ? (agentMap.get(key) ?? 0) : undefined;
      const inecVotes = inecRollup ? (inecMap.get(key) ?? 0) : undefined;
      return {
        partyShortName: key,
        hasSignature: sheetEntry?.hasSignature ?? false,
        sheetVotes,
        agentVotes,
        inecVotes,
        peak: Math.max(sheetVotes ?? 0, agentVotes ?? 0, inecVotes ?? 0),
      };
    });

    merged.sort((a, b) => b.peak - a.peak || a.partyShortName.localeCompare(b.partyShortName));
    const peakVotes = Math.max(...merged.map((m) => m.peak), 1);

    return { partyRows: merged, maxVotes: peakVotes };
  }, [row?.candidate_results, agentRollup, inecRollup]);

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
              <aside className="w-full lg:w-[27%] shrink-0 bg-card p-5 border-t lg:border-t-0 lg:border-l border-border space-y-5 lg:max-h-[78vh] lg:overflow-y-auto">
                <div className="flex items-center justify-between gap-2">
                  <h3 className="text-base font-semibold text-foreground inline-block border-b-2 border-emerald-400 pb-0.5">
                    Party totals
                  </h3>
                  {isLoadingRollups && (
                    <span className="text-[11px] text-muted-foreground">Loading rollups...</span>
                  )}
                </div>

                {row.disputed_reason && (
                  <div className="rounded-lg border border-red-500/20 bg-red-500/10 p-3 text-xs text-red-700 dark:text-red-400 space-y-1">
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

                {
                  partyRows.length === 0 ? (
                    <p className="text-xs text-muted-foreground">No party scores extracted yet.</p>
                  ) : (
                    <div className="space-y-4">
                      {
                        partyRows.map((p) => {
                          const primaryVotes = p.sheetVotes ?? p.agentVotes ?? p.inecVotes ?? 0;
                          const widthPct = Math.max(8, Math.round((primaryVotes / maxVotes) * 100));
                          const badgeColor = partyColorMap.get(p.partyShortName) || "#10b981";
                          const logoUrl = partyLogoMap.get(p.partyShortName);
                          const isLeader = p.peak > 0 && p.peak === maxVotes;
                          const agentMismatch =
                            p.sheetVotes !== undefined && p.agentVotes !== undefined && p.sheetVotes !== p.agentVotes;
                          const inecMismatch =
                            p.sheetVotes !== undefined && p.inecVotes !== undefined && p.sheetVotes !== p.inecVotes;

                          return (
                            <div key={p.partyShortName} className="flex items-start gap-3">
                              {logoUrl ? (
                                <img
                                  src={logoUrl}
                                  alt={p.partyShortName}
                                  className="size-9 rounded-full object-cover border border-border bg-muted shrink-0"
                                />
                              ) : (
                                <span className="size-9 rounded-full border border-border bg-muted flex items-center justify-center text-[10px] font-bold text-foreground shrink-0">
                                  {p.partyShortName}
                                </span>
                              )}

                              <div className="flex-1 min-w-0 space-y-1.5">
                                <div className="flex items-center gap-1.5 text-xs">
                                  <span className="font-semibold text-foreground inline-flex items-center gap-1.5 truncate">
                                    {p.partyShortName}
                                    {isLeader && (
                                      <span className="inline-flex items-center gap-0.5 rounded bg-emerald-500 px-1.5 py-0.5 text-[9px] font-semibold text-white">
                                        <Award className="size-2.5" />
                                        Lead
                                      </span>
                                    )}
                                    {
                                      p.hasSignature && (
                                        <span className="text-[10px] font-normal text-emerald-600 dark:text-emerald-400">
                                          signed
                                        </span>
                                      )
                                    }
                                  </span>
                                </div>

                                <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                                  <div
                                    className="h-full rounded-full"
                                    style={{ width: `${widthPct}%`, backgroundColor: badgeColor }}
                                  />
                                </div>

                                <div className="grid grid-cols-3 gap-1.5 text-[11px] font-mono tabular-nums">
                                  <div>
                                    <span className="font-sans text-[10px] text-muted-foreground block">Sheet</span>
                                    <span className="font-bold text-foreground">
                                      {p.sheetVotes !== undefined ? p.sheetVotes.toLocaleString() : "—"}
                                    </span>
                                  </div>
                                  <div>
                                    <span className="font-sans text-[10px] text-indigo-600 dark:text-indigo-400 block">Agent</span>
                                    <span className={`font-bold ${agentMismatch ? "text-red-600 dark:text-red-400" : "text-foreground"}`}>
                                      {p.agentVotes !== undefined ? p.agentVotes.toLocaleString() : "—"}
                                    </span>
                                  </div>
                                  <div className="text-right">
                                    <span className="font-sans text-[10px] text-cyan-600 dark:text-cyan-400 block">INEC</span>
                                    <span className={`font-bold ${inecMismatch ? "text-red-600 dark:text-red-400" : "text-foreground"}`}>
                                      {p.inecVotes !== undefined ? p.inecVotes.toLocaleString() : "—"}
                                    </span>
                                  </div>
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
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <FileText className="size-4 text-emerald-500 shrink-0" />
                  <h3 className="text-sm font-semibold text-foreground">
                    Totals &amp; Sheet Details
                  </h3>
                </div>
                {(agentRollup || inecRollup) && (
                  <p className="text-xs font-mono text-muted-foreground tabular-nums">
                    Rolled up PUs — Agent:{" "}
                    <strong className="text-indigo-600 dark:text-indigo-400">
                      {(agentRollup?.uploaded_count ?? 0).toLocaleString()}
                    </strong>
                    {" · "}INEC:{" "}
                    <strong className="text-cyan-600 dark:text-cyan-400">
                      {(inecRollup?.uploaded_count ?? 0).toLocaleString()}
                    </strong>
                  </p>
                )}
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
                  { label: "Registered Voters", sheet: row.registered_voters, agent: agentRollup?.registered_voters, inec: inecRollup?.registered_voters },
                  { label: "Accredited Voters", sheet: row.accredited_voters, agent: agentRollup?.accredited_voters, inec: inecRollup?.accredited_voters },
                  { label: "Total Valid Votes", sheet: row.valid_votes, agent: agentRollup?.valid_votes, inec: inecRollup?.valid_votes },
                  { label: "Rejected Votes", sheet: row.rejected_votes, agent: agentRollup?.rejected_votes, inec: inecRollup?.rejected_votes },
                  { label: "Total Votes Cast", sheet: row.votes_cast, agent: agentRollup?.votes_cast, inec: inecRollup?.votes_cast },
                ].map((item) => {
                  const agentMismatch = item.agent !== undefined && item.agent !== item.sheet;
                  const inecMismatch = item.inec !== undefined && item.inec !== item.sheet;
                  const hasMismatch = agentMismatch || inecMismatch;

                  return (
                    <div
                      key={item.label}
                      className={`rounded-lg border px-3 py-2.5 space-y-1.5 ${hasMismatch
                        ? "border-red-500/30 bg-red-500/5"
                        : "border-border bg-muted/20"
                        }`}
                    >
                      <p className="font-sans text-[10px] font-medium text-muted-foreground uppercase">
                        {item.label}
                      </p>
                      <div className="space-y-0.5 text-xs">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-sans text-[10px] text-muted-foreground">Sheet</span>
                          <span className="font-bold text-foreground">
                            {(item.sheet ?? 0).toLocaleString()}
                          </span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-sans text-[10px] text-indigo-600 dark:text-indigo-400">Agent Rollup</span>
                          <span className={`font-bold ${agentMismatch ? "text-red-600 dark:text-red-400" : "text-foreground"}`}>
                            {item.agent !== undefined ? item.agent.toLocaleString() : "—"}
                          </span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-sans text-[10px] text-cyan-600 dark:text-cyan-400">INEC Rollup</span>
                          <span className={`font-bold ${inecMismatch ? "text-red-600 dark:text-red-400" : "text-foreground"}`}>
                            {item.inec !== undefined ? item.inec.toLocaleString() : "—"}
                          </span>
                        </div>
                      </div>
                    </div>
                  );
                })}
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

                {/* Bottom: Supervisor card (matches PreviewAgentSubmissionsStrip) */}
                <section className="px-5 py-4 mb-6 border-t border-border bg-card space-y-3 shrink-0">
                  <div className="flex items-center gap-2">
                    <Users className="size-4 text-emerald-500 shrink-0" />
                    <h3 className="text-sm font-semibold text-foreground">
                      Uploaded by Supervisor
                    </h3>
                  </div>

                  <div className="flex flex-wrap gap-3">
                    <div className="inline-flex flex-col gap-2 rounded-md border border-sidebar-mobile bg-sidebar-mobile/50 px-4 py-2.5 shadow-xs">
                      <div className="flex items-center gap-3">
                        <div className="size-12 rounded-full bg-muted border border-border flex items-center justify-center shrink-0 text-muted-foreground">
                          <User className="size-5" />
                        </div>

                        <div className="min-w-0 space-y-0.5">
                          <p className="text-[10px] text-muted-foreground leading-none">
                            {row.form_type === "EC8B"
                              ? "Ward Supervisor"
                              : row.form_type === "EC8C"
                                ? "LGA Supervisor"
                                : "State Supervisor"}
                          </p>
                          <p className="text-xs font-semibold text-foreground truncate">
                            {row.supervisor_name || "Unknown supervisor"}
                          </p>
                          <div className="flex items-center gap-2 pt-1 text-[10px] text-muted-foreground">
                            {row.result_sheet_image_url && (
                              <span className="inline-flex items-center gap-1">
                                <Check className="size-3" />
                                uploaded image
                              </span>
                            )}
                            {row.result_sheet_video_url && (
                              <span className="inline-flex items-center gap-1">
                                <Check className="size-3" />
                                uploaded video
                              </span>
                            )}
                          </div>
                          {row.supervisor_phone && (
                            <div className="flex flex-wrap items-center gap-1.5 pt-1">
                              <a
                                href={`tel:${row.supervisor_phone.replace(/\s+/g, "")}`}
                                className="inline-flex items-center gap-1 rounded-full border border-border bg-background px-2 py-0.5 text-[10px] font-medium text-foreground hover:text-primary transition-colors tabular-nums"
                              >
                                <Phone className="size-2.5 shrink-0 text-primary" />
                                <span>{formatPhoneWithDashes(row.supervisor_phone)}</span>
                              </a>
                            </div>
                          )}
                        </div>
                      </div>
                    </div>
                  </div>
                </section>
              </div>
              )
        }
            </DialogContent>
          </Dialog>
        );
}
