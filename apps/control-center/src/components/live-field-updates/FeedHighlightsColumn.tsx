import { useState } from "react";
import { ChevronLeft, ChevronRight, Play } from "lucide-react";
import { getCloudflareThumbnailUrl } from "#/lib/shared/media";

export type FeedMediaItem = {
  id: number;
  update_id: number;
  media_type: "image" | "video" | "audio";
  url: string;
  thumbnail_url?: string | null;
  duration_seconds?: number | null;
};

export type FeedUpdateItem = {
  id: number;
  role_type: string;
  user_id: number;
  polling_unit_id?: number | null;
  has_issues?: boolean;
  is_emergency: boolean;
  title?: string | null;
  message: string;
  has_media: boolean;
  created_at?: string;
  user_first_name: string;
  user_last_name: string;
  user_username?: string | null;
  user_avatar?: string | null;
  polling_unit_name?: string | null;
  polling_unit_code?: string | null;
  state_name?: string | null;
  lga_name?: string | null;
  ward_name?: string | null;
  status_category_name?: string | null;
  status_category_color?: string | null;
  status_option_name?: string | null;
  media: FeedMediaItem[];
};

type FeedHighlightsColumnProps = {
  updates: FeedUpdateItem[];
};

/**
 * Left-hand story-style Highlights column built from recent updates that include image/video media.
 */
export function FeedHighlightsColumn({ updates }: FeedHighlightsColumnProps) {
  const highlights = updates.flatMap((u) =>
    (u.media ?? [])
      .filter((m) => m.media_type === "image" || m.media_type === "video")
      .map((m) => ({
        media: m,
        update: u,
      })),
  );

  const [activeIndex, setActiveIndex] = useState(0);
  const safeIndex = highlights.length > 0 ? Math.min(activeIndex, highlights.length - 1) : 0;
  const current = highlights[safeIndex];

  const userName = current
    ? `${current.update.user_first_name} ${current.update.user_last_name}`.trim()
    : "";
  const avatarUrl =
    current?.update.user_avatar ||
    `https://ui-avatars.com/api/?name=${encodeURIComponent(userName || "Agent")}&background=random`;

  return (
    <aside className="space-y-4">
      {/* Section Heading with lime-green accent bar */}
      <div className="inline-block">
        <h2 className="text-lg font-semibold text-foreground leading-tight">Highlights</h2>
        <div className="h-1.5 w-full rounded-full bg-linear-to-r from-lime-400 to-lime-300/60 -mt-1" />
      </div>

      {!current ? (
        <div className="aspect-9/16 w-full rounded-2xl border border-dashed border-border bg-muted/30 flex items-center justify-center p-4 text-center text-xs text-muted-foreground">
          Field photo and video highlights will appear here as agents upload media.
        </div>
      ) : (
        <div className="relative aspect-9/16 w-full rounded-2xl overflow-hidden bg-black border border-border/60 shadow-sm group">
          {/* Top Story Progress Bars */}
          <div className="absolute top-2.5 inset-x-3 z-20 flex gap-1">
            {highlights.slice(0, 8).map((item, idx) => (
              <button
                key={item.media.id}
                type="button"
                aria-label={`Highlight ${idx + 1}`}
                onClick={() => setActiveIndex(idx)}
                className="flex-1 h-1 rounded-full bg-white/30 overflow-hidden cursor-pointer"
              >
                <div
                  className={`h-full rounded-full transition-all ${idx <= safeIndex ? "bg-white w-full" : "w-0"
                    }`}
                />
              </button>
            ))}
          </div>

          {/* User Avatar & Name Overlay */}
          <div className="absolute top-6 left-3 right-3 z-20 flex items-center gap-2">
            <img
              src={avatarUrl}
              alt={userName}
              className="size-8 rounded-full object-cover border border-white/70 shrink-0"
            />
            <div className="min-w-0">
              <p className="text-xs font-semibold text-white truncate drop-shadow">{userName}</p>
              {current.update.polling_unit_name && (
                <p className="text-[10px] text-white/80 truncate drop-shadow">
                  {current.update.polling_unit_name}
                </p>
              )}
            </div>
          </div>

          {/* Story Media */}
          {current.media.media_type === "video" ? (
            <div className="relative w-full h-full">
              <video
                key={current.media.url}
                src={current.media.url}
                poster={current.media.thumbnail_url || undefined}
                controls
                playsInline
                className="w-full h-full object-cover"
              />
              <span className="pointer-events-none absolute bottom-12 right-3 inline-flex items-center gap-1 rounded-full bg-black/60 px-2 py-0.5 text-[10px] font-medium text-white">
                <Play className="size-2.5 fill-current" />
                Video
              </span>
            </div>
          ) : (
            <img
              src={getCloudflareThumbnailUrl(current.media.url, 600)}
              alt={current.update.message}
              onError={(e) => {
                if (e.currentTarget.src !== current.media.url) {
                  e.currentTarget.src = current.media.url;
                }
              }}
              className="w-full h-full object-cover"
            />
          )}

          {/* Bottom Caption Gradient */}
          <div className="pointer-events-none absolute inset-x-0 bottom-0 bg-linear-to-t from-black/80 via-black/35 to-transparent p-3 pt-10">
            <p className="text-xs text-white line-clamp-2">{current.update.message}</p>
          </div>

          {/* Prev / Next Controls */}
          {highlights.length > 1 && (
            <>
              <button
                type="button"
                aria-label="Previous highlight"
                onClick={() => setActiveIndex((prev) => (prev - 1 + highlights.length) % highlights.length)}
                className="absolute left-2 top-1/2 -translate-y-1/2 z-20 size-7 rounded-full bg-black/45 text-white flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer"
              >
                <ChevronLeft className="size-4" />
              </button>
              <button
                type="button"
                aria-label="Next highlight"
                onClick={() => setActiveIndex((prev) => (prev + 1) % highlights.length)}
                className="absolute right-2 top-1/2 -translate-y-1/2 z-20 size-7 rounded-full bg-black/45 text-white flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer"
              >
                <ChevronRight className="size-4" />
              </button>
            </>
          )}
        </div>
      )}
    </aside>
  );
}
