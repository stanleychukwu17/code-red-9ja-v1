/**
 * Top KPI summary header for the Result Analysis layout.
 * Will be wired to the backend summary endpoint in Step 2.
 */
export function ResultAnalysisSummaryHeader({ displayParty }: { displayParty: string }) {
  const summaryCards = [
    { label: "Clean Agent vs Flagged INEC", value: "0 / 0", sub: "Pending summary query" },
    { label: `${displayParty} Flagged & Lost PUs`, value: "0", sub: "Disputed PUs lost" },
    { label: "INEC Mismatch & Lost", value: "0 / 0", sub: "Differing PUs / Lost" },
    { label: "Over-Voting PUs", value: "0", sub: "Votes > Accredited" },
    { label: "Issues & Lost PUs", value: "0", sub: "Incident-linked losses" },
  ];

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
      {summaryCards.map((card) => (
        <div
          key={card.label}
          className="rounded-2xl border border-border bg-card px-4 py-3.5 space-y-1"
        >
          <p className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground truncate">
            {card.label}
          </p>
          <p className="text-2xl font-black tracking-tight text-foreground tabular-nums">
            {card.value}
          </p>
          <p className="text-xs text-muted-foreground truncate">{card.sub}</p>
        </div>
      ))}
    </div>
  );
}
