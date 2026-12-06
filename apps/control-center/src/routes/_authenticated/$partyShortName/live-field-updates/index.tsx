/**
 * @file Live Field Updates News View
 * @description News-style overview of polling unit reports, agent check-ins, and field updates.
 */

import { createFileRoute } from "@tanstack/react-router";
import { Quote } from "lucide-react";
import { getPageHeader } from "#/lib/shared/meta";
import { LiveFieldUpdatesHeader } from "#/components/live-field-updates/LiveFieldUpdatesHeader";
import { NewsLeadSection, SectionHeader } from "#/components/live-field-updates/NewsLeadSection";
import { LatestFieldVideosSection } from "#/components/live-field-updates/LatestFieldVideosSection";

export const Route = createFileRoute("/_authenticated/$partyShortName/live-field-updates/")({
  head: () => getPageHeader({
    title: "Live Field Updates",
  }),
  component: LiveFieldUpdatesNewsPage,
});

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

function LiveFieldUpdatesNewsPage() {
  return (
    <div className="space-y-8">
      <div className="space-y-6">
        <LiveFieldUpdatesHeader />

        <NewsLeadSection />
      </div>

      {/* Watch Latest Field Videos Reel */}
      <LatestFieldVideosSection />

      {/* Featured + Most Popular Section */}
      <section className="pt-6 border-t border-border grid grid-cols-1 lg:grid-cols-12 gap-8">
        {/* Left: Featured */}
        <div className="lg:col-span-8 space-y-6">
          <div className="flex items-center gap-2">
            <span className="w-1 h-5 bg-primary rounded-xs shrink-0" />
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
            <span className="size-1.5 rounded-full bg-primary shrink-0" />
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
          <span className="w-1 h-5 bg-primary rounded-xs shrink-0" />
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
