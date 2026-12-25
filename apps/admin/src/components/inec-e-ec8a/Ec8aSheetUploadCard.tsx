import { useEffect, useRef, useState, type DragEvent } from "react";
import { Button } from "@repo/ui/components/button";
import { Image as ImageIcon, Loader2, Trash2, Upload } from "lucide-react";
import { toast } from "sonner";

function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

type Ec8aSheetUploadCardProps = {
  file: File | null;
  onFileChange: (file: File | null) => void;
  isReadyToSubmit: boolean;
  isSubmitting?: boolean;
  submitLabel?: string;
  onSubmit: () => void;
};

export function Ec8aSheetUploadCard({ file, onFileChange, isReadyToSubmit, isSubmitting = false, submitLabel, onSubmit }: Ec8aSheetUploadCardProps) {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [previewUrl, setPreviewUrl] = useState<string | null>(null);
    const [isDragging, setIsDragging] = useState(false);

    // Create and revoke the object URL whenever the selected file changes
    useEffect(() => {
      if (!file) {
        setPreviewUrl(null);
        if (fileInputRef.current) fileInputRef.current.value = "";
        return;
      }

      const url = URL.createObjectURL(file);
      setPreviewUrl(url);
      return () => URL.revokeObjectURL(url);
    }, [file]);

    // Check that the picked file is an image, then save it.
    const applyFile = (nextFile: File | null) => {
      if (!nextFile) {
        onFileChange(null);
        return;
      }
      if (!nextFile.type.startsWith("image/")) {
        toast.error("Please upload an image file (JPG, PNG, or WebP).");
        return;
      }
      onFileChange(nextFile);
    };

    // Handle an image dragged and dropped onto the upload box.
    const handleDrop = (e: DragEvent<HTMLDivElement>) => {
      e.preventDefault();
      setIsDragging(false);
      const dropped = e.dataTransfer.files?.[0] ?? null;
      if (dropped) applyFile(dropped);
    };

    return (
      <div className="col-span-5 rounded-xl border border-c-15 bg-white p-6 space-y-5">
        <div>
          <h3 className="text-[15px] font-semibold text-c-100">
            3. Form EC8A Sheet Image
          </h3>
          <p className="text-[12px] text-c-50 mt-0.5">
            Upload a clear photo or scan of the signed Form EC8A (JPG, PNG, or WebP).
          </p>
        </div>

        <input
          ref={fileInputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          onChange={(e) => applyFile(e.target.files?.[0] ?? null)}
          className="hidden"
        />

        {!previewUrl ? (
          <div
            role="button"
            tabIndex={0}
            onClick={() => fileInputRef.current?.click()}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                fileInputRef.current?.click();
              }
            }}
            onDragOver={(e) => {
              e.preventDefault();
              setIsDragging(true);
            }}
            onDragLeave={() => setIsDragging(false)}
            onDrop={handleDrop}
            className={`rounded-xl border-2 border-dashed p-8 text-center transition-colors cursor-pointer ${isDragging
              ? "border-[#3BA93B] bg-[#3BA93B]/5"
              : "border-c-20 bg-c-5/50 hover:border-[#3BA93B]/60 hover:bg-[#3BA93B]/3"
              }`}
          >
            <div className="mx-auto size-12 rounded-full bg-white border border-c-15 flex items-center justify-center mb-3 shadow-xs">
              <Upload className="size-5 text-[#3BA93B]" />
            </div>
            <p className="text-[14px] font-semibold text-c-100">
              Click to upload or drag &amp; drop
            </p>
            <p className="text-[12px] text-c-50 mt-1">
              JPG, PNG, or WebP result sheet photo
            </p>
          </div>
        ) : (
          <div className="rounded-xl border border-c-15 overflow-hidden bg-c-5">
            <div className="relative h-64 bg-c-10 flex items-center justify-center">
              <img
                src={previewUrl}
                alt="EC8A preview"
                className="h-full w-full object-contain"
              />
            </div>
            <div className="p-3 flex items-center justify-between gap-3 bg-white border-t border-c-15">
              <div className="flex items-center gap-2 min-w-0">
                <ImageIcon className="size-4 text-[#3BA93B] shrink-0" />
                <div className="min-w-0">
                  <p className="text-[13px] font-medium text-c-100 truncate">
                    {file?.name}
                  </p>
                  <p className="text-[11px] text-c-50 tabular-nums">
                    {file ? formatFileSize(file.size) : ""}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  disabled={isSubmitting}
                  onClick={() => fileInputRef.current?.click()}
                  className="rounded-lg border border-c-20 px-2.5 py-1 text-[12px] font-medium text-c-80 hover:bg-c-5 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  Replace
                </button>
                <button
                  type="button"
                  disabled={isSubmitting}
                  onClick={() => applyFile(null)}
                  className="p-1.5 rounded-lg text-c-50 hover:text-red-600 hover:bg-red-50 transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                  aria-label="Remove image"
                >
                  <Trash2 className="size-4" />
                </button>
              </div>
            </div>
          </div>
        )}

        <Button
          type="button"
          onClick={onSubmit}
          disabled={!isReadyToSubmit || isSubmitting}
          className="w-full h-11 rounded-lg bg-[#3BA93B] hover:bg-[#329332] text-white font-semibold text-[14px] disabled:opacity-50"
        >
          {isSubmitting ? (
            <>
              <Loader2 className="size-4 mr-2 animate-spin" />
              {submitLabel || "Submitting..."}
            </>
          ) : (
            <>
              <Upload className="size-4 mr-2" />
              Upload E-EC8A Result
            </>
          )}
        </Button>

        {!isReadyToSubmit && (
          <p className="text-center text-[12px] text-c-50">
            Complete all 6 selections and attach an EC8A image to enable upload.
          </p>
        )}
      </div>
    );
  }
