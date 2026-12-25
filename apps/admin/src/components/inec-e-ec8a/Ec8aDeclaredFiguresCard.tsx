import { useMemo } from "react";
import { AlertTriangle, CheckCircle2, RefreshCw } from "lucide-react";
import { useParties } from "#/hooks/useParties";

export type BallotCounts = {
  registered_voters: string;
  accredited_voters: string;
  votes_cast: string;
  valid_votes: string;
  rejected_votes: string;
};

export const EMPTY_BALLOT_COUNTS: BallotCounts = {
  registered_voters: "",
  accredited_voters: "",
  votes_cast: "",
  valid_votes: "",
  rejected_votes: "",
};

const BALLOT_FIELDS: { key: keyof BallotCounts; label: string; hint: string }[] = [
  { key: "registered_voters", label: "Registered Voters", hint: "From BVAS / register" },
  { key: "accredited_voters", label: "Accredited Voters", hint: "Accredited at PU" },
  { key: "votes_cast", label: "Total Votes Cast", hint: "Valid + rejected" },
  { key: "valid_votes", label: "Total Valid Votes", hint: "Sum of party votes" },
  { key: "rejected_votes", label: "Rejected Votes", hint: "Invalid / void ballots" },
];

const NUMERIC_INPUT_CLASS =
  "w-full h-10 px-3 rounded-lg border border-c-20 bg-white text-[14px] font-medium text-c-100 tabular-nums placeholder:text-c-40 focus:outline-none focus:border-[#3BA93B] focus:ring-1 focus:ring-[#3BA93B] transition-colors";

function sanitizeDigits(value: string) {
  return value.replace(/\D/g, "");
}

function parseOptionalInt(value: string): number | null {
  if (!value.trim()) return null;
  const parsed = Number.parseInt(value, 10);
  return Number.isNaN(parsed) ? null : parsed;
}

type Ec8aDeclaredFiguresCardProps = {
  ballotCounts: BallotCounts;
  onBallotCountsChange: (next: BallotCounts) => void;
  partyVotes: Record<string, string>;
  onPartyVotesChange: (next: Record<string, string>) => void;
};

export function Ec8aDeclaredFiguresCard({
  ballotCounts,
  onBallotCountsChange,
  partyVotes,
  onPartyVotesChange,
}: Ec8aDeclaredFiguresCardProps) {
  const { data: parties = [], isLoading, isError, refetch } = useParties();

  const sortedParties = useMemo(
    () => [...parties].sort((a, b) => a.short_name.localeCompare(b.short_name)),
    [parties],
  );

  const handleBallotChange = (key: keyof BallotCounts, rawValue: string) => {
    onBallotCountsChange({
      ...ballotCounts,
      [key]: sanitizeDigits(rawValue),
    });
  };

  const handlePartyVoteChange = (shortName: string, rawValue: string) => {
    onPartyVotesChange({
      ...partyVotes,
      [shortName]: sanitizeDigits(rawValue),
    });
  };

  // Derive quick arithmetic checks so the admin can spot typos (or intentionally test bad sheets).
  const checks = useMemo(() => {
    const registered = parseOptionalInt(ballotCounts.registered_voters);
    const accredited = parseOptionalInt(ballotCounts.accredited_voters);
    const cast = parseOptionalInt(ballotCounts.votes_cast);
    const valid = parseOptionalInt(ballotCounts.valid_votes);
    const rejected = parseOptionalInt(ballotCounts.rejected_votes);

    const hasAnyPartyVote = Object.values(partyVotes).some((v) => v.trim() !== "");
    const partySum = Object.values(partyVotes).reduce(
      (sum, v) => sum + (parseOptionalInt(v) ?? 0),
      0,
    );

    const warnings: string[] = [];
    if (accredited !== null && registered !== null && accredited > registered) {
      warnings.push(
        `Accredited (${accredited.toLocaleString()}) exceeds registered (${registered.toLocaleString()})`,
      );
    }
    if (cast !== null && accredited !== null && cast > accredited) {
      warnings.push(
        `Votes cast (${cast.toLocaleString()}) exceeds accredited (${accredited.toLocaleString()})`,
      );
    }
    if (valid !== null && rejected !== null && cast !== null && valid + rejected !== cast) {
      warnings.push(
        `Valid + rejected (${(valid + rejected).toLocaleString()}) ≠ votes cast (${cast.toLocaleString()})`,
      );
    }
    if (hasAnyPartyVote && valid !== null && partySum !== valid) {
      warnings.push(
        `Party sum (${partySum.toLocaleString()}) ≠ valid votes (${valid.toLocaleString()})`,
      );
    }

    const hasAnyInput =
      registered !== null ||
      accredited !== null ||
      cast !== null ||
      valid !== null ||
      rejected !== null ||
      hasAnyPartyVote;

    return { partySum, hasAnyPartyVote, hasAnyInput, warnings };
  }, [ballotCounts, partyVotes]);

  return (
    <div className="rounded-xl border border-c-15 bg-white p-6 space-y-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h3 className="text-[15px] font-semibold text-c-100">
            4. Declared Figures (Backend Cross-Check)
          </h3>
          <p className="text-[12px] text-c-50 mt-0.5">
            Enter the accreditation counts, ballot totals, and per-party votes so the backend can cross-check them against the extracted EC8A sheet.
          </p>
        </div>

        <span className="inline-flex items-center rounded-full bg-c-5 border border-c-15 px-3 py-1 text-[12px] font-medium text-c-70 shrink-0 tabular-nums">
          Party Votes Sum: <strong className="ml-1 text-c-100">{checks.partySum.toLocaleString()}</strong>
        </span>
      </div>

      {/* Accreditation & ballot counts */}
      <div className="space-y-3">
        <h4 className="text-[13px] font-semibold text-c-90">
          Accreditation &amp; Ballot Counts
        </h4>
        <div className="grid grid-cols-5 gap-4">
          {BALLOT_FIELDS.map(({ key, label, hint }) => (
            <div key={key}>
              <label
                htmlFor={`ec8a-${key}`}
                className="block text-[12px] font-medium text-c-80 mb-1"
              >
                {label}
              </label>
              <input
                id={`ec8a-${key}`}
                type="text"
                inputMode="numeric"
                placeholder="0"
                value={ballotCounts[key]}
                onChange={(e) => handleBallotChange(key, e.target.value)}
                className={NUMERIC_INPUT_CLASS}
              />
              <p className="text-[11px] text-c-50 mt-1">{hint}</p>
            </div>
          ))}
        </div>
      </div>

      <div className="border-t border-c-10" />

      {/* Per-party vote counts */}
      <div className="space-y-3">
        <div className="flex items-center justify-between gap-2">
          <h4 className="text-[13px] font-semibold text-c-90">
            Per-Party Vote Counts
            {sortedParties.length > 0 && (
              <span className="ml-1.5 text-[12px] font-normal text-c-50">
                ({sortedParties.length} parties)
              </span>
            )}
          </h4>
        </div>

        {isLoading ? (
          <div className="grid grid-cols-6 gap-3">
            {Array.from({ length: 18 }).map((_, idx) => (
              <div
                key={idx}
                className="h-[68px] rounded-lg border border-c-10 bg-c-5 animate-pulse"
              />
            ))}
          </div>
        ) : isError ? (
          <div className="rounded-lg border border-red-200 bg-red-50 p-4 flex items-center justify-between gap-3">
            <p className="text-[13px] text-red-700">Failed to load political parties.</p>
            <button
              type="button"
              onClick={() => refetch()}
              className="inline-flex items-center gap-1.5 rounded-lg border border-red-200 bg-white px-3 py-1.5 text-[12px] font-medium text-red-700 hover:bg-red-50 cursor-pointer"
            >
              <RefreshCw className="size-3.5" />
              Retry
            </button>
          </div>
        ) : (
          <div className="grid grid-cols-6 gap-3">
            {sortedParties.map((party) => (
              <div
                key={party.id}
                className="rounded-lg border border-c-15 bg-c-5/40 p-2.5 space-y-2 focus-within:border-[#3BA93B] focus-within:bg-white transition-colors"
              >
                <label
                  htmlFor={`ec8a-party-${party.short_name}`}
                  className="flex items-center gap-2 min-w-0 cursor-pointer"
                >
                  {party.logo ? (
                    <img
                      src={party.logo}
                      alt={party.short_name}
                      className="size-5 rounded-full object-cover shrink-0 bg-white border border-c-15"
                    />
                  ) : (
                    <span className="size-5 rounded-full bg-c-15 shrink-0" />
                  )}
                  <span
                    className="text-[12px] font-semibold text-c-100 truncate"
                    title={party.name}
                  >
                    {party.short_name}
                  </span>
                </label>

                <input
                  id={`ec8a-party-${party.short_name}`}
                  type="text"
                  inputMode="numeric"
                  placeholder="0"
                  value={partyVotes[party.short_name] ?? ""}
                  onChange={(e) => handlePartyVoteChange(party.short_name, e.target.value)}
                  className="w-full h-9 px-2.5 rounded-md border border-c-20 bg-white text-[13px] font-medium text-c-100 tabular-nums placeholder:text-c-40 focus:outline-none focus:border-[#3BA93B] focus:ring-1 focus:ring-[#3BA93B]"
                />
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Live arithmetic status */}
      {checks.hasAnyInput && (
        checks.warnings.length > 0 ? (
          <div className="rounded-lg border border-amber-200 bg-amber-50 p-3.5 flex items-start gap-2.5">
            <AlertTriangle className="size-4 text-amber-600 shrink-0 mt-0.5" />
            <div className="space-y-1 text-[12px] text-amber-800">
              <p className="font-semibold">Arithmetic mismatch detected</p>
              <ul className="list-disc list-inside space-y-0.5">
                {checks.warnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            </div>
          </div>
        ) : (
          <div className="rounded-lg border border-[#3BA93B]/25 bg-[#3BA93B]/5 p-3 flex items-center gap-2 text-[12px] text-[#287828] font-medium">
            <CheckCircle2 className="size-4 text-[#3BA93B] shrink-0" />
            Declared figures are internally consistent.
          </div>
        )
      )}
    </div>
  );
}
