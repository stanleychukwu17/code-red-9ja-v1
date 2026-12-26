import { CheckCircle2, FileText, XCircle } from "lucide-react";

type PreviewBallotAccountingStripProps = {
  agentData?: any;
  inecData?: any;
};

// Ballot numbers to compare side by side
const BALLOT_ROWS = [
  { key: "registered_voters", label: "Registered Voters" },
  { key: "accredited_voters", label: "Accredited Voters" },
  { key: "ballot_papers_issued", label: "Ballot Papers Issued" },
  { key: "unused_ballot_papers", label: "Unused Ballots" },
  { key: "spoiled_ballot_papers", label: "Spoiled Ballots" },
  { key: "rejected_votes", label: "Rejected Votes" },
  { key: "valid_votes", label: "Valid Votes" },
  { key: "used_ballot_papers", label: "Used Ballots" },
  { key: "votes_cast", label: "Votes Cast" },
] as const;

// Reads plain text or empty string
function readText(val: any): string {
  if (typeof val === "string") return val.trim();
  if (val && typeof val === "object" && "String" in val && val.Valid) {
    return String(val.String ?? "").trim();
  }
  return "";
}

// Reads a YYYY-MM-DD date or empty string
function readDate(val: any): string {
  if (typeof val === "string") return val.slice(0, 10);
  if (val && typeof val === "object" && "Time" in val && val.Valid) {
    return String(val.Time ?? "").slice(0, 10);
  }
  return "";
}

// Reads a valid number or nothing
function readNumber(val: any): number | undefined {
  return typeof val === "number" && Number.isFinite(val) ? val : undefined;
}

// Formats a number with commas or "—"
function formatNumber(val: number | undefined): string {
  return val !== undefined ? val.toLocaleString() : "—";
}

type CertificationFieldProps = {
  label: string;
  agentVal: string;
  inecVal: string;
  hasAgent: boolean;
  hasInec: boolean;
};

// Shows one sheet detail and flags mismatches
function CertificationField({ label, agentVal, inecVal, hasAgent, hasInec }: CertificationFieldProps) {
  const hasBoth = hasAgent && hasInec && Boolean(agentVal) && Boolean(inecVal);
  const mismatch = hasBoth && agentVal.toLowerCase() !== inecVal.toLowerCase();

  return (
    <div
      className={`rounded-lg border px-3 py-2 space-y-1 ${mismatch ? "border-red-300 bg-red-50/60 dark:bg-red-950/20" : "border-border bg-muted/30"}`}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-[10px] font-medium uppercase tracking-wide text-muted-foreground">
          {label}
        </span>
        {mismatch && <XCircle className="size-3.5 text-red-600 shrink-0" />}
        {hasBoth && !mismatch && <CheckCircle2 className="size-3.5 text-blue-600 shrink-0" />}
      </div>
      <div className="grid grid-cols-2 gap-3 text-xs">
        <div className="min-w-0">
          <p className="text-[10px] text-indigo-600 dark:text-indigo-400 font-medium">Agent</p>
          <p className="font-semibold text-foreground truncate" title={agentVal || undefined}>
            {hasAgent && agentVal ? agentVal : "—"}
          </p>
        </div>
        <div className="min-w-0 text-right">
          <p className="text-[10px] text-cyan-600 dark:text-cyan-400 font-medium">INEC</p>
          <p className="font-semibold text-foreground truncate" title={inecVal || undefined}>
            {hasInec && inecVal ? inecVal : "—"}
          </p>
        </div>
      </div>
    </div>
  );
}

// Displays side-by-side ballot accounting (boxes #1–#8) and sheet certification details below the EC8A images.
export function PreviewBallotAccountingStrip({ agentData, inecData }: PreviewBallotAccountingStripProps) {
  if (!agentData && !inecData) return null;

  const hasAgent = Boolean(agentData);
  const hasInec = Boolean(inecData);

  const mismatchCount = BALLOT_ROWS.reduce((count, row) => {
    const a = readNumber(agentData?.[row.key]);
    const b = readNumber(inecData?.[row.key]);
    return a !== undefined && b !== undefined && a !== b ? count + 1 : count;
  }, 0);

  return (
    <section className="px-5 py-4 border-t border-border bg-card space-y-3 shrink-0">
      {/* Title row */}
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <FileText className="size-4 text-emerald-500 shrink-0" />
          <h3 className="text-sm font-semibold text-foreground">
            Ballot Accounting &amp; Sheet Details
          </h3>
        </div>

        {/* Badge showing if both sheets match */}
        {hasAgent && hasInec && (
          <span
            className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${mismatchCount > 0
              ? "bg-red-50 text-red-700 border border-red-200 dark:bg-red-950/30 dark:text-red-400"
              : "bg-blue-50 text-blue-700 border border-blue-200 dark:bg-blue-950/30 dark:text-blue-400"
              }`}
          >
            {mismatchCount > 0 ? (
              <>
                <XCircle className="size-3" />
                {mismatchCount} ballot mismatch{mismatchCount > 1 ? "es" : ""}
              </>
            ) : (
              <>
                <CheckCircle2 className="size-3" />
                All ballot counts match
              </>
            )}
          </span>
        )}
      </div>

      {/* Sheet certification row */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <CertificationField
          label="Serial Number"
          agentVal={readText(agentData?.serial_number)}
          inecVal={readText(inecData?.serial_number)}
          hasAgent={hasAgent}
          hasInec={hasInec}
        />
        <CertificationField
          label="Sheet Date"
          agentVal={readDate(agentData?.sheet_date)}
          inecVal={readDate(inecData?.sheet_date)}
          hasAgent={hasAgent}
          hasInec={hasInec}
        />
        <CertificationField
          label="Presiding Officer"
          agentVal={readText(agentData?.presiding_officer_name)}
          inecVal={readText(inecData?.presiding_officer_name)}
          hasAgent={hasAgent}
          hasInec={hasInec}
        />
      </div>

      {/* 9-column ballot accounting strip */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-9 gap-2">
        {BALLOT_ROWS.map((row) => {
          const agentVal = hasAgent ? readNumber(agentData?.[row.key]) : undefined;
          const inecVal = hasInec ? readNumber(inecData?.[row.key]) : undefined;
          const hasBoth = agentVal !== undefined && inecVal !== undefined;
          const isMismatch = hasBoth && agentVal !== inecVal;

          return (
            <div
              key={row.key}
              className={`rounded-lg border px-2.5 py-2 space-y-1.5 ${isMismatch
                ? "border-red-300 bg-red-50/70 dark:bg-red-950/20"
                : "border-border bg-muted/20"
                }`}
            >
              <p
                className="text-[10px] font-medium text-muted-foreground leading-tight truncate"
                title={row.label}
              >
                {row.label}
              </p>

              <div className="space-y-0.5 text-[11px] tabular-nums">
                <div className="flex items-center justify-between gap-1">
                  <span className="text-[10px] text-indigo-600 dark:text-indigo-400">Agent</span>
                  <span className={`font-semibold ${isMismatch ? "text-red-700 dark:text-red-400" : "text-foreground"}`}>
                    {formatNumber(agentVal)}
                  </span>
                </div>
                <div className="flex items-center justify-between gap-1">
                  <span className="text-[10px] text-cyan-600 dark:text-cyan-400">INEC</span>
                  <span className={`font-semibold ${isMismatch ? "text-red-700 dark:text-red-400" : "text-foreground"}`}>
                    {formatNumber(inecVal)}
                  </span>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}
