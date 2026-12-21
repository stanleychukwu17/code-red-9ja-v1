import { Video } from "lucide-react";
import { Button } from "@repo/ui/components/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogPadding, DialogTitle } from "@repo/ui/components/dialog";

type MissingVideoDialogProps = {
  isDisrupted: boolean;
  onClose: () => void;
  onSkipAndSubmit: () => void;
  onAttachVideo: () => void;
};

/**
 * Warning dialog shown when an agent tries to submit a result without attaching a verification video.
 */
export function MissingVideoDialog({
  isDisrupted,
  onClose,
  onSkipAndSubmit,
  onAttachVideo,
}: MissingVideoDialogProps) {
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md rounded-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-base">
            <Video className="size-4 text-emerald-500" />
            No video attached
          </DialogTitle>
          <DialogDescription className="text-xs leading-relaxed pt-1">
            {isDisrupted
              ? "If it is safe to do so, please attach a short video of the disruption or cancellation notice as evidence — it helps verify the incident faster. You won't be able to add a video after submitting."
              : "Please attach a short 5s to 15s video of the signed result sheet if you can — it speeds up verification and reward approval. You won't be able to add a video after submitting."}
          </DialogDescription>
        </DialogHeader>
        <DialogPadding className="pt-0">
          <DialogFooter className="flex-col sm:flex-row gap-2">
            <Button
              type="button"
              variant="outline"
              className="w-full sm:w-auto rounded-full"
              onClick={onSkipAndSubmit}
            >
              Skip &amp; Submit
            </Button>
            <Button
              type="button"
              variant="black"
              className="w-full sm:w-auto rounded-full gap-1.5"
              onClick={onAttachVideo}
            >
              <Video className="size-4" />
              Attach Video
            </Button>
          </DialogFooter>
        </DialogPadding>
      </DialogContent>
    </Dialog>
  );
}
