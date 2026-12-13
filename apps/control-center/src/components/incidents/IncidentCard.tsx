import { Phone } from "lucide-react";

export type IncidentItem = {
  id: number;
  update_id: number;
  role_type: string;
  is_active: boolean;
  time_issue_started: string;
  time_issue_ended?: string | null;
  category_name: string;
  issue_name: string;
  severity: string;
  update_title?: string | null;
  update_message: string;
  user_first_name: string;
  user_last_name: string;
  user_avatar?: string | null;
  user_phone_number?: string | null;
  polling_unit_name?: string | null;
  polling_unit_code?: string | null;
  state_name?: string | null;
  lga_name?: string | null;
  ward_name?: string | null;
};

function formatTimeAgo(iso?: string | null): string {
  if (!iso) return "";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "";
  const diffSeconds = Math.max(0, Math.floor((Date.now() - date.getTime()) / 1000));
  if (diffSeconds >= 86400) return `${Math.floor(diffSeconds / 86400)}d ago`;
  if (diffSeconds >= 3600) return `${Math.floor(diffSeconds / 3600)}h ago`;
  if (diffSeconds >= 60) return `${Math.floor(diffSeconds / 60)}m ago`;
  return "just now";
}

function getSeverityStyles(severity: string) {
  switch (severity.toLowerCase()) {
    case "critical":
      return {
        card: "bg-red-500/8 border-red-400/55",
        badge: "bg-red-600 text-white",
        pill: "bg-red-500/15 text-red-900 dark:text-red-200",
      };
    case "high":
      return {
        card: "bg-amber-400/12 border-amber-400/65",
        badge: "bg-amber-400 text-amber-950",
        pill: "bg-amber-400/25 text-amber-950 dark:text-amber-100",
      };
    default:
      return {
        card: "bg-card border-border",
        badge: "bg-muted text-muted-foreground",
        pill: "bg-muted text-foreground",
      };
  }
}

/**
 * Displays a single polling unit incident card styled by severity (critical, high, medium/low).
 */
export function IncidentCard({ incident }: { incident: IncidentItem }) {
  const styles = getSeverityStyles(incident.severity || "medium");
  const fullName = `${incident.user_first_name} ${incident.user_last_name}`.trim() || "Field Agent";
  const avatarUrl =
    incident.user_avatar ||
    `https://ui-avatars.com/api/?name=${encodeURIComponent(fullName)}&background=random`;

  const timeAgo = incident.is_active
    ? `started ${formatTimeAgo(incident.time_issue_started)}`
    : `resolved ${formatTimeAgo(incident.time_issue_ended || incident.time_issue_started)}`;

  return (
    <article className={`rounded-2xl border p-5 space-y-3 transition-colors ${styles.card}`}>
      {/* Top Header: Severity + Issue Title | Status + Time */}
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2.5 min-w-0">
          <span
            className={`inline-flex items-center rounded px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide ${styles.badge}`}
          >
            {incident.severity || "MEDIUM"}
          </span>
          <h3 className="text-sm font-bold text-foreground">
            {incident.update_title || incident.issue_name}
          </h3>
        </div>

        <div className="flex flex-col items-end gap-0.5 shrink-0">
          <span
            className={`inline-flex items-center rounded px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide ${
              incident.is_active
                ? "bg-indigo-500/10 text-indigo-700 dark:text-indigo-300"
                : "bg-emerald-500/10 text-emerald-700 dark:text-emerald-300"
            }`}
          >
            {incident.is_active ? "ACTIVE" : "RESOLVED"}
          </span>
          {timeAgo && (
            <span className="text-[11px] text-muted-foreground">{timeAgo}</span>
          )}
        </div>
      </div>

      {/* Body: Avatar + Reporter Name + Message */}
      <div className="flex items-start gap-3">
        <img
          src={avatarUrl}
          alt={fullName}
          className="size-11 rounded-full object-cover border border-border shrink-0"
        />
        <div className="min-w-0 space-y-1">
          <p className="text-sm font-semibold text-foreground">{fullName}</p>
          <p className="text-xs text-foreground/85 leading-relaxed whitespace-pre-line">
            {incident.update_message}
          </p>
        </div>
      </div>

      {/* Footer: Location Pills + Call Button */}
      <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
        <div className="flex flex-wrap items-center gap-2">
          {(incident.polling_unit_code || incident.polling_unit_name) && (
            <span className={`rounded px-2 py-0.5 text-[11px] font-medium ${styles.pill}`}>
              PU: {incident.polling_unit_code || incident.polling_unit_name}
            </span>
          )}
          {incident.lga_name && (
            <span className={`rounded px-2 py-0.5 text-[11px] font-medium ${styles.pill}`}>
              LGA: {incident.lga_name}
            </span>
          )}
          {incident.state_name && (
            <span className={`rounded px-2 py-0.5 text-[11px] font-medium ${styles.pill}`}>
              State: {incident.state_name}
            </span>
          )}
        </div>

        {incident.user_phone_number && (
          <a
            href={`tel:${incident.user_phone_number}`}
            title={`Call ${fullName} (${incident.user_phone_number})`}
            aria-label={`Call ${fullName}`}
            className="size-9 rounded-full border border-border bg-background/80 hover:bg-background flex items-center justify-center text-foreground transition-colors"
          >
            <Phone className="size-4" />
          </a>
        )}
      </div>
    </article>
  );
}
