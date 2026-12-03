import { useState } from "react";
import { Button } from "@repo/ui/components/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogPadding } from "@repo/ui/components/dialog";
import { Input } from "@repo/ui/components/input";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2, FolderPlus } from "lucide-react";
import { createAssetFolder } from "#/lib/server/assets";
import { QUERY_KEYS } from "#/lib/config";
import { toast } from "sonner";

export type CreateAssetFolderDialogProps = {
  open: boolean;
  onClose: () => void;
  parentId?: number;
  currentPath?: string;
  onSuccess?: () => void;
};

export function CreateAssetFolderDialog({ open, onClose, parentId, currentPath = "Root", onSuccess }: CreateAssetFolderDialogProps) {
  // Form state and inline validation error
  const queryClient = useQueryClient();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState<string | null>(null);

  // Split comma-separated folder input into trimmed, unique, non-empty names (replacing _ with -)
  const parseFolderNames = (raw: string) =>
    Array.from(new Set(raw.split(",").map((s) => s.trim().replace(/_/g, "-")).filter(Boolean)));

  const parsedNames = parseFolderNames(name);

  // Validate folder name(s) and create them under `parentId`
  const createMutation = useMutation({
    mutationFn: async () => {
      const names = parseFolderNames(name);
      if (names.length === 0) {
        throw new Error("Folder name is required");
      }

      // Reject folder names containing path separators so R2 key prefixes stay flat under parentId
      const invalid = names.find((n) => n.includes("/") || n.includes("\\"));
      if (invalid) {
        throw new Error(`Folder name "${invalid}" cannot contain slashes`);
      }

      // Create all folders concurrently; Promise.allSettled wraps each outcome as
      // { status: "fulfilled", value: folderName } or { status: "rejected", reason: err }
      const cleanDesc = description.trim() || undefined;
      const results = await Promise.allSettled(
        names.map(async (folderName) => {
          const res = await createAssetFolder({
            data: { name: folderName, parent_id: parentId, description: cleanDesc },
          });

          if (!res || !res.success) {
            throw new Error(res?.message || `Failed to create "${folderName}"`);
          }

          return folderName;
        }),
      );

      // Partition batch outcomes into succeeded and failed lists for partial-success reporting
      const created: string[] = [];
      const failed: { name: string; message: string }[] = [];
      results.forEach((r, idx) => {
        if (r.status === "fulfilled") {
          created.push(r.value);
        } else {
          failed.push({
            name: names[idx]!,
            message: r.reason?.message || "Failed",
          });
        }
      });

      if (created.length === 0) {
        throw new Error(failed[0]?.message || "Failed to create folder");
      }

      return { created, failed };
    },
    onSuccess: ({ created, failed }) => {
      // Refresh the current parent folder's list
      queryClient.invalidateQueries({
        queryKey: QUERY_KEYS.assets.folders(parentId),
      });
      toast.success(
        created.length === 1
          ? `Folder "${created[0]}" created successfully`
          : `Created ${created.length} folders successfully`,
      );
      onSuccess?.();

      if (failed.length > 0) {
        // Keep only failed folder names in the input so the user can retry them
        setName(failed.map((f) => f.name).join(", "));
        setError(`Failed to create: ${failed.map((f) => `${f.name} (${f.message})`).join("; ")}`);
        return;
      }

      setName("");
      setDescription("");
      setError(null);
      onClose();
    },
    onError: (err: any) => {
      setError(err?.message || "An error occurred while creating the folder");
    },
  });

  // Clear previous errors and trigger folder creation
  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    createMutation.mutate();
  };

  // Prevent closing while a request is in flight; otherwise reset form state
  const handleClose = () => {
    if (createMutation.isPending) return;
    setName("");
    setDescription("");
    setError(null);
    onClose();
  };

  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && handleClose()}>
      <DialogContent
        className="max-w-md p-0 rounded-2xl border-none shadow-2xl overflow-hidden flex flex-col"
        onPointerDownOutside={(e) => {
          if (createMutation.isPending) e.preventDefault();
        }}
      >
        <DialogHeader
          title="Create New Folder"
          description={`Creating inside: ${currentPath}`}
        />

        <form onSubmit={handleSubmit} className="flex flex-col flex-1 min-h-0">
          <DialogPadding className="space-y-4 pt-2">
            {error && (
              <div className="p-3 text-sm font-medium text-red-600 bg-red-500/10 border border-red-500/20 rounded-xl">
                {error}
              </div>
            )}

            <div className="space-y-1.5">
              <label htmlFor="folder-name" className="text-xs font-medium text-c-80">
                Folder Name(s) <span className="text-red-500">*</span>
              </label>
              <Input
                id="folder-name"
                placeholder="e.g. south-east, south-south, south-west"
                value={name}
                onChange={(e) => setName(e.target.value)}
                autoFocus
                disabled={createMutation.isPending}
              />
              <p className="text-[11px] text-muted-foreground">
                Separate multiple folder names with commas to create them at once.
              </p>
            </div>

            <div className="space-y-1.5">
              <label htmlFor="folder-desc" className="text-xs font-medium text-c-80">
                Description <span className="text-muted-foreground text-[11px]">(optional)</span>
              </label>
              <Input
                id="folder-desc"
                placeholder="Brief description of this folder's contents"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                disabled={createMutation.isPending}
              />
            </div>
          </DialogPadding>

          <DialogFooter className="mt-4">
            <Button
              type="button"
              variant="tertiary"
              onClick={handleClose}
              disabled={createMutation.isPending}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              disabled={parsedNames.length === 0 || createMutation.isPending}
              className="flex items-center gap-2"
            >
              {createMutation.isPending ? (
                <>
                  <Loader2 className="size-4 animate-spin" />
                  <span>Creating...</span>
                </>
              ) : (
                <>
                  <FolderPlus className="size-4" />
                  <span>
                    {parsedNames.length > 1 ? `Create ${parsedNames.length} Folders` : "Create Folder"}
                  </span>
                </>
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
