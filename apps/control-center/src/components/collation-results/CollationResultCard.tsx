import { AlertTriangle, CheckCircle2, Eye, Phone, Play, User } from "lucide-react";
import { formatPhoneWithDashes } from "#/components/results-uploaded/PUAgentsContactModal";
import type { CollationResultRow } from "./CollationResultsTabView";

type CollationResultCardProps = {
  row: CollationResultRow;
  onPreview: (row: CollationResultRow) => void;
};

// Main place name to show for a result (ward, LGA, or state).
function getPrimaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return row.ward_name || row.lga_name || row.state_name;
  if (row.form_type === "EC8C") return row.lga_name || row.state_name;
  return row.state_name;
}

// Smaller subtitle showing the parent area name.
function getSecondaryLocation(row: CollationResultRow) {
  if (row.form_type === "EC8B") return [row.lga_name, row.state_name].filter(Boolean).join(" • ");
  if (row.form_type === "EC8C") return row.state_name;
  return "State Collation";
}

// Small badge showing Match, Mismatch, or Pending.
function MatchBadge({ label, matched }: { label: string; matched: boolean | null }) {
  if (matched === null || matched === undefined) {
    return (
      <span className="px-2 py-0.5 rounded-full text-[11px] font-medium bg-muted text-muted-foreground border border-border">
        {label}: Pending
      </span>
    );
  }

  return (
    <span
      className={`px-2 py-0.5 rounded-full text-[11px] font-semibold border ${matched
        ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20"
        : "bg-red-500/10 text-red-700 dark:text-red-400 border-red-500/20"
        }`}
    >
      {label}: {matched ? "Match" : "Mismatch"}
    </span>
  );
}

// Small badge showing if a form is AI Verified, Disputed, or Submitted.
function StatusBadge({ status }: { status: CollationResultRow["status"] }) {
  if (status === "ai_verified") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20">
        <CheckCircle2 className="size-3.5" />
        Verified
      </span>
    );
  }

  if (status === "disputed") {
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20">
        <AlertTriangle className="size-3.5" />
        Disputed
      </span>
    );
  }

  return (
    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border border-border">
      Submitted
    </span>
  );
}

// Summary card for a single EC8B, EC8C, or EC8D collation sheet upload.
export function CollationResultCard({ row, onPreview }: CollationResultCardProps) {
  return (
    <div className="rounded-2xl bg-card border border-border overflow-hidden shadow-xs flex flex-col">
      {/* Sheet thumbnail */}
      <button
        type="button"
        onClick={() => onPreview(row)}
        className="relative group h-44 w-full bg-muted overflow-hidden cursor-pointer text-left"
      >
        <img
          src={row.result_sheet_image_url}
          alt={`${row.form_type} sheet for ${getPrimaryLocation(row)}`}
          className="h-full w-full object-cover group-hover:scale-105 transition-transform duration-200"
          loading="lazy"
        />
        <div className="absolute inset-0 bg-black/0 group-hover:bg-black/35 transition-colors flex items-center justify-center">
          <span className="opacity-0 group-hover:opacity-100 transition-opacity inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-black/75 text-white text-xs font-semibold">
            <Eye className="size-3.5" />
            Preview sheet
          </span>
        </div>
        <span className="absolute top-2.5 left-2.5 font-mono text-xs font-bold px-2 py-0.5 rounded bg-black/75 text-white">
          {row.form_type}
        </span>
        {row.result_sheet_video_url && (
          <span className="absolute top-2.5 right-2.5 inline-flex items-center gap-1 font-sans text-[10px] font-semibold px-2 py-0.5 rounded-full bg-indigo-600/90 text-white">
            <Play className="size-2.5 fill-white" />
            Video
          </span>
        )}
      </button>

      <div className="p-4 space-y-3 flex-1 flex flex-col">
        <div className="flex items-start justify-between gap-2">
          <div className="min-w-0">
            <h3 className="text-base font-bold text-foreground truncate">
              {getPrimaryLocation(row)}
            </h3>
            <p className="text-xs text-muted-foreground truncate">
              {getSecondaryLocation(row)}
            </p>
          </div>
          <StatusBadge status={row.status} />
        </div>

        {/* Reconciliation badges */}
        <div className="flex flex-wrap gap-1.5">
          <MatchBadge label="Agent" matched={row.matches_agent} />
          <MatchBadge label="INEC" matched={row.matches_inec} />
        </div>

        {/* Vote summary */}
        <div className="grid grid-cols-3 gap-2 pt-2 border-t border-border text-xs font-mono tabular-nums">
          <div>
            <span className="text-muted-foreground block text-[10px] uppercase">Valid</span>
            <span className="font-bold text-foreground">{row.valid_votes.toLocaleString()}</span>
          </div>
          <div>
            <span className="text-muted-foreground block text-[10px] uppercase">Rejected</span>
            <span className="font-bold text-foreground">{row.rejected_votes.toLocaleString()}</span>
          </div>
          <div>
            <span className="text-muted-foreground block text-[10px] uppercase">Cast</span>
            <span className="font-bold text-foreground">{row.votes_cast.toLocaleString()}</span>
          </div>
        </div>

        {row.disputed_reason && (
          <p className="text-xs text-amber-700 dark:text-amber-400 bg-amber-500/10 border border-amber-500/20 rounded-lg px-2.5 py-1.5 line-clamp-2">
            {row.disputed_reason}
          </p>
        )}

        {/* Supervisor footer */}
        <div className="mt-auto pt-2 border-t border-border flex items-center justify-between gap-2 text-xs text-muted-foreground">
          <span className="inline-flex items-center gap-1 truncate">
            <User className="size-3.5 shrink-0" />
            <span className="truncate">{row.supervisor_name || "Unknown supervisor"}</span>
          </span>

          {row.supervisor_phone && (
            <a
              href={`tel:${row.supervisor_phone.replace(/\s+/g, "")}`}
              className="inline-flex items-center gap-1 shrink-0 text-primary hover:underline font-mono tabular-nums"
            >
              <Phone className="size-3" />
              {formatPhoneWithDashes(row.supervisor_phone)}
            </a>
          )}
        </div>
      </div>
    </div>
  );
}
