import { Button } from "@repo/ui/components/button";
import { AlertTriangleIcon } from "lucide-react";
import { GreyCardTitle, GreyCardWrapper } from "./Shared";

/**
 * Props for `UploadResultCard`.
 */
interface UploadResultCardProps {
  /** Callback triggered to navigate to the result sheet upload flow */
  onClick: () => void;
}

/**
 * Dashboard card prompting polling unit agents to photograph, record, and upload
 * the official polling unit result sheet (Form EC8A) once counting has completed.
 *
 * Displays a strict warning that uploading the official result sheet is mandatory for agent payout.
 */
export function UploadResultCard({ onClick }: UploadResultCardProps) {
  return (
    <GreyCardWrapper>
      {/* Instructions for photographing and recording the result sheet */}
      <GreyCardTitle label="When election is over. Take a picture & video of the final vote result paper and upload." />

      {/* Action button navigating to the result upload flow */}
      <Button
        type="button"
        variant="secondary"
        className="rounded-2xl mt-2 text-lg font-bold h-13"
        onClick={onClick}
      >
        Upload Voting Result
      </Button>

      {/* Mandatory task warning banner */}
      <div className="mt-2 bg-red-100/60 text-[#E02D3C] rounded-12 p-3 text-sm font-semibold flex items-start gap-2 border border-red-100">
        <AlertTriangleIcon className="size-5 shrink-0 mt-0.5" />
        If you miss uploading this, you won't be paid.
      </div>
    </GreyCardWrapper>
  );
}
