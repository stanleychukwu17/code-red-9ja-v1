import { Button } from "@repo/ui/components/button";
import { GreyCardTitle, GreyCardWrapper } from "./Shared";

/**
 * Configuration options for `ElectionStatusCard`.
 */
interface ElectionStatusCardProps {
  /** Whether the election has already started at this polling unit */
  hasStarted?: boolean;
  /** Callback triggered when the agent reports that election has commenced */
  onStartClick?: () => void;
  /** Callback triggered when the agent reports that voting has concluded */
  onEndClick?: () => void;
}

/**
 * Dashboard card prompting polling unit agents to report the commencement or conclusion
 * of voting at their assigned polling unit.
 */
export function ElectionStatusCard({
  hasStarted = false,
  onStartClick,
  onEndClick,
}: ElectionStatusCardProps) {
  return (
    <GreyCardWrapper>
      {/* Dynamic question prompting agent based on voting progress */}
      <GreyCardTitle
        label={
          hasStarted
            ? "Has election ended at your polling unit?"
            : "Has election started at your polling unit?"
        }
      />

      {/* Action button to open election-start or election-end reporting flow */}
      <Button
        type="button"
        variant="secondary"
        className="rounded-2xl mt-1 text-lg font-bold h-[52px]"
        onClick={hasStarted ? onEndClick : onStartClick}
      >
        {hasStarted ? "Yes, it has ended" : "Yes, it has started"}
      </Button>
    </GreyCardWrapper>
  );
}
