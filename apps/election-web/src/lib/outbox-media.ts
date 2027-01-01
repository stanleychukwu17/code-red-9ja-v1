import { confirmFileUpload, getPresignedUploadURL } from "./server/parties";

// Guess the file's MIME type from the blob or its file extension.
function resolveMediaMimeType(
  blob: Blob,
  name: string,
  mediaType?: "image" | "video" | "audio",
): string {
  if (blob.type) return blob.type;

  const ext = name.split(".").pop()?.toLowerCase();
  if (ext === "mp4") return "video/mp4";
  if (ext === "mov") return "video/quicktime";
  if (ext === "m4a") return "audio/mp4";
  if (ext === "mp3") return "audio/mpeg";
  if (ext === "wav") return "audio/wav";
  if (ext === "webm") return mediaType === "audio" ? "audio/webm" : "video/webm";
  if (ext === "jpg" || ext === "jpeg") return "image/jpeg";
  if (ext === "png") return "image/png";
  if (ext === "webp") return "image/webp";

  return "application/octet-stream";
}

// Upload a file using XHR and abort only if no progress happens for idleTimeoutMs.
function putWithIdleTimeout(url: string, blob: Blob, contentType: string, idleTimeoutMs: number): Promise<{ ok: boolean }> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest(); // Sends the file upload request
    let timer: ReturnType<typeof setTimeout> | undefined; // Tracks the idle timeout timer

    // Restart the countdown so we cancel if the upload stops moving.
    const resetTimer = () => {
      if (timer) clearTimeout(timer);

      timer = setTimeout(() => {
        xhr.abort(); // Stop the upload request

        // Create a timeout error and fail the upload.
        const timeoutErr = new Error("Upload stalled on slow network");
        timeoutErr.name = "TimeoutError";
        reject(timeoutErr);
      }, idleTimeoutMs);
    };

    const cleanup = () => {
      if (timer) clearTimeout(timer);
    };

    xhr.open("PUT", url, true);
    xhr.setRequestHeader("Content-Type", contentType);

    // Reset the timer every time more bytes are sent.
    xhr.upload.onprogress = () => resetTimer();

    // Stop the timer when the server replies and check if upload worked.
    xhr.onload = () => {
      cleanup();
      resolve({ ok: xhr.status >= 200 && xhr.status < 300 });
    };
    // Stop the timer and report a network error if the upload fails.
    xhr.onerror = () => {
      cleanup();
      reject(new Error("Network error while uploading file"));
    };
    // Stop the timer if the upload is canceled.
    xhr.onabort = () => {
      cleanup();
    };

    resetTimer(); // Start the idle timeout countdown
    xhr.send(blob); // Start uploading the file
  });
}

type UploadOutboxMediaParams = {
  blob: Blob;
  name: string;
  folder: string;
  mediaType?: "image" | "video" | "audio";
  timeoutMs?: number;
};

/**
 * Uploads a queued media blob to R2 via presigned URL and confirms the upload.
 */
export async function uploadOutboxMediaBlob({ blob, name, folder, mediaType, timeoutMs }: UploadOutboxMediaParams): Promise<{ file_id: number; public_url: string }> {
  const resolvedMime = resolveMediaMimeType(blob, name, mediaType); // Get the file's MIME type

  // Abort only if the upload stops moving for 60 seconds.
  const idleTimeout = timeoutMs ?? 60_000;

  // 1. Request presigned upload URL from API (is_public: true for direct CDN/OCR access)
  const presignedRes = await getPresignedUploadURL({
    data: {
      original_name: name,
      mime_type: resolvedMime,
      file_size: blob.size,
      folder,
      is_public: true,
    },
  });

  if (!presignedRes.success || !presignedRes.data) {
    throw new Error("Failed to initiate file upload");
  }

  // Extract presigned PUT URL, final public CDN URL, and file ID
  const { upload_url, public_url, file_id } = presignedRes.data;

  // 2. Upload binary blob directly to R2 with an idle timeout that resets on progress.
  let putRes: { ok: boolean };
  try {
    putRes = await putWithIdleTimeout(upload_url, blob, resolvedMime, idleTimeout);
  } catch (err: any) {
    // Best-effort failure mark if the API is still reachable; orphan cleanup handles fully offline drops
    await confirmFileUpload({ data: { id: file_id, success: false } }).catch(() => { });
    throw new Error(err?.name === "TimeoutError" ? "Upload timed out on slow network" : "Network error while uploading file");
  }

  if (!putRes.ok) {
    // Mark upload as failed so backend can clean up the file record
    await confirmFileUpload({ data: { id: file_id, success: false } }).catch(() => { });
    throw new Error("Failed to upload file to storage");
  }

  // 3. Confirm upload completion and return file metadata
  await confirmFileUpload({ data: { id: file_id, success: true } });

  return { file_id, public_url };
}
