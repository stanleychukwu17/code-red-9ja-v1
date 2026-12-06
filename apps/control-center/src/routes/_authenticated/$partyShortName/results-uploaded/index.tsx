/**
 * @file Results Uploaded View
 * @description Tracks polling unit EC8A and collation result sheets uploaded from the field.
 */

import { createFileRoute } from "@tanstack/react-router";
import { ArrowRight, Award, CheckCircle2, ChevronRight, Download } from "lucide-react";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/results-uploaded/")({
  head: () => getPageHeader({
    title: "Results Uploaded",
  }),
  component: ResultsUploadedPage,
});

type ResultSheetCardData = {
  id: string;
  image: string;
  state: string;
  lga: string;
  puCode: string;
  results: {
    party: string;
    partyColor: string;
    barColor: string;
    votes: number;
    candidate: string;
    isLeader?: boolean;
  }[];
};

const SAMPLE_UPLOADED_RESULT: ResultSheetCardData = {
  id: "pu-10-15-179",
  image: "/nigerian_result_sheet_mockup.png",
  state: "Lagos state",
  lga: "Bwari",
  puCode: "10/15/179",
  results: [
    {
      party: "APC",
      partyColor: "bg-emerald-600 text-white",
      barColor: "bg-emerald-500",
      votes: 450,
      candidate: "Atiku",
      isLeader: true,
    },
    {
      party: "NDC",
      partyColor: "bg-indigo-700 text-white",
      barColor: "bg-indigo-500",
      votes: 120,
      candidate: "Peter Obi",
    },
  ],
};

function CandidateBreakdownList({
  results,
}: {
  results: ResultSheetCardData["results"];
}) {
  const maxVotes = Math.max(...results.map((r) => r.votes), 1);

  return (
    <div className="space-y-4">
      {results.map((row) => {
        const widthPct = Math.max(12, Math.round((row.votes / maxVotes) * 100));
        const initials = row.candidate
          .split(" ")
          .map((n) => n[0])
          .join("")
          .slice(0, 2)
          .toUpperCase();

        return (
          <div key={row.party} className="flex items-center gap-3">
            <span
              className={`size-10 rounded-full flex items-center justify-center text-[11px] font-bold shrink-0 ${row.partyColor}`}
            >
              {row.party}
            </span>

            <div className="flex-1 min-w-0 space-y-1.5">
              {row.isLeader && (
                <span className="inline-flex items-center gap-1 rounded-md bg-emerald-500 px-2 py-0.5 text-[11px] font-semibold text-white">
                  <Award className="size-3" />
                  Leader
                </span>
              )}

              <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                <div
                  className={`h-full rounded-full ${row.barColor}`}
                  style={{ width: `${widthPct}%` }}
                />
              </div>

              <div className="flex items-center justify-between gap-2 text-xs font-semibold text-foreground">
                <span className="tabular-nums">
                  {row.party} - {row.votes}
                </span>
                <span className="inline-flex items-center gap-1.5 text-muted-foreground font-medium truncate">
                  <span className="size-4 rounded-full bg-muted border border-border text-[9px] font-bold text-foreground flex items-center justify-center shrink-0">
                    {initials}
                  </span>
                  <span className="truncate">{row.candidate}</span>
                </span>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

function ResultSheetCard({ item }: { item: ResultSheetCardData }) {
  return (
    <article className="space-y-4">
      {/* Uploaded EC8A Sheet Image */}
      <div className="rounded-2xl overflow-hidden bg-muted aspect-4/5 border border-border/60">
        <img
          src={item.image}
          alt={`Result sheet for PU ${item.puCode}`}
          className="w-full h-full object-cover"
        />
      </div>

      {/* Location Metadata Strip */}
      <div className="grid grid-cols-3 divide-x divide-border rounded-2xl bg-muted/60 px-3 py-3 text-center">
        <div className="px-2">
          <p className="text-[11px] text-muted-foreground">State</p>
          <p className="text-xs font-semibold text-foreground truncate">{item.state}</p>
        </div>
        <div className="px-2">
          <p className="text-[11px] text-muted-foreground">LGA</p>
          <p className="text-xs font-semibold text-foreground truncate">{item.lga}</p>
        </div>
        <div className="px-2">
          <p className="text-[11px] text-muted-foreground">PU Code</p>
          <p className="text-xs font-semibold text-foreground tabular-nums truncate">
            {item.puCode}
          </p>
        </div>
      </div>

      {/* Party / Candidate Breakdown */}
      <div className="px-1">
        <CandidateBreakdownList results={item.results} />
      </div>
    </article>
  );
}

function UploadSummaryCard({
  title,
  linkLabel,
  results,
}: {
  title: string;
  linkLabel: string;
  results: ResultSheetCardData["results"];
}) {
  return (
    <section className="space-y-3">
      <h3 className="text-sm sm:text-base font-bold text-foreground px-1">{title}</h3>
      <div className="rounded-2xl bg-muted/60 p-4">
        <CandidateBreakdownList results={results} />
      </div>
      <div className="flex justify-center">
        <button
          type="button"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-blue-600 hover:underline cursor-pointer"
        >
          <span>{linkLabel}</span>
          <ArrowRight className="size-3.5" />
        </button>
      </div>
    </section>
  );
}

const SAMPLE_UPLOAD_ROW = {
  id: "row-1",
  agentName: "Moses tamara",
  initials: "MT",
  description: "EC8A result sheet from polling unit uploaded @8:15pm",
  pu: "17/15/4590",
  lga: "bwari",
  state: "Abuja",
  agentImage: "/nigerian_result_sheet_mockup.png",
  inecImage: "/nigerian_result_sheet_mockup.png",
  matchesInec: true,
};

function AgentUploadRow({ item }: { item: typeof SAMPLE_UPLOAD_ROW }) {
  return (
    <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 rounded-2xl border border-sidebar-mobile bg-sidebar-softer/50 p-4">
      {/* Left: Avatar + Agent & PU Details */}
      <div className="flex items-start gap-3.5 min-w-0">
        <span className="size-12 rounded-full ring-2 ring-blue-500 bg-muted text-xs font-bold text-foreground flex items-center justify-center shrink-0">
          {item.initials}
        </span>

        <div className="space-y-1 min-w-0">
          <h3 className="text-sm sm:text-base font-medium text-foreground truncate">
            {item.agentName}
          </h3>
          <p className="text-xs sm:text-sm text-foreground/90">
            {item.description}
          </p>
          <div className="flex flex-wrap items-center gap-4 pt-1 text-[11px] font-semibold text-muted-foreground">
            <span>PU: {item.pu}</span>
            <span>LGA: {item.lga}</span>
            <span>State: {item.state}</span>
          </div>
        </div>
      </div>

      {/* Right: Agent vs INEC Sheet Thumbnails + Match Pill */}
      <div className="flex flex-col items-end gap-2 shrink-0">
        <div className="flex items-end gap-3">
          <div className="flex flex-col items-center gap-1">
            <span className="text-[11px] font-semibold text-foreground">Agent</span>
            <div className="relative w-15 h-20 rounded-lg overflow-hidden border border-border bg-muted">
              <img
                src={item.agentImage}
                alt="Agent uploaded sheet"
                className="w-full h-full object-cover"
              />
              <span className="absolute inset-0 flex items-center justify-center bg-black/15">
                <CheckCircle2 className="size-5 text-emerald-500 fill-white" />
              </span>
            </div>
          </div>

          <div className="flex flex-col items-center gap-1">
            <span className="text-[11px] font-semibold text-foreground border-b-2 border-blue-500 px-1">
              Inec
            </span>
            <div className="relative w-15 h-20 rounded-lg overflow-hidden border border-border bg-muted">
              <img
                src={item.inecImage}
                alt="INEC uploaded sheet"
                className="w-full h-full object-cover"
              />
              <span className="absolute inset-0 flex items-center justify-center bg-black/15">
                <CheckCircle2 className="size-5 text-emerald-500 fill-white" />
              </span>
            </div>
          </div>
        </div>

        {item.matchesInec && (
          <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500 px-2.5 py-0.5 text-[11px] font-medium text-white">
            <CheckCircle2 className="size-3" />
            matches with inec result
          </span>
        )}
      </div>
    </div>
  );
}

function ResultsUploadedPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <nav aria-label="Location breadcrumb" className="flex items-center gap-2 text-lg font-semibold text-foreground">
          <button type="button" className="hover:text-primary transition-colors cursor-pointer">
            Abuja
          </button>
          <ChevronRight className="size-4 text-muted-foreground shrink-0" />
          <button type="button" className="hover:text-primary transition-colors cursor-pointer">
            Bwari
          </button>
        </nav>

        <button
          type="button"
          className="inline-flex items-center gap-2 rounded-full bg-foreground px-4 py-2 text-xs font-semibold text-background hover:opacity-90 transition-opacity shrink-0 cursor-pointer"
        >
          <Download className="size-3.5" />
          <span>Export this data</span>
        </button>
      </div>
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <div className="lg:col-span-3">
          <ResultSheetCard item={SAMPLE_UPLOADED_RESULT} />
        </div>
        <div className="lg:col-span-6">
          <AgentUploadRow item={SAMPLE_UPLOAD_ROW} />
        </div>
        <div className="lg:col-span-3 space-y-8">
          <UploadSummaryCard
            title="From agent uploads in Bwari"
            linkLabel="See agent figures"
            results={SAMPLE_UPLOADED_RESULT.results}
          />
          <UploadSummaryCard
            title="From inec uploads in Bwari"
            linkLabel="See inec figures"
            results={SAMPLE_UPLOADED_RESULT.results}
          />
        </div>
      </div>
    </div>
  );
}
