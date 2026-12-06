import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { getLiveFieldNewsLead } from "#/lib/server/polling-unit-updates";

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

export function SectionHeader({ label }: { label: string }) {
  return (
    <div className="flex items-center gap-2 mb-3">
      <span className="w-1 h-4 bg-primary rounded-xs shrink-0" />
      <h2 className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
        {label}
      </h2>
    </div>
  );
}

/**
 * Top 3-column newsroom grid showing the lead story, live timeline,
 * secondary headlines, and categorized supervisor/agent feeds.
 */
export function NewsLeadSection() {
  const {
    stateId,
    selectorType,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
    pollingUnitId,
  } = useOperationalFilters();

  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const fetchNewsLead = useServerFn(getLiveFieldNewsLead);

  useQuery({
    queryKey: [
      "live-field-updates-lead",
      party?.id,
      selectedGroup?.id,
      stateId,
      selectorType,
      senatorialDistrictId,
      federalConstituencyId,
      stateConstituencyId,
      lgaId,
      wardId,
      pollingUnitId,
    ],
    queryFn: () =>
      fetchNewsLead({
        data: {
          partyId: party?.id as number,
          electionGroupId: selectedGroup?.id,
          stateId,
          selectorType,
          senatorialDistrictId,
          federalConstituencyId,
          stateAssemblyConstituencyId: stateConstituencyId,
          lgaId,
          wardId,
          pollingUnitId,
        },
      }),
    enabled: Boolean(party?.id && selectedGroup?.id),
  });

  return (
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
  );
}
