/**
 * @file Live Field Updates News View
 * @description News-style overview of polling unit reports, agent check-ins, and field updates.
 */

import { useRef } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight, Play, Quote } from "lucide-react";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates/")({
  head: () =>
    getPageHeader({
      title: "Live Field Updates | Free9ja Control Center",
    }),
  component: LiveFieldUpdatesNewsPage,
});

const LIVE_TIMELINE_UPDATES = [
  {
    time: "11m ago",
    text: "Accreditation and voting underway peacefully across 14 polling units in AMAC Ward 03",
  },
  {
    time: "26m ago",
    text: "LGA supervisor confirms BVAS replacement battery delivered to Garki PU 012",
  },
  {
    time: "41m ago",
    text: "High voter turnout observed at Ikeja Ward 05 with queues extending past 120m",
  },
  {
    time: "56m ago",
    text: "Security personnel restore order after brief queue dispute in Kano Municipal",
  },
];

const MIDDLE_THUMB_UPDATES = [
  {
    title: "Lagos East collation centre confirms receipt of early ward materials",
    image: "/nigerian_result_sheet_mockup.png",
  },
  {
    title: "Polling agents report smooth priority queue for elderly voters in Enugu",
    image: "/nigerian_polling_unit_booth.png",
  },
];

const MIDDLE_HEADLINES = [
  "BVAS biometric verification averaging 22 seconds per voter in Rivers Ward 08",
  "INEC ad-hoc staff arrive at Sabon Gari PU 004 after minor transit delay",
  "Ward supervisor flags low ink pad stock across three Kaduna South units",
  "Public sorting preparations begin ahead of 2:30 PM queue cutoff in Abuja",
];

const PRIORITY_UPDATES = [
  {
    title: "Missing EC8A duplicate copy reported at Nasarawa Ward 02; supervisor en route",
    image: "/nigerian_result_sheet_mockup.png",
  },
  {
    title: "Temporary weather pause in Port Harcourt Ward 11 due to heavy rainfall",
  },
  {
    title: "Agent check-in rate hits 94% across all 36 states and FCT",
  },
];

const SUPERVISOR_REPORTS = [
  {
    title: "Collation officers inspect ballot seals at Ekiti Central RAC",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    title: "Network latency spikes resolved on IReV upload gateway in Ogun State",
  },
  {
    title: "Supplementary ballot papers dispatched to Owerri Municipal Ward 07",
  },
];

const AGENT_NOTES = [
  {
    initials: "AO",
    title: "How rapid BVAS battery swaps prevented delays in rural wards",
    author: "Amina Okafor · FCT Supervisor",
  },
  {
    initials: "IB",
    title: "Why early queue management keeps afternoon collation on schedule",
    author: "Ibrahim Bello · Kano LGA Lead",
  },
];

const LATEST_FIELD_VIDEOS = [
  {
    title: "Queues stretch outside AMAC Ward 03 as accreditation opens on time",
    image: "/nigerian_polling_unit_booth.png",
    duration: "0:42",
  },
  {
    title: "Presiding officer displays empty ballot box before voting starts in Ikeja",
    image: "/nigerian_result_sheet_mockup.png",
    duration: "1:15",
  },
  {
    title: "Security agents clear blocked access road at Port Harcourt Ward 09",
    image: "/nigerian_polling_unit_booth.png",
    duration: "0:58",
  },
  {
    title: "Public ballot sorting and loud counting underway at Enugu North PU 014",
    image: "/nigerian_result_sheet_mockup.png",
    duration: "2:04",
  },
  {
    title: "Party agents verify EC8A signatures with INEC officer in Kano Municipal",
    image: "/nigerian_polling_unit_booth.png",
    duration: "1:31",
  },
  {
    title: "LGA supervisor inspects arriving ward collation bags at Ekiti RAC",
    image: "/nigerian_result_sheet_mockup.png",
    duration: "0:49",
  },
  {
    title: "Elderly and PWD voters given priority lane in Surulere Ward 02",
    image: "/nigerian_polling_unit_booth.png",
    duration: "0:37",
  },
  {
    title: "BVAS battery swap restores accreditation speed at Kaduna South PU 006",
    image: "/nigerian_result_sheet_mockup.png",
    duration: "1:08",
  },
];

const FEATURED_SIDE_ITEMS = [
  {
    tag: "COLLATION",
    title: "Ward collation centres open early across Lagos and Ogun ahead of evening tally",
    image: "/nigerian_result_sheet_mockup.png",
  },
  {
    title: "How solar-charged power banks kept BVAS units online in remote riverine wards",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    title: "Turnout surge recorded in urban polling units between 11:00 AM and 1:00 PM",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    tag: "FIELD BRIEF",
    title: "What party agents must verify before signing duplicate EC8A sheets",
    image: "/nigerian_result_sheet_mockup.png",
  },
];

const FEATURED_BOTTOM_ITEMS = [
  {
    title: "LGA supervisors complete mid-day logistics audit across 420 polling units",
    summary:
      "Regional coordinators confirmed backup ballot booklets and ink pads reached all flagged wards before the afternoon rush.",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    title: "IReV image clarity checks pass 96% in pilot states during early uploads",
    summary:
      "Agents using high-contrast capture guidelines submitted legible EC8A scans with fewer manual review flags.",
    image: "/nigerian_result_sheet_mockup.png",
  },
];

const MOST_POPULAR_UPDATES = [
  "High turnout and smooth BVAS accreditation reported across major wards",
  "EC8A result sheets verified and signed as early polling units conclude voting",
  "Ward supervisors confirm IReV transmission readiness ahead of counting",
  "Lagos East collation centre confirms receipt of early ward materials",
  "Missing EC8A duplicate copy reported at Nasarawa Ward 02; supervisor en route",
  "Security personnel restore order after brief queue dispute in Kano Municipal",
  "BVAS biometric verification averaging 22 seconds per voter in Rivers Ward 08",
  "Temporary weather pause in Port Harcourt Ward 11 due to heavy rainfall",
  "How rapid BVAS battery swaps prevented delays in rural wards",
  "Supplementary ballot papers dispatched to Owerri Municipal Ward 07",
];

const ANALYSIS_SIDE_ITEMS = [
  {
    title: "Early BVAS sync checks show 98% uptime across northern senatorial districts",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    title: "Why parallel EC8A photo backups protect ward collation integrity",
    image: "/nigerian_result_sheet_mockup.png",
  },
  {
    title: "Lessons from rapid response teams in high-density Lagos polling units",
    image: "/nigerian_polling_unit_booth.png",
  },
  {
    title: "How supervisor escalation protocols cut incident resolution time in half",
    image: "/nigerian_result_sheet_mockup.png",
  },
];

const ANALYSIS_BOTTOM_ITEMS = [
  {
    title: "Collation observers confirm transparent tallying across 18 LGA centres in Rivers",
    summary:
      "Party supervisors and independent observers verified public announcements of ward totals before final EC8C signing.",
    image: "/nigerian_result_sheet_mockup.png",
  },
  {
    title: "Mobile situation room alerts help deploy reserve agents to under-staffed wards",
    summary:
      "Automated check-in tracking flagged coverage gaps early in the morning, allowing LGA leads to reassign standby personnel.",
    image: "/nigerian_polling_unit_booth.png",
  },
];

function SectionHeader({ label }: { label: string }) {
  return (
    <div className="flex items-center gap-2 mb-3">
      <span className="w-1 h-4 bg-amber-500 rounded-xs shrink-0" />
      <h2 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
        {label}
      </h2>
    </div>
  );
}

function LiveFieldUpdatesNewsPage() {
  const videoRailRef = useRef<HTMLDivElement>(null);

  const scrollVideos = (direction: "left" | "right") => {
    const el = videoRailRef.current;
    if (!el) return;
    el.scrollBy({ left: direction === "right" ? 360 : -360, behavior: "smooth" });
  };

  return (
    <div className="space-y-8">
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* Left Column: Lead Story + Live Timeline + Secondary Split Card */}
        <div className="lg:col-span-6 space-y-6">
          {/* Hero Image with Overlapping Crimson Headline Banner */}
          <article className="group cursor-pointer">
            <div className="rounded-xl overflow-hidden bg-muted aspect-16/10">
              <img
                src="/nigerian_polling_unit_booth.png"
                alt="Polling unit live update"
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
              />
            </div>
            <div className="relative z-10 -mt-10 mx-4 rounded-xl bg-[#C8102E] text-white p-4 sm:p-5 shadow-md">
              <h1 className="text-lg sm:text-2xl font-bold leading-snug">
                High turnout and smooth BVAS accreditation reported across major wards
              </h1>
            </div>
          </article>

          {/* Live Timeline Bullets */}
          <div className="relative pl-6 space-y-3">
            <div className="absolute left-1.75 top-2 bottom-2 w-px bg-border" />
            {LIVE_TIMELINE_UPDATES.map((item) => (
              <div key={item.time} className="relative flex items-start gap-2 text-xs sm:text-sm leading-relaxed">
                <span className="absolute -left-6 top-1.5 size-3.5 rounded-full border border-[#C8102E] bg-background flex items-center justify-center shrink-0">
                  <span className="size-1.5 rounded-full bg-[#C8102E]" />
                </span>
                <p className="text-foreground">
                  <span className="font-semibold text-[#C8102E]">{item.time}:</span>{" "}
                  {item.text}
                </p>
              </div>
            ))}
          </div>

          {/* Bottom Horizontal Split Feature */}
          <article className="pt-5 border-t border-border grid grid-cols-1 sm:grid-cols-12 gap-4 items-start cursor-pointer group">
            <div className="sm:col-span-7 space-y-2">
              <h2 className="text-base sm:text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
                EC8A result sheets verified and signed as early polling units conclude voting
              </h2>
              <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed line-clamp-3">
                Presiding officers in early-opening wards have begun public sorting and ballot
                counting with party agents confirming duplicate EC8A copies on site.
              </p>
            </div>
            <div className="sm:col-span-5 rounded-lg overflow-hidden bg-muted aspect-16/10">
              <img
                src="/nigerian_result_sheet_mockup.png"
                alt="EC8A result sheet verification"
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
              />
            </div>
          </article>
        </div>

        {/* Middle Column: Secondary Visual Story + Compact Headlines */}
        <div className="lg:col-span-3 lg:border-l lg:border-border lg:pl-6 space-y-4">
          <article className="space-y-2.5 cursor-pointer group">
            <div className="rounded-xl overflow-hidden bg-muted aspect-16/10">
              <img
                src="/nigerian_result_sheet_mockup.png"
                alt="Collation centre readiness"
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
              />
            </div>
            <h2 className="text-base sm:text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
              Ward supervisors confirm IReV transmission readiness ahead of counting
            </h2>
          </article>

          <div className="divide-y divide-border border-t border-border">
            {MIDDLE_THUMB_UPDATES.map((item) => (
              <article
                key={item.title}
                className="py-3 flex items-start justify-between gap-3 cursor-pointer group"
              >
                <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors flex-1">
                  {item.title}
                </h3>
                <img
                  src={item.image}
                  alt={item.title}
                  className="w-22 h-14 rounded-lg object-cover bg-muted shrink-0"
                />
              </article>
            ))}

            {MIDDLE_HEADLINES.map((headline) => (
              <article key={headline} className="py-3 cursor-pointer group">
                <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors">
                  {headline}
                </h3>
              </article>
            ))}
          </div>
        </div>

        {/* Right Column: Categorized Feeds (Priority Updates, Supervisor Reports, Agent Notes) */}
        <div className="lg:col-span-3 lg:border-l lg:border-border lg:pl-6 space-y-6">
          {/* Priority Updates */}
          <section>
            <SectionHeader label="Priority Updates" />
            <div className="divide-y divide-border">
              {PRIORITY_UPDATES.map((item) => (
                <article
                  key={item.title}
                  className="py-2.5 first:pt-0 flex items-start justify-between gap-3 cursor-pointer group"
                >
                  <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors flex-1">
                    {item.title}
                  </h3>
                  {item.image && (
                    <img
                      src={item.image}
                      alt={item.title}
                      className="w-22 h-14 rounded-lg object-cover bg-muted shrink-0"
                    />
                  )}
                </article>
              ))}
            </div>
          </section>

          {/* Supervisor Reports */}
          <section>
            <SectionHeader label="Supervisor Reports" />
            <div className="divide-y divide-border">
              {SUPERVISOR_REPORTS.map((item) => (
                <article
                  key={item.title}
                  className="py-2.5 first:pt-0 flex items-start justify-between gap-3 cursor-pointer group"
                >
                  <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors flex-1">
                    {item.title}
                  </h3>
                  {item.image && (
                    <img
                      src={item.image}
                      alt={item.title}
                      className="w-22 h-14 rounded-lg object-cover bg-muted shrink-0"
                    />
                  )}
                </article>
              ))}
            </div>
          </section>

          {/* Agent Notes */}
          <section>
            <SectionHeader label="Field Notes" />
            <div className="divide-y divide-border">
              {AGENT_NOTES.map((note) => (
                <article
                  key={note.title}
                  className="py-3 first:pt-0 flex items-start gap-3 cursor-pointer group"
                >
                  <span className="size-11 rounded-full bg-sidebar-softer border border-border text-xs font-bold text-foreground flex items-center justify-center shrink-0">
                    {note.initials}
                  </span>
                  <div className="space-y-1 min-w-0">
                    <h3 className="text-xs sm:text-sm font-semibold leading-snug text-foreground group-hover:text-primary transition-colors">
                      {note.title}
                    </h3>
                    <p className="text-[11px] text-muted-foreground truncate">
                      {note.author}
                    </p>
                  </div>
                </article>
              ))}
            </div>
          </section>
        </div>
      </div>

      {/* Watch Latest Field Videos Reel */}
      <section className="pt-6 border-t border-border">
        <SectionHeader label="Watch Latest Videos" />

        <div className="relative group/rail">
          <div
            ref={videoRailRef}
            className="flex gap-3.5 overflow-x-auto scroll-smooth pb-2 no-scrollbar"
          >
            {LATEST_FIELD_VIDEOS.map((video) => (
              <article
                key={video.title}
                className="w-40 sm:w-44 shrink-0 space-y-2 cursor-pointer group"
              >
                <div className="relative rounded-xl overflow-hidden bg-muted aspect-9/14">
                  <img
                    src={video.image}
                    alt={video.title}
                    className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
                  />
                  <div className="absolute inset-0 bg-linear-to-t from-black/50 via-transparent to-transparent" />
                  <span className="absolute bottom-2.5 left-2.5 size-7 rounded-full bg-black/70 text-white flex items-center justify-center">
                    <Play className="size-3.5 fill-white ml-0.5" />
                  </span>
                  <span className="absolute bottom-2.5 right-2.5 px-1.5 py-0.5 rounded bg-black/70 text-[10px] font-semibold text-white">
                    {video.duration}
                  </span>
                </div>
                <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors line-clamp-3">
                  {video.title}
                </h3>
              </article>
            ))}
          </div>

          <button
            type="button"
            onClick={() => scrollVideos("left")}
            aria-label="Scroll videos left"
            className="hidden sm:flex absolute left-2 top-28 -translate-y-1/2 size-9 rounded-full bg-background/95 border border-border shadow-md items-center justify-center text-foreground hover:bg-muted transition opacity-0 group-hover/rail:opacity-100 cursor-pointer"
          >
            <ChevronLeft className="size-4" />
          </button>

          <button
            type="button"
            onClick={() => scrollVideos("right")}
            aria-label="Scroll videos right"
            className="flex absolute right-2 top-28 -translate-y-1/2 size-9 rounded-full bg-background/95 border border-border shadow-md items-center justify-center text-foreground hover:bg-muted transition cursor-pointer"
          >
            <ChevronRight className="size-4" />
          </button>
        </div>
      </section>

      {/* Featured + Most Popular Section */}
      <section className="pt-6 border-t border-border grid grid-cols-1 lg:grid-cols-12 gap-8">
        {/* Left: Featured */}
        <div className="lg:col-span-8 space-y-6">
          <div className="flex items-center gap-2">
            <span className="w-1 h-5 bg-amber-500 rounded-xs shrink-0" />
            <h2 className="text-xl font-bold text-foreground">Featured</h2>
          </div>

          {/* Top Featured Split: Main Card + 4 Compact Side Cards */}
          <div className="grid grid-cols-1 md:grid-cols-12 gap-5">
            <article className="md:col-span-6 space-y-3 cursor-pointer group">
              <div className="rounded-xl overflow-hidden bg-muted aspect-16/10">
                <img
                  src="/nigerian_polling_unit_booth.png"
                  alt="Featured field update"
                  className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                />
              </div>
              <h3 className="text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
                How real-time agent telemetry is speeding up collation transparency
              </h3>
              <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed line-clamp-3">
                Field supervisors across 36 states are cross-checking live polling unit check-ins
                with uploaded EC8A forms to catch discrepancies before final collation.
              </p>
            </article>

            <div className="md:col-span-6 space-y-4">
              {FEATURED_SIDE_ITEMS.map((item) => (
                <article
                  key={item.title}
                  className="flex items-start gap-3 cursor-pointer group"
                >
                  <img
                    src={item.image}
                    alt={item.title}
                    className="w-24 h-16 rounded-lg object-cover bg-muted shrink-0"
                  />
                  <div className="space-y-1 min-w-0">
                    {item.tag && (
                      <span className="block text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                        {item.tag}
                      </span>
                    )}
                    <h4 className="text-xs sm:text-sm font-semibold leading-snug text-foreground group-hover:text-primary transition-colors line-clamp-3">
                      {item.title}
                    </h4>
                  </div>
                </article>
              ))}
            </div>
          </div>

          {/* Bottom Featured Horizontal Split Rows */}
          <div className="divide-y divide-border border-t border-border">
            {FEATURED_BOTTOM_ITEMS.map((item) => (
              <article
                key={item.title}
                className="py-5 grid grid-cols-1 sm:grid-cols-12 gap-4 items-start cursor-pointer group"
              >
                <div className="sm:col-span-8 space-y-2">
                  <h3 className="text-base sm:text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
                    {item.title}
                  </h3>
                  <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed line-clamp-2">
                    {item.summary}
                  </p>
                </div>
                <div className="sm:col-span-4 rounded-xl overflow-hidden bg-muted aspect-16/10">
                  <img
                    src={item.image}
                    alt={item.title}
                    className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                  />
                </div>
              </article>
            ))}
          </div>
        </div>

        {/* Right: Most Popular Numbered List */}
        <aside className="lg:col-span-4 lg:border-l lg:border-border lg:pl-6">
          <div className="flex items-center gap-2 mb-4">
            <h2 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
              Most Popular
            </h2>
            <span className="size-1.5 rounded-full bg-amber-500 shrink-0" />
          </div>

          <ol className="divide-y divide-border">
            {MOST_POPULAR_UPDATES.map((headline, idx) => (
              <li key={headline}>
                <article className="py-3 flex items-start gap-3 cursor-pointer group">
                  <span className="text-2xl font-light text-muted-foreground/70 w-7 shrink-0 leading-none tabular-nums">
                    {idx + 1}
                  </span>
                  <h3 className="text-xs sm:text-sm font-medium leading-snug text-foreground group-hover:text-primary transition-colors">
                    {headline}
                  </h3>
                </article>
              </li>
            ))}
          </ol>
        </aside>
      </section>

      {/* Field Analysis (Opinion-style) + Follow-up Reports Section */}
      <section className="pt-6 border-t border-border space-y-6">
        <div className="flex items-center gap-2">
          <span className="w-1 h-5 bg-amber-500 rounded-xs shrink-0" />
          <h2 className="text-xl font-bold text-foreground">Field Analysis</h2>
        </div>

        {/* Top 2-Column Split: Lead Analysis + 4 Compact Quote Cards */}
        <div className="grid grid-cols-1 md:grid-cols-12 gap-6">
          <article className="md:col-span-6 space-y-3 cursor-pointer group">
            <div className="relative rounded-xl overflow-hidden bg-muted aspect-16/10">
              <img
                src="/nigerian_polling_unit_booth.png"
                alt="Field analysis lead"
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
              />
              <span className="absolute bottom-2.5 left-2.5 size-6 rounded-full bg-black/85 text-white flex items-center justify-center">
                <Quote className="size-3 fill-white" />
              </span>
            </div>
            <div className="space-y-1.5">
              <span className="block text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                Field Analysis
              </span>
              <h3 className="text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
                Securing polling unit integrity starts with timely agent verification
              </h3>
              <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed line-clamp-3">
                Coordinated check-ins and verified EC8A uploads give situation room analysts
                an unbroken audit trail from opening queues to final collation.
              </p>
            </div>
          </article>

          <div className="md:col-span-6 flex flex-col justify-between gap-4">
            <div className="space-y-4">
              {ANALYSIS_SIDE_ITEMS.map((item) => (
                <article
                  key={item.title}
                  className="flex items-start gap-3 cursor-pointer group"
                >
                  <div className="relative w-24 h-16 rounded-lg overflow-hidden bg-muted shrink-0">
                    <img
                      src={item.image}
                      alt={item.title}
                      className="w-full h-full object-cover"
                    />
                    <span className="absolute bottom-1.5 left-1.5 size-5 rounded-full bg-black/85 text-white flex items-center justify-center">
                      <Quote className="size-2.5 fill-white" />
                    </span>
                  </div>
                  <div className="space-y-1 min-w-0">
                    <span className="block text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                      Field Analysis
                    </span>
                    <h4 className="text-xs sm:text-sm font-semibold leading-snug text-foreground group-hover:text-primary transition-colors line-clamp-2">
                      {item.title}
                    </h4>
                  </div>
                </article>
              ))}
            </div>

            <div className="flex justify-end">
              <button
                type="button"
                className="text-xs font-medium text-muted-foreground hover:text-primary transition-colors cursor-pointer"
              >
                See full coverage
              </button>
            </div>
          </div>
        </div>

        {/* Bottom Horizontal Split Rows */}
        <div className="divide-y divide-border border-t border-border">
          {ANALYSIS_BOTTOM_ITEMS.map((item) => (
            <article
              key={item.title}
              className="py-5 grid grid-cols-1 sm:grid-cols-12 gap-4 items-start cursor-pointer group"
            >
              <div className="sm:col-span-8 space-y-2">
                <h3 className="text-base sm:text-lg font-bold leading-snug text-foreground group-hover:text-primary transition-colors">
                  {item.title}
                </h3>
                <p className="text-xs sm:text-sm text-muted-foreground leading-relaxed line-clamp-2">
                  {item.summary}
                </p>
              </div>
              <div className="sm:col-span-4 rounded-xl overflow-hidden bg-muted aspect-16/10">
                <img
                  src={item.image}
                  alt={item.title}
                  className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                />
              </div>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
