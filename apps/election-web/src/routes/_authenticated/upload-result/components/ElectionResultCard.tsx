import { Button } from "@repo/ui/components/button";
import type { ResultFormType } from "#/lib/outbox-db";
import { AlertTriangle, ArrowLeft, Camera, CheckCircle2, CloudUpload, Loader2, Video, X } from "lucide-react";

/** Represents a captured media file and its preview blob URL */
export type MediaFile = {
  url: string;
  type: "image" | "video";
  file: File;
};

export type ElectionMediaState = {
  image?: MediaFile;
  video?: MediaFile;
};

const DISRUPTION_OPTIONS = [
  { code: "violence_thugs", label: "Violence / Thugs" },
  { code: "materials_snatched", label: "Materials Snatched" },
  { code: "bvas_failure", label: "BVAS / Tech Failure" },
  { code: "officials_absent", label: "Officials Absent" },
  { code: "inec_official_cancelled_election", label: "INEC Cancelled Election" },
  { code: "other", label: "Other" },
] as const;


// Maps an election name + base form tier (EC8A–EC8D) to the exact INEC sub-form label shown on the card
// so agents holding multiple sheets at once don't swap e.g. EC8A(I) into the Presidential EC8A slot.
function getFormCodeLabel(formType: ResultFormType, electionName: string): string {
  const n = electionName.toLowerCase();
  if (n.includes("house of rep")) return `${formType}(II)`;
  if (n.includes("senator") || n.includes("assembly")) return `${formType}(I)`;
  return formType;
}

type ElectionResultCardProps = {
  election: { id: number; name: string };
  formType?: ResultFormType;
  media?: ElectionMediaState;
  isSubmitted: boolean;
  isQueuedOffline: boolean;
  isDisrupted: boolean;
  disruptionCode: string;
  disruptionReason: string;
  isSubmittingThis: boolean;
  isSubmitDisabled: boolean;
  onTriggerMedia: (type: "image" | "video") => void;
  onRemoveMedia: (type: "image" | "video") => void;
  onToggleDisrupted: () => void;
  onDisruptionCodeChange: (code: string) => void;
  onDisruptionReasonChange: (reason: string) => void;
  onSubmit: () => void;
};

export function ElectionResultCard({
  election,
  formType = "EC8A",
  media,
  isSubmitted,
  isQueuedOffline,
  isDisrupted,
  disruptionCode,
  disruptionReason,
  isSubmittingThis,
  isSubmitDisabled,
  onTriggerMedia,
  onRemoveMedia,
  onToggleDisrupted,
  onDisruptionCodeChange,
  onDisruptionReasonChange,
  onSubmit,
}: ElectionResultCardProps) {
  const isPollingUnitForm = formType === "EC8A";
  const formCodeLabel = getFormCodeLabel(formType, election.name);
  const effectiveDisrupted = isPollingUnitForm && isDisrupted;
  const canSubmit = effectiveDisrupted
    ? Boolean(disruptionCode) || disruptionReason.trim().length > 0 || Boolean(media?.image || media?.video)
    : Boolean(media?.image);

  return (
    <div className="bg-sidebar-mobile/60 rounded-2xl p-4 flex flex-col gap-4">
      {/* Election title & status */}
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="text-base font-bold text-c-90">Form {formCodeLabel}: {election.name}</h3>
        </div>
        {isSubmitted ? (
          <span className="inline-flex items-center gap-1 text-xs font-semibold text-emerald-700 bg-emerald-50 px-2.5 py-1 rounded-full shrink-0">
            <CheckCircle2 className="size-3.5" />
            Submitted
          </span>
        ) : isQueuedOffline ? (
          <span className="inline-flex items-center gap-1 text-xs font-semibold text-amber-700 bg-amber-50 dark:bg-amber-950/40 dark:text-amber-300 px-2.5 py-1 rounded-full shrink-0">
            <CloudUpload className="size-3.5" />
            Queued offline
          </span>
        ) : null}
      </div>

      {/* Lock upload & submit controls once submitted or queued offline */}
      {isSubmitted || isQueuedOffline ? (
        <p className="text-xs text-c-60">
          {isSubmitted
            ? "Your result for this election has been submitted."
            : "Your result is saved offline and waiting to sync."}
        </p>
      ) : (
        <>
          {/* Selected image/video previews */}
          {(media?.image || media?.video) && (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {media.image && (
                <div className="relative rounded-xl overflow-hidden border border-c-20 bg-neutral-100">
                  <img
                    src={media.image.url}
                    alt={`${election.name} result sheet`}
                    className="w-full h-40 object-cover"
                  />
                  <button
                    type="button"
                    onClick={() => onRemoveMedia("image")}
                    className="absolute top-2 right-2 bg-black/70 text-white rounded-full p-1.5 hover:bg-black/90 transition"
                    aria-label="Remove image"
                  >
                    <X className="w-4 h-4" />
                  </button>
                </div>
              )}

              {media.video && (
                <div className="relative rounded-xl overflow-hidden border border-c-20 bg-black">
                  <video
                    src={media.video.url}
                    controls
                    playsInline
                    className="w-full h-40 object-contain"
                  />
                  <button
                    type="button"
                    onClick={() => onRemoveMedia("video")}
                    className="absolute top-2 right-2 bg-black/70 text-white rounded-full p-1.5 hover:bg-black/90 transition"
                    aria-label="Remove video"
                  >
                    <X className="w-4 h-4" />
                  </button>
                </div>
              )}
            </div>
          )}

          {/* Tip or disruption reason */}
          {
            effectiveDisrupted ? (
              <div className="flex flex-col gap-2.5 rounded-xl border border-rose-200 bg-rose-50/60 dark:border-rose-900/50 dark:bg-rose-950/20 p-3" >
                <p className="text-xs font-medium text-rose-700 dark:text-rose-300">
                  Select why voting/counting did not conclude (photo or video is optional):
                </p>
                <div className="flex flex-wrap gap-1.5">
                  {DISRUPTION_OPTIONS.map((opt) => {
                    const selected = disruptionCode === opt.code;
                    return (
                      <button
                        key={opt.code}
                        type="button"
                        disabled={isSubmittingThis}
                        onClick={() => onDisruptionCodeChange(selected ? "" : opt.code)}
                        className={`rounded-full px-3 py-1 text-xs font-medium border transition ${selected
                          ? "bg-rose-600 text-white border-rose-600"
                          : "bg-white dark:bg-neutral-900 text-c-80 border-rose-200 dark:border-rose-800 hover:border-rose-400"
                          }`}
                      >
                        {opt.label}
                      </button>
                    );
                  })}
                </div>
                <textarea
                  rows={2}
                  value={disruptionReason}
                  onChange={(e) => onDisruptionReasonChange(e.target.value)}
                  placeholder="Optional details..."
                  disabled={isSubmittingThis}
                  className="w-full rounded-lg border border-rose-200 dark:border-rose-800 bg-white dark:bg-neutral-900 px-3 py-2 text-sm text-c-90 placeholder:text-c-50 focus:outline-none focus:ring-2 focus:ring-rose-500/30"
                />
              </div>
            ) : (
              <p className="text-xs text-c-60">
                Tip: Record at least a 15s video of the signed {formType} sheet for faster upload, verification &amp; reward.
              </p>
            )}

          {/* Upload Image & Upload Video buttons */}
          <div className="grid grid-cols-2 gap-3">
            <Button
              type="button"
              variant="outline"
              className="w-full rounded-full h-11 font-semibold gap-2 text-sm text-c-90 border-sidebar-mobile dark:border-c-30"
              disabled={isSubmittingThis}
              onClick={() => onTriggerMedia("image")}
            >
              <Camera className="size-4" />
              {media?.image ? "Change Image" : effectiveDisrupted ? "Scene Photo" : "Upload Image"}
            </Button>

            <Button
              type="button"
              variant="outline"
              className="w-full rounded-full h-11 font-semibold gap-2 text-sm text-c-90 border-sidebar-mobile dark:border-c-30"
              disabled={isSubmittingThis}
              onClick={() => onTriggerMedia("video")}
            >
              <Video className="size-4 text-emerald-500! fill-emerald-500" />
              {media?.video ? "Change Video" : effectiveDisrupted ? "Scene Video" : "Upload Video"}
            </Button>
          </div>

          {/* Toggle to report disrupted / unfinished election (PU EC8A only; hide once result media is picked) */}
          {isPollingUnitForm && (effectiveDisrupted || (!media?.image && !media?.video)) && (
            <button
              type="button"
              disabled={isSubmittingThis}
              onClick={onToggleDisrupted}
              className={`w-full inline-flex items-center justify-center gap-1.5 rounded-full h-10 px-4 text-xs font-semibold transition-colors cursor-pointer disabled:opacity-50 ${effectiveDisrupted
                ? "bg-black/80 text-white hover:bg-black/90"
                : "border border-rose-500/40 bg-rose-500/10 text-rose-600 dark:text-rose-400 hover:bg-rose-500/15"
                }`}
            >
              {effectiveDisrupted ? (
                <ArrowLeft className="size-3.5" />
              ) : (
                <AlertTriangle className="size-3.5" />
              )}
              {effectiveDisrupted ? "Back to normal EC8A upload" : "Election did not end / Disrupted"}
            </button>
          )}

          {/* Submit button */}
          {canSubmit && (
            <Button
              type="button"
              variant={effectiveDisrupted ? "destructive" : "black"}
              className="w-full rounded-full h-11 font-semibold"
              disabled={isSubmitDisabled}
              onClick={onSubmit}
            >
              {isSubmittingThis ? (
                <Loader2 className="w-4 h-4 animate-spin" />
              ) : effectiveDisrupted ? (
                `Submit Disruption Report`
              ) : (
                `Submit ${election.name}`
              )}
            </Button>
          )}
        </>
      )
      }
    </div >
  );
}
