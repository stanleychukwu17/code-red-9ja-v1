import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { getPendingResults, patchResultOutboxItem, removeResultFromOutbox, updateResultOutboxItemStatus, type OutboxResultItem } from "./outbox-db";
import { uploadOutboxMediaBlob } from "./outbox-media";
import { attachResultVideo, submitPollingUnitResult } from "./server/polling_unit_results";
import { QUERY_KEYS } from "./config";
import { toast } from "sonner";

// Separate locks so a slow/stalled video never blocks sheet/image submissions
let isResultSyncInProgress = false;
let isVideoSyncInProgress = false;

const MAX_VIDEO_AUTO_RETRIES = 200;
const VIDEO_BACKOFF_MS = [30_000, 60_000, 120_000, 300_000, 600_000]; // 30s -> 1m -> 2m -> 5m -> 10m
const PERMANENT_HTTP_STATUSES = new Set([400, 403, 404]);

function getVideoBackoffMs(retryCount: number): number {
  const idx = Math.min(Math.max(0, retryCount - 1), VIDEO_BACKOFF_MS.length - 1);
  return VIDEO_BACKOFF_MS[idx] ?? 600_000;
}

// Fast lane: upload sheet image (cached on retry) and submit the result without waiting for video
async function syncSingleResultItem(item: OutboxResultItem): Promise<boolean> {
  await updateResultOutboxItemStatus(item.id, "syncing");

  try {
    // Reuse cached image upload if a previous retry already stored it in R2
    let uploadedImage = item.uploadedImage;
    if (!uploadedImage && item.image) {
      uploadedImage = await uploadOutboxMediaBlob({
        blob: item.image.blob,
        name: item.image.name,
        folder: "results/images",
        mediaType: "image",
        timeoutMs: 30_000,
      });

      // Save the uploaded image details so we don't upload it again on retry
      await patchResultOutboxItem(item.id, { uploadedImage });
    }

    // EC8A (polling unit agent) includes assignment_id, polling_unit_id, and disruption fields;
    // EC8B-EC8D (supervisor collation) omits assignment_id so the backend routes it to collation_results.
    const isPollingUnitForm = !item.formType || item.formType === "EC8A";
    const payload: Parameters<typeof submitPollingUnitResult>[0]["data"] = {
      election_id: item.electionId,
      election_group_id: item.electionGroupId,

      ...(isPollingUnitForm
        ? {
          assignment_id: item.assignmentId,
          polling_unit_id: item.pollingUnitId,
          pu_outcome: item.puOutcome,
          disruption_code: item.disruptionCode,
          disruption_reason: item.disruptionReason,
        }
        : {}),
    };

    // Attach the uploaded photo URL and file ID if we have one
    if (uploadedImage) {
      payload.result_sheet_image_url = uploadedImage.public_url;
      payload.result_sheet_image_file_id = uploadedImage.file_id;
    }
    // Include photo camera/EXIF info if available
    if (item.imageMetadata) {
      payload.image_metadata = item.imageMetadata;
    }

    // If a video was already uploaded on a prior run, include it immediately
    if (item.uploadedVideo) {
      payload.result_sheet_video_url = item.uploadedVideo.public_url;
      payload.result_sheet_video_file_id = item.uploadedVideo.file_id;
      if (item.videoMetadata) {
        payload.video_metadata = item.videoMetadata;
      }
    }

    // Send the result to the server so it is saved in the database
    const res = await submitPollingUnitResult({ data: payload });
    if (!res.success) {
      // 409 Conflict means this PU result is already on the server — drop it from the outbox so it stops retrying
      if (res.status === 409) {
        await removeResultFromOutbox(item.id);
        return true;
      }

      throw new Error(res.message || "Failed to submit result");
    }

    // Grab the new result ID and check if a video still needs to be uploaded
    const createdResultId = Number(res?.data?.result?.id ?? 0);
    const hasPendingVideo = Boolean(item.video && !item.uploadedVideo);

    // Hand off to the separate video lane when a video still needs uploading
    if (hasPendingVideo && createdResultId > 0) {
      await patchResultOutboxItem(item.id, {
        syncStatus: "pending",
        submittedResultId: createdResultId,
        image: undefined, // free device storage now that the sheet image is safely saved
        videoSyncStatus: "pending",
      });

      return true;
    }

    // No pending video left — remove synced item from IndexedDB outbox
    await removeResultFromOutbox(item.id);
    return true;
  } catch (error: any) {
    // Mark as failed with error message so it retries on next sync
    await updateResultOutboxItemStatus(item.id, "failed", error.message);
    return false;
  }
}

// Slow lane: upload pending video (cached on retry) and attach it to the already-submitted result
async function syncSingleResultVideo(item: OutboxResultItem): Promise<boolean> {
  // Skip if the result wasn't saved yet or there is no video to upload
  if (!item.submittedResultId || (!item.video && !item.uploadedVideo)) {
    return false;
  }

  // Mark this video as currently uploading
  await patchResultOutboxItem(item.id, { videoSyncStatus: "syncing" });

  try {
    // Reuse the uploaded video if an earlier retry already saved it
    let uploadedVideo = item.uploadedVideo;
    if (!uploadedVideo && item.video) {
      uploadedVideo = await uploadOutboxMediaBlob({
        blob: item.video.blob,
        name: item.video.name,
        folder: "results/videos",
        mediaType: "video",
        timeoutMs: 60_000,
      });

      // Save the uploaded video details so we don't upload it again on retry
      await patchResultOutboxItem(item.id, { uploadedVideo });
    }

    // Stop if we still have no uploaded video details
    if (!uploadedVideo) {
      throw new Error("Missing uploaded video data");
    }

    // Link the uploaded video to the saved result on the server
    const res = await attachResultVideo({
      data: {
        result_id: item.submittedResultId,
        form_type: item.formType ?? "EC8A",
        result_sheet_video_url: uploadedVideo.public_url,
        result_sheet_video_file_id: uploadedVideo.file_id,
        video_metadata: item.videoMetadata,
      },
    });

    if (!res.success) {
      // Drop permanently failed requests (400/403/404) so the device stops retrying forever
      if (res.status && PERMANENT_HTTP_STATUSES.has(res.status)) {
        await removeResultFromOutbox(item.id);
        return false;
      }

      // Stop and report the error so we can retry later
      throw new Error(res.message || "Failed to attach video");
    }

    // Done! Remove this item from the local outbox
    await removeResultFromOutbox(item.id);
    return true;
  } catch (error: any) {
    // Save the error, bump retry count, and apply backoff (kept in IndexedDB for online/manual retry)
    const nextRetryCount = (item.videoRetryCount || 0) + 1;
    await patchResultOutboxItem(item.id, {
      videoSyncStatus: "failed",
      videoRetryCount: nextRetryCount,
      videoLastError: error.message,
      nextVideoRetryAt: Date.now() + getVideoBackoffMs(nextRetryCount),
    });

    return false;
  }
}

// Flush all pending sheet/image result outbox items sequentially (never waits on videos)
export async function flushResultOutboxQueue(): Promise<number> {
  if (isResultSyncInProgress || (typeof navigator !== "undefined" && !navigator.onLine)) {
    return 0;
  }

  // Lock result syncing and count how many finish
  isResultSyncInProgress = true;
  let syncedCount = 0;

  try {
    // Load saved items that haven't been sent to the server yet
    const pending = await getPendingResults(true);
    const awaitingSubmit = pending.filter((item) => !item.submittedResultId && item.syncStatus !== "syncing");

    // Upload each waiting result one by one
    for (const item of awaitingSubmit) {
      const ok = await syncSingleResultItem(item);
      if (ok) {
        syncedCount += 1;
      }
    }
  } catch {
    // Ignore unexpected IndexedDB errors during sync run
  } finally {
    isResultSyncInProgress = false;
  }

  return syncedCount;
}

// Flush all pending verification videos independently so slow uploads never block result sheets.
// Pass force=true (on 'online' event or manual sync) to bypass backoff and the auto-retry cap.
export async function flushResultVideoQueue(force = false): Promise<number> {
  if (isVideoSyncInProgress || (typeof navigator !== "undefined" && !navigator.onLine)) {
    return 0;
  }

  // Lock video syncing and count how many finish
  isVideoSyncInProgress = true;
  let attachedCount = 0;

  try {
    // Get the current time and load all queued items
    const now = Date.now();
    const pending = await getPendingResults(true);

    // Pick videos that are ready to upload right now
    const awaitingVideo = pending.filter((item) => {
      if (!item.submittedResultId || (!item.video && !item.uploadedVideo)) return false; // Needs a saved result and a video
      if (item.videoSyncStatus === "syncing") return false; // Already uploading
      if (force) return true; // Try now on manual sync or reconnect
      if ((item.videoRetryCount || 0) >= MAX_VIDEO_AUTO_RETRIES) return false; // Hit max auto tries
      if (item.nextVideoRetryAt && item.nextVideoRetryAt > now) return false; // Still waiting to retry

      return true;
    });

    // Upload each waiting video one by one
    for (const item of awaitingVideo) {
      const ok = await syncSingleResultVideo(item);
      if (ok) {
        attachedCount += 1;
      }
    }
  } catch {
    // Ignore unexpected IndexedDB errors during video sync run
  } finally {
    isVideoSyncInProgress = false;
  }

  return attachedCount;
}

// React hook to monitor pending offline result uploads and bind network listeners
export function useOfflineResultOutbox() {
  const queryClient = useQueryClient();
  const [pendingCount, setPendingCount] = useState<number>(0);
  const [pendingElectionIds, setPendingElectionIds] = useState<Set<number>>(new Set());
  const [isOnline, setIsOnline] = useState<boolean>(
    typeof navigator !== "undefined" ? navigator.onLine : true,
  );

  // Sync pending count and queued election IDs (only unSubmitted sheets count as pending election uploads)
  const refreshCount = async () => {
    try {
      const items = await getPendingResults(true);
      const unSubmitted = items.filter((item) => !item.submittedResultId);

      setPendingCount(items.length);
      setPendingElectionIds(new Set(unSubmitted.map((item) => item.electionId)));
    } catch {
      // Ignore retrieval errors during unmount
    }
  };

  // Start watching network status and retry queued uploads when needed
  useEffect(() => {
    refreshCount(); // Load the initial pending count

    // Refresh cached result lists so the screen shows the latest data
    const invalidateResults = () => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.pollingUnitResultsAll });
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.myCollationResultsAll });
    };

    // Auto-flush queued results first, and attach pending videos in parallel
    const handleOnline = async () => {
      setIsOnline(true);
      toast.info("Network restored. Syncing offline results...");
      const synced = await flushResultOutboxQueue();

      if (synced > 0) {
        toast.success(`Synced ${synced} result${synced > 1 ? "s" : ""}!`);
        invalidateResults();
      }
      refreshCount(); // Update the pending count after syncing results

      // Upload any waiting videos in the background
      flushResultVideoQueue(true).then((attached) => {
        if (attached > 0) {
          invalidateResults(); // Refresh lists if a video got attached
        }

        refreshCount(); // Update the pending count after syncing videos
      });
    };

    // Update online state and notify user when connection drops
    const handleOffline = () => {
      setIsOnline(false);
      toast.warning("You are offline. Results will be saved locally and synced later.");
    };

    window.addEventListener("online", handleOnline);
    window.addEventListener("offline", handleOffline);

    // Periodic background sync attempt every 30 seconds for both lanes independently
    const interval = setInterval(() => {
      if (navigator.onLine) {
        // Retry any queued result sheets
        flushResultOutboxQueue().then((synced) => {
          if (synced > 0) {
            invalidateResults(); // Refresh lists if any result synced
          }

          refreshCount(); // Update the pending count
        });

        // Retry any queued videos
        flushResultVideoQueue().then((attached) => {
          if (attached > 0) {
            invalidateResults(); // Refresh lists if any video attached
          }

          refreshCount(); // Update the pending count
        });
      }
    }, 30000);

    // Clean up network listeners and background sync timer on unmount
    return () => {
      window.removeEventListener("online", handleOnline);
      window.removeEventListener("offline", handleOffline);
      clearInterval(interval);
    };
  }, [queryClient]);

  return {
    pendingCount,
    pendingElectionIds,
    isOnline,
    refreshCount,

    triggerSync: async () => {
      const synced = await flushResultOutboxQueue();
      if (synced > 0) {
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.pollingUnitResultsAll });
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.myCollationResultsAll });
      }

      void flushResultVideoQueue(true).then((attached) => {
        if (attached > 0) {
          queryClient.invalidateQueries({ queryKey: QUERY_KEYS.pollingUnitResultsAll });
          queryClient.invalidateQueries({ queryKey: QUERY_KEYS.myCollationResultsAll });
        }

        refreshCount();
      });
      await refreshCount();
      return synced;
    },
  };
}
