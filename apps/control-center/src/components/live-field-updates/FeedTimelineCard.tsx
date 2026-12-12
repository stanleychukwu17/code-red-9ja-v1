import { AlertTriangle, MapPin, Play } from "lucide-react";
import { getCloudflareThumbnailUrl } from "#/lib/shared/media";
import type { FeedUpdateItem } from "./FeedHighlightsColumn";

const ROLE_LABELS: Record<string, string> = {
  polling_agent: "polling unit agent",
  ward_election_supervisor: "ward supervisor",
  lga_election_supervisor: "lga supervisor",
  state_election_supervisor: "state supervisor",
};

function formatTimelineTime(iso?: string): { relative: string; clock: string } {
  if (!iso) return { relative: "Just now", clock: "" };
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return { relative: "Just now", clock: "" };

  const diffSeconds = Math.max(0, Math.floor((Date.now() - date.getTime()) / 1000));
  let relative = "Just now";
  if (diffSeconds >= 86400) {
    const days = Math.floor(diffSeconds / 86400);
    relative = `${days} day${days === 1 ? "" : "s"} ago`;
  } else if (diffSeconds >= 3600) {
    const hrs = Math.floor(diffSeconds / 3600);
    relative = `${hrs} hr${hrs === 1 ? "" : "s"} ago`;
  } else if (diffSeconds >= 60) {
    const mins = Math.floor(diffSeconds / 60);
    relative = `${mins} min${mins === 1 ? "" : "s"} ago`;
  }

  const clock = date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" }).toLowerCase();
  return { relative, clock };
}

type FeedTimelineCardProps = {
  update: FeedUpdateItem;
  isLast?: boolean;
};

/**
 * Single timeline node + update card matching the Live Field Updates feed layout.
 */
export function FeedTimelineCard({ update, isLast = false }: FeedTimelineCardProps) {
  const fullName = `${update.user_first_name} ${update.user_last_name}`.trim() || "Field Agent";
  const avatarUrl =
    update.user_avatar ||
    `https://ui-avatars.com/api/?name=${encodeURIComponent(fullName)}&background=random`;
  const roleLabel = ROLE_LABELS[update.role_type] ?? update.role_type.replaceAll("_", " ");
  const { relative, clock } = formatTimelineTime(update.created_at);
  const visualMedia = (update.media ?? []).filter(
    (m) => m.media_type === "image" || m.media_type === "video",
  );
  const audioMedia = (update.media ?? []).filter((m) => m.media_type === "audio");

  return (
    <div className="relative pl-8">
      {/* Vertical Timeline Line */}
      {!isLast && (
        <span
          aria-hidden
          className="absolute left-[11px] top-6 bottom-0 w-px bg-border"
        />
      )}

      {/* Timeline Node Dot */}
      <span
        aria-hidden
        className={`absolute left-0 top-0.5 size-6 rounded-full border-4 flex items-center justify-center bg-background ${update.is_emergency || update.has_issues
            ? "border-amber-400"
            : "border-lime-400"
          }`}
      >
        <span
          className={`size-2 rounded-full ${update.is_emergency || update.has_issues ? "bg-amber-500" : "bg-lime-500"
            }`}
        />
      </span>

      {/* Timestamp Header */}
      <div className="mb-3 flex items-baseline gap-1.5 pt-0.5">
        <span className="text-xs font-semibold text-foreground">{relative}</span>
        {clock && <span className="text-[11px] text-muted-foreground">({clock})</span>}
      </div>

      {/* Update Card */}
      <article className="mb-7 rounded-xl border border-border/70 bg-muted/35 p-5 space-y-4">
        {/* Author Header */}
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <img
              src={avatarUrl}
              alt={fullName}
              className="size-10 rounded-full object-cover border border-border bg-background shrink-0"
            />
            <div className="min-w-0 space-y-0.5">
              <div className="flex flex-wrap items-center gap-2">
                <p className="text-sm font-semibold text-foreground truncate">{fullName}</p>
                <span className="inline-flex items-center rounded-md bg-background border border-border/70 px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
                  {roleLabel}
                </span>
              </div>
              {update.polling_unit_name && (
                <p className="flex items-center gap-1 text-xs text-muted-foreground truncate">
                  <MapPin className="size-3 shrink-0" />
                  <span className="truncate">{update.polling_unit_name}</span>
                </p>
              )}
            </div>
          </div>

          {(update.is_emergency || update.has_issues || update.status_option_name) && (
            <div className="flex flex-wrap items-center gap-1.5 shrink-0">
              {update.is_emergency && (
                <span className="inline-flex items-center gap-1 rounded-md bg-red-500/10 px-2 py-0.5 text-[11px] font-semibold text-red-600">
                  <AlertTriangle className="size-3" />
                  Emergency
                </span>
              )}
              {update.status_option_name && (
                <span className="inline-flex items-center rounded-md bg-background border border-border px-2 py-0.5 text-[11px] font-medium text-foreground">
                  {update.status_option_name}
                </span>
              )}
            </div>
          )}
        </div>

        {/* Message */}
        <div className="space-y-1">
          {update.title && (
            <h3 className="text-sm font-semibold text-foreground">{update.title}</h3>
          )}
          <p className="text-sm text-foreground/90 leading-relaxed whitespace-pre-line">
            {update.message}
          </p>
        </div>

        {/* Visual Media Grid */}
        {visualMedia.length > 0 && (
          <div
            className={`grid gap-3 ${visualMedia.length === 1 ? "grid-cols-1 max-w-sm" : "grid-cols-2"
              }`}
          >
            {visualMedia.map((media) => (
              <div
                key={media.id}
                className="relative aspect-square rounded-lg overflow-hidden bg-muted border border-border/60"
              >
                {media.media_type === "video" ? (
                  <div className="relative w-full h-full bg-black">
                    <video
                      src={media.url}
                      poster={media.thumbnail_url || undefined}
                      controls
                      preload="metadata"
                      className="w-full h-full object-cover"
                    />
                    <span className="pointer-events-none absolute top-2 right-2 inline-flex items-center gap-1 rounded-full bg-black/60 px-2 py-0.5 text-[10px] font-medium text-white">
                      <Play className="size-2.5 fill-current" />
                      Video
                    </span>
                  </div>
                ) : (
                  <a href={media.url} target="_blank" rel="noreferrer" className="block w-full h-full">
                    <img
                      src={getCloudflareThumbnailUrl(media.url, 500)}
                      alt={update.title || "Field update media"}
                      loading="lazy"
                      onError={(e) => {
                        if (e.currentTarget.src !== media.url) {
                          e.currentTarget.src = media.url;
                        }
                      }}
                      className="w-full h-full object-cover hover:scale-[1.02] transition-transform"
                    />
                  </a>
                )}
              </div>
            ))}
          </div>
        )}

        {/* Audio Attachments */}
        {audioMedia.length > 0 && (
          <div className="space-y-2">
            {audioMedia.map((audio) => (
              <audio key={audio.id} src={audio.url} controls className="w-full h-9" />
            ))}
          </div>
        )}

        {/* Card Footer */}
        <div className="flex flex-wrap items-center justify-between gap-2 pt-1 text-xs">
          <div className="text-muted-foreground">
            {update.status_category_name ? (
              <span>{update.status_category_name}</span>
            ) : (
              <span>&nbsp;</span>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-4 text-muted-foreground">
            {update.ward_name && (
              <span>
                ward: <strong className="font-medium text-foreground">{update.ward_name}</strong>
              </span>
            )}
            {update.lga_name && (
              <span>
                Lga: <strong className="font-medium text-foreground">{update.lga_name}</strong>
              </span>
            )}
          </div>
        </div>
      </article>
    </div>
  );
}
