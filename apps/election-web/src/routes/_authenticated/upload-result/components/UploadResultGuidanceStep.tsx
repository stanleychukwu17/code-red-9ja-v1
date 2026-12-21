import { Camera, ShieldAlert, Video } from "lucide-react";
import { DescriptiveText, TitleText } from "@repo/ui/components/custom/Texts";
import type { ResultFormType } from "#/lib/outbox-db";

const EXAMPLE_RESULT_SHEET_URL =
  "https://res.cloudinary.com/dhtcwqsx4/image/upload/v1784365430/Free9ja/pictures/Example_-_Election_Result_zcloos.webp";

const SCOPE_LABEL_BY_FORM: Record<ResultFormType, { location: string; sheet: string }> = {
  EC8A: { location: "polling unit environment", sheet: "EC8A result sheet" },
  EC8B: { location: "ward collation center", sheet: "EC8B ward collation sheet" },
  EC8C: { location: "LGA collation center", sheet: "EC8C LGA collation sheet" },
  EC8D: { location: "state collation center", sheet: "EC8D state collation sheet" },
};

/**
 * Step 1 of the result upload flow: guides agents and supervisors to capture clear photos
 * and a 15+ second video outside the app before returning to upload (one-time submission).
 */
export function UploadResultGuidanceStep({ formType = "EC8A" }: { formType?: ResultFormType }) {
  const { location, sheet } = SCOPE_LABEL_BY_FORM[formType];

  return (
    <div className="px-4 flex flex-col gap-6 max-w-160 mx-auto">
      <div className="space-y-3 mt-2">
        <TitleText
          text={`Capture your ${formType} photo & video first`}
          size="lg"
          className="text-c-90"
        />
        <DescriptiveText
          text="Use your phone's camera outside the app first, then come back here to upload everything at once."
          size="sm"
        />

        <div className="space-y-2.5">
          <div className="rounded-2xl border border-border bg-card divide-y divide-border overflow-hidden">
            <div className="flex items-start gap-3 p-3.5">
              <div className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Camera className="size-4" />
              </div>
              <div className="min-w-0">
                <p className="text-sm font-semibold text-c-90">Clear photo of the {sheet}</p>
                <p className="text-xs leading-relaxed text-muted-foreground">
                  {formType === "EC8A" ? (
                    "Capture a sharp, well-lit photo matching the perfect example below."
                  ) : (
                    <>
                      Capture the page showing the <span className="font-semibold text-c-90">TOTAL NO. OF VOTES</span> row and the collation officer&apos;s stamp/signature.
                    </>
                  )}
                </p>
              </div>
            </div>

            <div className="flex items-start gap-3 p-3.5">
              <div className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Video className="size-4" />
              </div>
              <div className="min-w-0">
                <p className="text-sm font-semibold text-c-90">At least 15-second video</p>
                <p className="text-xs leading-relaxed text-muted-foreground">
                  Show both the {location} and the signed sheet as evidence in case of any issues from INEC.
                </p>
              </div>
            </div>
          </div>

          <div className="flex items-start gap-3 rounded-2xl border border-destructive/25 bg-destructive/10 p-3.5">
            <div className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-destructive/15 text-destructive">
              <ShieldAlert className="size-4" />
            </div>
            <div className="min-w-0">
              <p className="text-sm font-semibold text-destructive">Upload once only</p>
              <p className="text-xs leading-relaxed text-destructive/85">
                Once you submit your result, you will not get another chance to upload again.
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* Visual reference showing an ideal signed INEC result sheet capture */}
      <div className="space-y-3">
        <p className="text-[15px] font-bold text-c-80">
          Perfect Example:
        </p>
        <div className="rounded-2xl overflow-hidden border-[1.5px] border-c-90">
          <img
            src={EXAMPLE_RESULT_SHEET_URL}
            alt="Result sheet example"
            className="w-full object-cover"
          />
        </div>
      </div>
    </div>
  );
}
