import { AlertTriangle, CheckCircle2, ExternalLink, Trophy, XCircle } from "lucide-react";
import type { EEc8aFieldCrossCheck, MockEEc8aSubmitResult } from "#/lib/server/inec_grabber";

type Ec8aCrossCheckResultCardProps = {
  result: MockEEc8aSubmitResult;
};

    function formatStatusBadge(result: MockEEc8aSubmitResult) {
      if (!result.saved) {
        return {
          label: "Not Saved — Recheck Values",
          className: "bg-red-50 text-red-700 border-red-200",
        };
      }
        if (result.status === "ai_verified") {
          return {
            label: "Saved & Verified",
            className: "bg-[#3BA93B]/10 text-[#287828] border-[#3BA93B]/25",
          };
        }
        return {
          label: result.status || "Submitted",
          className: "bg-c-5 text-c-80 border-c-15",
        };
      }

      function CrossCheckTable({ title, rows }: { title: string; rows: EEc8aFieldCrossCheck[] }) {
        return (
          <div className="rounded-lg border border-c-15 overflow-hidden">
            <div className="bg-c-5 px-4 py-2.5 border-b border-c-15 flex items-center justify-between">
              <h4 className="text-[13px] font-semibold text-c-90">{title}</h4>
              <span className="text-[12px] text-c-50 tabular-nums">
                {rows.filter((r) => r.matches).length} / {rows.length} matched
              </span>
            </div>
            <table className="w-full text-[13px]">
              <thead className="bg-c-5/50 text-c-60 text-[11px] uppercase tracking-wide border-b border-c-10">
                <tr>
                  <th className="text-left font-medium px-4 py-2">Field</th>
                  <th className="text-right font-medium px-4 py-2">Declared</th>
                  <th className="text-right font-medium px-4 py-2">Extracted</th>
                  <th className="text-right font-medium px-4 py-2">Diff</th>
                  <th className="text-center font-medium px-4 py-2 w-24">Check</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-c-10">
                {rows.map((row) => {
                  const diff = row.declared - row.extracted;
                  return (
                    <tr key={row.field} className={row.matches ? "bg-white" : "bg-red-50/60"}>
                      <td className="px-4 py-2 font-medium text-c-100">{row.label}</td>
                      <td className="px-4 py-2 text-right tabular-nums text-c-90">
                        {row.declared.toLocaleString()}
                      </td>
                      <td className="px-4 py-2 text-right tabular-nums text-c-90">
                        {row.extracted.toLocaleString()}
                      </td>
                      <td
                        className={`px-4 py-2 text-right tabular-nums font-medium ${diff === 0 ? "text-c-40" : "text-red-600"
                          }`}
                      >
                        {diff === 0 ? "0" : diff > 0 ? `+${diff.toLocaleString()}` : diff.toLocaleString()}
                      </td>
                      <td className="px-4 py-2 text-center">
                        {row.matches ? (
                          <span className="inline-flex items-center gap-1 text-[12px] font-medium text-[#287828]">
                            <CheckCircle2 className="size-3.5 text-[#3BA93B]" />
                            Match
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1 text-[12px] font-medium text-red-700">
                            <XCircle className="size-3.5 text-red-600" />
                            Mismatch
                          </span>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        );
      }

      export function Ec8aCrossCheckResultCard({ result }: Ec8aCrossCheckResultCardProps) {
        const badge = formatStatusBadge(result);
        const ballotChecks = result.ballot_checks ?? [];
        const partyChecks = result.party_checks ?? [];
        const confidencePct = result.confidence_score
          ? `${(Number.parseFloat(result.confidence_score) * 100).toFixed(1)}%`
          : null;

        return (
          <div className="rounded-xl border border-c-15 bg-white p-6 space-y-5">
            <div className="flex items-start justify-between gap-4">
              <div className="space-y-1">
                <div className="flex items-center gap-2.5">
                  <h3 className="text-[15px] font-semibold text-c-100">
                    Extraction &amp; Cross-Check Result
                  </h3>
                  <span
                    className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-[12px] font-semibold ${badge.className}`}
                  >
                    {badge.label}
                  </span>
                </div>
                <p className="text-[12px] text-c-50 tabular-nums">
                  {result.saved ? `Result ID #${result.result_id}` : "Not saved to database"}
                  {confidencePct ? ` · Confidence ${confidencePct}` : ""}
                </p>
              </div>

              <a
                href={result.result_sheet_image_url}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 rounded-lg border border-c-20 px-3 py-1.5 text-[12px] font-medium text-c-80 hover:bg-c-5 shrink-0"
              >
                View Uploaded Sheet
                <ExternalLink className="size-3.5" />
              </a>
            </div>

            {result.saved && result.winner_parties && result.winner_parties.length > 0 && (
        <div className="rounded-lg border border-[#3BA93B]/25 bg-[#3BA93B]/5 px-4 py-3 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-[13px] font-semibold text-[#287828]">
            <Trophy className="size-4 text-[#3BA93B] shrink-0" />
            <span>
              {result.winner_outcome === "tie" ? "PU Tie:" : "PU Winner:"}{" "}
              <span className="text-c-100">{result.winner_parties.join(", ")}</span>
            </span>
          </div>
          <span className="text-[13px] font-semibold text-c-100 tabular-nums">
            {result.winner_votes.toLocaleString()} votes
          </span>
        </div>
      )}

      {result.disputed_reason && (
              <div className="rounded-lg border border-amber-200 bg-amber-50 p-3.5 flex items-start gap-2.5">
                <AlertTriangle className="size-4 text-amber-600 shrink-0 mt-0.5" />
                <div className="space-y-1 text-[12px] text-amber-900">
                  <p className="font-semibold">
                    Flagged for review
                    {result.dispute_codes.length > 0 && (
                      <span className="ml-1.5 font-normal text-amber-700">
                        ({result.dispute_codes.join(", ")})
                      </span>
                    )}
                  </p>
                  <p>{result.disputed_reason}</p>
                </div>
              </div>
            )}

            {result.ai_extracted && (
              <div className="grid grid-cols-2 gap-5 items-start">
                {ballotChecks.length > 0 && (
                  <CrossCheckTable title="Accreditation & Ballot Counts" rows={ballotChecks} />
                )}
                {partyChecks.length > 0 && (
                  <CrossCheckTable title="Per-Party Vote Counts" rows={partyChecks} />
                )}
              </div>
            )}
          </div>
        );
      }
