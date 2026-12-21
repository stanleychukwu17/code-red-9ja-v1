import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { getPendingResults, removeResultFromOutbox, updateResultOutboxItemStatus, type OutboxResultItem } from "./outbox-db";
import { uploadOutboxMediaBlob } from "./outbox-media";
import { submitPollingUnitResult } from "./server/polling_unit_results";
import { QUERY_KEYS } from "./config";
import { toast } from "sonner";

// Background sync worker flag to prevent concurrent result flushes
let isResultSyncInProgress = false;

// Process a single queued result item through R2 upload and API submission
async function syncSingleResultItem(item: OutboxResultItem): Promise<boolean> {
  await updateResultOutboxItemStatus(item.id, "syncing");

  try {
    // Upload result sheet or scene image to R2 if attached
    const uploadedImage = item.image
      ? await uploadOutboxMediaBlob({
        blob: item.image.blob,
        name: item.image.name,
        folder: "results/images",
        mediaType: "image",
      })
      : undefined;

    // Upload optional verification video to R2 if attached
    const uploadedVideo = item.video
      ? await uploadOutboxMediaBlob({
        blob: item.video.blob,
        name: item.video.name,
        folder: "results/videos",
        mediaType: "video",
      })
      : undefined;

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

    // Attach the uploaded video URL and file ID if we have one
    if (uploadedVideo) {
      payload.result_sheet_video_url = uploadedVideo.public_url;
      payload.result_sheet_video_file_id = uploadedVideo.file_id;
    }
    // Include video length and size info if available
    if (item.videoMetadata) {
      payload.video_metadata = item.videoMetadata;
    }

    // Record submission on the API server
    const res = await submitPollingUnitResult({ data: payload });
    if (!res.success) {
      // 409 Conflict means this PU result is already on the server — drop it from the outbox so it stops retrying
      if (res.status === 409) {
        await removeResultFromOutbox(item.id);
        return true;
      }

      throw new Error(res.message || "Failed to submit result");
    }

    // Remove synced item from IndexedDB outbox
    await removeResultFromOutbox(item.id);
    return true;
  } catch (error: any) {
    // Mark as failed with error message so it retries on next sync
    await updateResultOutboxItemStatus(item.id, "failed", error.message);
    return false;
  }
}

// Flush all pending result outbox items sequentially
export async function flushResultOutboxQueue(): Promise<number> {
  if (isResultSyncInProgress || (typeof navigator !== "undefined" && !navigator.onLine)) {
    return 0;
  }

  isResultSyncInProgress = true;
  let syncedCount = 0;

  try {
    const pending = await getPendingResults();
    for (const item of pending) {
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

// React hook to monitor pending offline result uploads and bind network listeners
export function useOfflineResultOutbox() {
  const queryClient = useQueryClient();
  const [pendingCount, setPendingCount] = useState<number>(0);
  const [pendingElectionIds, setPendingElectionIds] = useState<Set<number>>(new Set());
  const [isOnline, setIsOnline] = useState<boolean>(
    typeof navigator !== "undefined" ? navigator.onLine : true,
  );

  // Sync pending count and queued election IDs from IndexedDB
  const refreshCount = async () => {
    try {
      const items = await getPendingResults(true);
      setPendingCount(items.length);
      setPendingElectionIds(new Set(items.map((item) => item.electionId)));
    } catch {
      // Ignore retrieval errors during unmount
    }
  };

  useEffect(() => {
    refreshCount();

    // Auto-flush queued results when connection is restored
    const handleOnline = async () => {
      setIsOnline(true);
      toast.info("Network restored. Syncing offline results...");
      const synced = await flushResultOutboxQueue();

      if (synced > 0) {
        toast.success(`Synced ${synced} result${synced > 1 ? "s" : ""}!`);
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.pollingUnitResultsAll });
        queryClient.invalidateQueries({ queryKey: QUERY_KEYS.myCollationResultsAll });
      }

      refreshCount();
    };

    // Update online state and notify user when connection drops
    const handleOffline = () => {
      setIsOnline(false);
      toast.warning("You are offline. Results will be saved locally and synced later.");
    };

    window.addEventListener("online", handleOnline);
    window.addEventListener("offline", handleOffline);

    // Periodic background sync attempt every 30 seconds
    const interval = setInterval(() => {
      if (navigator.onLine) {
        flushResultOutboxQueue().then((synced) => {
          if (synced > 0) {
            queryClient.invalidateQueries({ queryKey: QUERY_KEYS.pollingUnitResultsAll });
            queryClient.invalidateQueries({ queryKey: QUERY_KEYS.myCollationResultsAll });
          }
          refreshCount();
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
      await refreshCount();
      return synced;
    },
  };
}
