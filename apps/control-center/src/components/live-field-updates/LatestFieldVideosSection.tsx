import { useRef } from "react";
import { ChevronLeft, ChevronRight, Play } from "lucide-react";
import { SectionHeader } from "#/components/live-field-updates/NewsLeadSection";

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

/**
 * Horizontal reel of the latest field videos with left/right scroll controls.
 */
export function LatestFieldVideosSection() {
  const videoRailRef = useRef<HTMLDivElement>(null);

  const scrollVideos = (direction: "left" | "right") => {
    const el = videoRailRef.current;
    if (!el) return;
    el.scrollBy({ left: direction === "right" ? 360 : -360, behavior: "smooth" });
  };

  return (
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
  );
}
