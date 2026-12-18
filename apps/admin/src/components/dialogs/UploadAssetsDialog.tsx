import { useState, useRef, useCallback } from "react";
import { Button } from "@repo/ui/components/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogPadding } from "@repo/ui/components/dialog";
import { convertToWebP } from "@repo/ui/lib/image";
import { useQueryClient } from "@tanstack/react-query";
import { UploadCloud, File as FileIcon, CheckCircle2, AlertCircle, Loader2, X, FileCode2, FileBox, FileImage, FileVideo, FileText } from "lucide-react";
import { getAssetUploadPresignedURL, confirmAssetUpload } from "#/lib/server/assets";
import { QUERY_KEYS } from "#/lib/config";
import { toast } from "sonner";
import { formatBytes } from "#/routes/_authenticated/assets";

// Props for the asset upload dialog
export type UploadAssetsDialogProps = {
  open: boolean;
  onClose: () => void;
  parentId?: number;
  currentPath?: string;
  onSuccess?: () => void;
};

// Lifecycle status for a queued file upload
type FileUploadStatus = "pending" | "uploading" | "confirming" | "success" | "error";

// Represents a file selected for upload and its progress state
type QueuedFile = {
  id: string;
  file: File;
  name: string;
  size: number;
  progress: number;
  status: FileUploadStatus;
  errorMessage?: string;
};

// Returns an icon component matching the file's extension
function getUploadFileIcon(fileName: string) {
  const ext = fileName.split(".").pop()?.toLowerCase() || "";

  if (ext === "ai" || ext === "eps" || ext === "svg") {
    return <FileCode2 className="size-5 text-amber-500 shrink-0" />;
  }
  if (ext === "blend" || ext === "obj" || ext === "fbx" || ext === "glb" || ext === "gltf") {
    return <FileBox className="size-5 text-orange-500 shrink-0" />;
  }
  if (["png", "jpg", "jpeg", "webp", "gif", "avif"].includes(ext)) {
    return <FileImage className="size-5 text-emerald-500 shrink-0" />;
  }
  if (["mp4", "mov", "webm", "avi", "mkv"].includes(ext)) {
    return <FileVideo className="size-5 text-sky-500 shrink-0" />;
  }
  if (["pdf", "doc", "docx", "txt", "md"].includes(ext)) {
    return <FileText className="size-5 text-blue-500 shrink-0" />;
  }
  return <FileIcon className="size-5 text-muted-foreground shrink-0" />;
}

export function UploadAssetsDialog({ open, onClose, parentId, currentPath = "Root", onSuccess }: UploadAssetsDialogProps) {
  const [queue, setQueue] = useState<QueuedFile[]>([]);
  const [isDragging, setIsDragging] = useState(false);
  const [isUploading, setIsUploading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const queryClient = useQueryClient();

  // Appends selected or dropped files to the upload queue
  const addFilesToQueue = useCallback((files: FileList | File[]) => {
    const newItems: QueuedFile[] = Array.from(files).map((file) => ({
      id: `${file.name}-${file.size}-${Date.now()}-${Math.random()}`,
      file,
      name: file.name,
      size: file.size,
      progress: 0,
      status: "pending",
    }));

    setQueue((prev) => [...prev, ...newItems]);
  }, []);

  // Highlights the dropzone while dragging files over it
  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(true);
  };

  // Resets dropzone highlight when drag leaves the area
  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
  };

  // Queues files dropped onto the dropzone
  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
    if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
      addFilesToQueue(e.dataTransfer.files);
    }
  };

  // Removes a file from the upload queue by ID
  const removeQueuedFile = (id: string) => {
    setQueue((prev) => prev.filter((item) => item.id !== id));
  };

  // Runs the 3-step presign -> R2 PUT -> confirm flow for a single queued file
  const uploadSingleFile = async (item: QueuedFile): Promise<boolean> => {
    try {
      // Convert raster images (JPEG/PNG/etc., excluding SVG/GIF/WebP) to compressed WebP before upload
      let uploadFile = item.file;
      const isConvertibleImage =
        item.file.type.startsWith("image/") &&
        !["image/svg+xml", "image/gif", "image/webp"].includes(item.file.type);
      if (isConvertibleImage) {
        try {
          uploadFile = await convertToWebP(item.file, 0.85, 1600);
        } catch {
          // Fall back to original file if WebP conversion fails
        }
      }

      const uploadName = uploadFile.name;
      const uploadSize = uploadFile.size;

      // Mark item as uploading with initial progress before requesting presigned URL
      setQueue((prev) =>
        prev.map((f) =>
          f.id === item.id
            ? { ...f, file: uploadFile, name: uploadName, size: uploadSize, status: "uploading", progress: 5 }
            : f,
        ),
      );

      // 1. Request presigned upload URL from backend
      const presignRes = await getAssetUploadPresignedURL({
        data: {
          folder_id: parentId,
          file_name: uploadName,
          content_type: uploadFile.type || undefined,
        },
      });

      // Abort early if presign request failed or returned no payload
      if (!presignRes.success || !presignRes.data) {
        throw new Error(presignRes.message || "Failed to generate presigned upload URL");
      }

      // Extract presigned PUT URL and server-resolved asset metadata
      const { upload_url, r2_key, public_url, file_type, mime_type } = presignRes.data;

      // 2. Perform direct PUT upload to Cloudflare R2 with progress tracking
      await new Promise<void>((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open("PUT", upload_url, true);
        if (mime_type) {
          xhr.setRequestHeader("Content-Type", mime_type);
        }

        // Track upload progress, clamped between 10% and 95% (leaving 98-100% for confirm)
        xhr.upload.onprogress = (e) => {
          if (e.lengthComputable) {
            const percent = Math.max(10, Math.min(95, Math.round((e.loaded / e.total) * 100)));
            setQueue((prev) => prev.map((f) => f.id === item.id ? { ...f, progress: percent } : f));
          }
        };

        // Resolve on 2xx response from R2; reject with HTTP status otherwise
        xhr.onload = () => {
          if (xhr.status >= 200 && xhr.status < 300) {
            resolve();
          } else {
            reject(new Error(`R2 upload rejected with status ${xhr.status}`));
          }
        };

        // Fires on browser-level network/CORS failures (no HTTP status available)
        xhr.onerror = () => reject(new Error("Network connection error during R2 upload"));

        // uploads the file
        xhr.send(uploadFile);
      });

      // 3. Confirm upload with API backend
      setQueue((prev) =>
        prev.map((f) =>
          f.id === item.id ? { ...f, status: "confirming", progress: 98 } : f,
        ),
      );

      // Extract leading-dot extension from filename (or empty string if none)
      const ext = uploadName.includes(".") ? `.${uploadName.split(".").pop()}` : "";

      // Persist uploaded asset metadata in the database
      const confirmRes = await confirmAssetUpload({
        data: {
          folder_id: parentId,
          name: uploadName,
          r2_key,
          public_url,
          file_type,
          extension: ext,
          mime_type,
          file_size_bytes: uploadSize,
        },
      });

      // Throw if backend confirmation failed so catch marks the item as errored
      if (!confirmRes.success) {
        throw new Error(confirmRes.message || "Failed to confirm upload");
      }

      // Mark item as completed at 100%
      setQueue((prev) =>
        prev.map((f) =>
          f.id === item.id ? { ...f, status: "success", progress: 100 } : f,
        ),
      );

      return true;
    } catch (err: any) {
      // Mark item as failed with its error message so the user can retry
      setQueue((prev) =>
        prev.map((f) =>
          f.id === item.id
            ? {
              ...f,
              status: "error",
              errorMessage: err?.message || "Upload failed",
            }
            : f,
        ),
      );

      return false;
    }
  };

  // Uploads all pending or failed files in the queue and refreshes the asset list
  const handleStartUpload = async () => {
    // Collect un-uploaded or failed items; exit early if nothing needs uploading
    const pendingItems = queue.filter(
      (item) => item.status === "pending" || item.status === "error",
    );
    if (pendingItems.length === 0) return;

    setIsUploading(true);

    let successCount = 0;
    // Process files sequentially (or small batches) to avoid browser socket exhaustion
    for (const item of pendingItems) {
      const ok = await uploadSingleFile(item);
      if (ok) successCount++;
    }

    setIsUploading(false);

    // Notify user, refresh folder listing, and trigger parent callback if any uploads succeeded
    if (successCount > 0) {
      toast.success(`Successfully uploaded ${successCount} ${successCount === 1 ? "asset" : "assets"}`);

      // Invalidate assets queries so newly uploaded assets show up immediately
      queryClient.invalidateQueries({
        queryKey: QUERY_KEYS.assets.list({ folderId: parentId }),
      });

      onSuccess?.();
    }
  };

  // Clears the queue and closes the dialog unless an upload is in progress
  const handleClose = () => {
    if (isUploading) return;
    setQueue([]);
    onClose();
  };

  // Derived queue states for enabling/updating action buttons
  const hasPending = queue.some(
    (item) => item.status === "pending" || item.status === "error",
  );
  const allSuccessful = queue.length > 0 && queue.every((item) => item.status === "success");

  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && handleClose()}>
      <DialogContent
        className="max-w-lg p-0 rounded-2xl border-none shadow-2xl overflow-hidden flex flex-col"
        onPointerDownOutside={(e) => {
          if (isUploading) e.preventDefault();
        }}
      >
        <DialogHeader
          title="Upload Media Assets"
          description={`Target folder: ${currentPath}`}
        />

        <div className="flex flex-col flex-1 min-h-0">
          <DialogPadding className="space-y-4 pt-2">
            {/* Dropzone Area */}
            <div
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
              onClick={() => fileInputRef.current?.click()}
              className={`flex flex-col items-center justify-center border-2 border-dashed rounded-2xl p-6 text-center cursor-pointer transition-all ${isDragging
                ? "border-primary bg-primary/10 scale-[1.01]"
                : "border-border/80 bg-sidebar-softer/40 hover:bg-sidebar-softer/80 hover:border-border"
                }`}
            >
              <input
                ref={fileInputRef}
                type="file"
                multiple
                className="hidden"
                onChange={(e) => {
                  if (e.target.files && e.target.files.length > 0) {
                    addFilesToQueue(e.target.files);
                    // Reset input so same file can be chosen again if needed
                    e.target.value = "";
                  }
                }}
              />
              <div className="size-12 rounded-full bg-primary/10 flex items-center justify-center text-primary mb-3">
                <UploadCloud className="size-6" />
              </div>
              <p className="text-sm font-medium text-c-90">
                Click to browse or drag and drop files here
              </p>
              <p className="text-xs text-muted-foreground mt-1">
                Supports .ai, .blend, .svg, .png, .jpg, .mp4, 3D models, docs, etc.
              </p>
            </div>

            {/* Queued Files List */}
            {queue.length > 0 && (
              <div className="flex flex-col gap-2 max-h-55 overflow-y-auto pr-1">
                <div className="flex items-center justify-between text-xs text-muted-foreground px-1">
                  <span>Selected Files ({queue.length})</span>
                  {!isUploading && (
                    <button
                      type="button"
                      onClick={() => setQueue([])}
                      className="text-xs text-muted-foreground hover:text-red-500 transition cursor-pointer"
                    >
                      Clear all
                    </button>
                  )}
                </div>

                {queue.map((item) => (
                  <div
                    key={item.id}
                    className="flex flex-col gap-1.5 p-2.5 rounded-xl bg-sidebar-softer/60 border border-border/40 text-xs"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-2 min-w-0 flex-1">
                        {getUploadFileIcon(item.name)}
                        <span className="font-medium text-c-90 truncate" title={item.name}>
                          {item.name}
                        </span>
                        <span className="text-muted-foreground shrink-0">
                          ({formatBytes(item.size)})
                        </span>
                      </div>

                      <div className="flex items-center gap-1.5 shrink-0">
                        {item.status === "pending" && (
                          <span className="text-[11px] text-muted-foreground">Ready</span>
                        )}
                        {item.status === "uploading" && (
                          <span className="flex items-center gap-1 text-[11px] text-primary font-medium">
                            <Loader2 className="size-3 animate-spin" />
                            {item.progress}%
                          </span>
                        )}
                        {item.status === "confirming" && (
                          <span className="flex items-center gap-1 text-[11px] text-amber-500 font-medium">
                            <Loader2 className="size-3 animate-spin" />
                            Saving...
                          </span>
                        )}
                        {item.status === "success" && (
                          <span className="flex items-center gap-1 text-[11px] text-emerald-500 font-medium">
                            <CheckCircle2 className="size-3.5" />
                            Done
                          </span>
                        )}
                        {item.status === "error" && (
                          <span
                            className="flex items-center gap-1 text-[11px] text-red-500 font-medium"
                            title={item.errorMessage}
                          >
                            <AlertCircle className="size-3.5" />
                            Failed
                          </span>
                        )}

                        {!isUploading && item.status !== "success" && (
                          <button
                            type="button"
                            onClick={() => removeQueuedFile(item.id)}
                            className="text-muted-foreground hover:text-red-500 p-0.5 rounded cursor-pointer transition"
                          >
                            <X className="size-3.5" />
                          </button>
                        )}
                      </div>
                    </div>

                    {/* Progress Bar */}
                    {(item.status === "uploading" || item.status === "confirming") && (
                      <div className="w-full h-1.5 bg-sidebar-softer rounded-full overflow-hidden">
                        <div
                          className="h-full bg-primary transition-all duration-200"
                          style={{ width: `${item.progress}%` }}
                        />
                      </div>
                    )}

                    {item.status === "error" && item.errorMessage && (
                      <p className="text-[10px] text-red-500 truncate">{item.errorMessage}</p>
                    )}
                  </div>
                ))}
              </div>
            )}
          </DialogPadding>

          <DialogFooter className="mt-4">
            <Button
              type="button"
              variant="tertiary"
              onClick={handleClose}
              disabled={isUploading}
            >
              {allSuccessful ? "Done" : "Cancel"}
            </Button>
            {hasPending && (
              <Button
                type="button"
                onClick={handleStartUpload}
                disabled={isUploading}
                className="flex items-center gap-2"
              >
                {isUploading ? (
                  <>
                    <Loader2 className="size-4 animate-spin" />
                    <span>Uploading...</span>
                  </>
                ) : (
                  <>
                    <UploadCloud className="size-4" />
                    <span>Upload {queue.length > 0 ? `(${queue.length})` : ""}</span>
                  </>
                )}
              </Button>
            )}
          </DialogFooter>
        </div>
      </DialogContent >
    </Dialog >
  );
}
