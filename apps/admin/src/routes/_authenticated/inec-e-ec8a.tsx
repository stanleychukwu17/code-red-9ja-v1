import { useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { Ec8aSheetUploadCard } from "#/components/inec-e-ec8a/Ec8aSheetUploadCard";
import { Ec8aCrossCheckResultCard } from "#/components/inec-e-ec8a/Ec8aCrossCheckResultCard";
import { Ec8aDeclaredFiguresCard, EMPTY_BALLOT_COUNTS, parseIntOrZero, type BallotCounts } from "#/components/inec-e-ec8a/Ec8aDeclaredFiguresCard";
import { confirmFileUpload, getPresignedUploadURL } from "#/lib/server/parties";
import { submitINECMockEEc8a, type MockEEc8aSubmitResult } from "#/lib/server/inec_grabber";
import { SelectElectionGroup, type ElectionGroup } from "@repo/ui/components/selects/election-group-select";
import { SelectElection, type Election } from "@repo/ui/components/selects/election-select";
import { SelectState, type State } from "@repo/ui/components/selects/state-select";
import { SelectLga, type Lga } from "@repo/ui/components/selects/lga-select";
import { SelectWard, type Ward } from "@repo/ui/components/selects/ward-select";
import { SelectPollingUnit, type PollingUnit } from "@repo/ui/components/selects/polling-unit-select";
import { getElectionGroups } from "#/lib/server/election_groups";
import { getElections } from "#/lib/server/elections";
import { getStates } from "#/lib/server/states";
import { getLGAs } from "#/lib/server/lgas";
import { getWards } from "#/lib/server/wards";
import { getPollingUnits } from "#/lib/server/polling_units";
import { Button } from "@repo/ui/components/button";
import { getPageHeader } from "#/lib/shared/meta";
import { CheckCircle2, FileSpreadsheet, Loader2, MapPin, RotateCcw, Upload } from "lucide-react";
import { toast } from "sonner";

export const Route = createFileRoute("/_authenticated/inec-e-ec8a")({
  head: () => getPageHeader({ title: "INEC E-EC8A" }),
  component: InecEEc8aPage,
});

const SELECT_TRIGGER_CLASS = ""
// "w-full h-10 px-3 rounded-lg border border-c-20 bg-white text-[14px] text-c-100 justify-between hover:bg-c-5 disabled:bg-c-5 disabled:text-c-40";

// Adapter to match SelectElection's expected camelCase payload shape
const fetchElectionsForSelect = ({ data }: {
  data: {
    electionGroupId?: number | string;
    stateId?: number;
    officeId?: number;
    limit?: number;
    cursor?: string;
  };
}) =>
  getElections({
    data: {
      election_group_id: data.electionGroupId ? Number(data.electionGroupId) : undefined,
      state_ids: data.stateId ? [data.stateId] : undefined,
      office_ids: data.officeId ? [data.officeId] : undefined,
      limit: data.limit ?? 50,
      cursor: data.cursor,
    },
  });

// Adapter to match SelectPollingUnit's expected snake_case payload shape
const fetchPollingUnitsForSelect = ({ data }: { data: { ward_id?: number; lga_id?: number }; }) =>
  getPollingUnits({
    data: {
      wardId: data.ward_id,
      localGovernmentId: data.lga_id,
    },
  });

const ALLOWED_IMAGE_MIME_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);

function resolveImageMimeType(file: File): string | null {
  if (ALLOWED_IMAGE_MIME_TYPES.has(file.type)) return file.type;
  const ext = file.name.split(".").pop()?.toLowerCase();
  if (ext === "jpg" || ext === "jpeg") return "image/jpeg";
  if (ext === "png") return "image/png";
  if (ext === "webp") return "image/webp";
  return null;
}

function InecEEc8aPage() {
  const [selectedGroup, setSelectedGroup] = useState<ElectionGroup | null>(null);
  const [selectedElection, setSelectedElection] = useState<Election | null>(null);
  const [selectedState, setSelectedState] = useState<State | null>(null);
  const [selectedLga, setSelectedLga] = useState<Lga | null>(null);
  const [selectedWard, setSelectedWard] = useState<Ward | null>(null);
  const [selectedPU, setSelectedPU] = useState<PollingUnit | null>(null);

  const [file, setFile] = useState<File | null>(null);
  const [ballotCounts, setBallotCounts] = useState<BallotCounts>(EMPTY_BALLOT_COUNTS);
  const [partyVotes, setPartyVotes] = useState<Record<string, string>>({});
  const [submitPhase, setSubmitPhase] = useState<"idle" | "uploading" | "submitting">("idle");
  const [submitResult, setSubmitResult] = useState<MockEEc8aSubmitResult | null>(null);

  // Clear the election when you pick a new group.
  const handleGroupChange = (group: ElectionGroup | null) => {
    setSelectedGroup(group);
    setSelectedElection(null);
  };
  // Clear smaller areas when you pick a new state, LGA, or ward.
  const handleStateChange = (state: State | null) => {
    setSelectedState(state);
    setSelectedLga(null);
    setSelectedWard(null);
    setSelectedPU(null);
  };
  const handleLgaChange = (lga: Lga | null) => {
    setSelectedLga(lga);
    setSelectedWard(null);
    setSelectedPU(null);
  };
  const handleWardChange = (ward: Ward | null) => {
    setSelectedWard(ward);
    setSelectedPU(null);
  };

  // Clear every choice, declared figures, and the picked image.
  const handleResetAll = () => {
    setSelectedGroup(null);
    setSelectedElection(null);
    setSelectedState(null);
    setSelectedLga(null);
    setSelectedWard(null);
    setSelectedPU(null);
    setFile(null);
    setBallotCounts(EMPTY_BALLOT_COUNTS);
    setPartyVotes({});
    setSubmitResult(null);
  };

  // Count how many of the 7 steps are filled in.
  const completedSteps = [
    Boolean(selectedGroup?.id),
    Boolean(selectedElection?.id),
    Boolean(selectedState?.id),
    Boolean(selectedLga?.id),
    Boolean(selectedWard?.id),
    Boolean(selectedPU?.id),
    Boolean(file),
  ].filter(Boolean).length;

  // Ready when all 7 fields are picked
  const isReadyToSubmit = completedSteps === 7;
  const isSubmitting = submitPhase !== "idle";

  // Add up all party votes typed in
  const partyVotesSum = useMemo(() =>
    Object.values(partyVotes).reduce(
      (sum, val) => sum + parseIntOrZero(val),
      0,
    ), [partyVotes]
  );

  const submitLabel =
    submitPhase === "uploading"
      ? "Uploading image to R2..." : submitPhase === "submitting" ? "Extracting & cross-checking..." : undefined;

  const handleSubmit = async () => {
    if (!isReadyToSubmit || !file || !selectedElection?.id || !selectedPU?.id || isSubmitting) {
      return;
    }

    setSubmitResult(null);
    setSubmitPhase("uploading");

    try {
      const mimeType = resolveImageMimeType(file);
      if (!mimeType) {
        toast.error("Only JPG, PNG, and WEBP images are allowed.");
        setSubmitPhase("idle");
        return;
      }

      // 1. Request presigned upload URL for R2
      const presignedRes = (await getPresignedUploadURL({
        data: {
          original_name: file.name,
          mime_type: mimeType,
          file_size: file.size,
          folder: "inec-e-ec8a-mock-results",
          is_public: true,
        },
      })) as {
        success?: boolean;
        message?: string;
        data?: { upload_url: string; public_url: string; file_id: number };
      };

      if (!presignedRes?.success || !presignedRes.data) {
        throw new Error(presignedRes?.message || "Failed to generate R2 upload URL");
      }

      const { upload_url, public_url, file_id } = presignedRes.data;

      // 2. Upload image directly to R2
      const putRes = await fetch(upload_url, {
        method: "PUT",
        headers: { "Content-Type": mimeType },
        body: file,
      });

      if (!putRes.ok) {
        await confirmFileUpload({ data: { id: file_id, success: false } });
        throw new Error("Failed to upload image to Cloudflare R2");
      }

      // 3. Confirm upload completed
      await confirmFileUpload({ data: { id: file_id, success: true } });

      // 4. Show submitting state
      setSubmitPhase("submitting");

      // Keep only parties with votes above 0
      const normalizedPartyVotes: Record<string, number> = {};
      for (const [shortName, val] of Object.entries(partyVotes)) {
        const votes = parseIntOrZero(val);
        if (votes > 0) {
          normalizedPartyVotes[shortName] = votes;
        }
      }

      // Send the photo and counts to the backend
      const submitRes = await submitINECMockEEc8a({
        data: {
          election_id: Number(selectedElection.id),
          polling_unit_id: Number(selectedPU.id),
          result_sheet_image_url: public_url,
          registered_voters: parseIntOrZero(ballotCounts.registered_voters),
          accredited_voters: parseIntOrZero(ballotCounts.accredited_voters),
          valid_votes: parseIntOrZero(ballotCounts.valid_votes),
          party_votes: normalizedPartyVotes,
        },
      });

      if (!submitRes?.success || !submitRes.data) {
        throw new Error(submitRes?.message || "Failed to process E-EC8A submission");
      }

      setSubmitResult(submitRes.data);

      if (!submitRes.data.saved) {
        toast.warning(`Values do not match the uploaded sheet (${submitRes.data.mismatch_count} mismatch(es)) — please recheck and resubmit.`);
      } else {
        toast.success("E-EC8A result matched and saved!");
      }
    } catch (error: any) {
      toast.error(error?.message || "Failed to upload E-EC8A result");
    } finally {
      setSubmitPhase("idle");
    }
  };

  return (
    <Layout>
      <PageHeader title="INEC E-EC8A" activeTab="" />

      <div className="space-y-6 pb-16">
        {/* Intro banner */}
        <div className="rounded-xl border border-c-15 bg-white p-5 flex items-center justify-between gap-4">
          <div className="flex items-start gap-3">
            <div className="p-2.5 rounded-xl bg-[#3BA93B]/10 text-[#3BA93B] shrink-0">
              <FileSpreadsheet className="size-5" />
            </div>
            <div>
              <h2 className="text-[16px] font-semibold text-c-100">
                Mock INEC Form E-EC8A Upload
              </h2>
              <p className="text-[13px] text-c-50 mt-0.5">
                Select the election and polling unit, attach an EC8A result sheet image, and submit to simulate an INEC E-EC8A upload.
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3 shrink-0">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-c-5 border border-c-15 px-3 py-1 text-[12px] font-medium text-c-80 tabular-nums">
              {isReadyToSubmit && <CheckCircle2 className="size-3.5 text-[#3BA93B]" />}
              {completedSteps} / 7 complete
            </span>
            <button
              type="button"
              onClick={handleResetAll}
              className="inline-flex items-center gap-1.5 rounded-lg border border-c-20 px-3 py-1.5 text-[13px] font-medium text-c-80 hover:bg-c-5 transition-colors cursor-pointer"
            >
              <RotateCcw className="size-3.5" />
              Reset
            </button>
          </div>
        </div>

        {/* Main 2-column form */}
        <div className="grid grid-cols-12 gap-6 items-start">
          {/* Left: Election & Location Selects */}
          <div className="col-span-7 rounded-xl border border-c-15 bg-white p-6 space-y-6">
            {/* Section 1: Election */}
            <div className="space-y-4">
              <div>
                <h3 className="text-[15px] font-semibold text-c-100">
                  1. Election Details
                </h3>
                <p className="text-[12px] text-c-50 mt-0.5">
                  Choose the election group and the specific election contest.
                </p>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Election Group
                  </label>
                  <SelectElectionGroup
                    selectedId={selectedGroup?.id}
                    update={(group) => handleGroupChange(group ?? null)}
                    fetchElectionGroups={getElectionGroups}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Election
                  </label>
                  <SelectElection
                    selectedId={selectedElection?.id}
                    electionGroupId={selectedGroup?.id}
                    disabled={!selectedGroup?.id}
                    update={(election) => setSelectedElection(election ?? null)}
                    fetchElection={fetchElectionsForSelect}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>
              </div>
            </div>

            <div className="border-t border-c-10" />

            {/* Section 2: Location */}
            <div className="space-y-4">
              <div>
                <h3 className="text-[15px] font-semibold text-c-100">
                  2. Polling Unit Location
                </h3>
                <p className="text-[12px] text-c-50 mt-0.5">
                  Drill down from state to the exact polling unit for this EC8A sheet.
                </p>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    State
                  </label>
                  <SelectState
                    selectedId={selectedState?.id}
                    update={(state) => handleStateChange(state ?? null)}
                    fetchStates={getStates}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    LGA
                  </label>
                  <SelectLga
                    selectedId={selectedLga?.id}
                    stateId={selectedState?.id ? Number(selectedState.id) : undefined}
                    disabled={!selectedState?.id}
                    update={(lga) => handleLgaChange(lga ?? null)}
                    fetchLGAs={getLGAs}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Ward
                  </label>
                  <SelectWard
                    selectedId={selectedWard?.id}
                    stateId={selectedState?.id ? Number(selectedState.id) : undefined}
                    lgaId={selectedLga?.id ? Number(selectedLga.id) : undefined}
                    disabled={!selectedLga?.id}
                    update={(ward) => handleWardChange(ward ?? null)}
                    fetchWards={getWards}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Polling Unit
                  </label>
                  <SelectPollingUnit
                    selectedId={selectedPU?.id}
                    ward_id={selectedWard?.id ? Number(selectedWard.id) : undefined}
                    disabled={!selectedWard?.id}
                    update={(pu) => setSelectedPU(pu ?? null)}
                    fetchPollingUnits={fetchPollingUnitsForSelect}
                    size="sm"
                    className={SELECT_TRIGGER_CLASS}
                  />
                </div>
              </div>
            </div>

            {/* Selected location breadcrumb */}
            {(selectedState || selectedElection) && (
              <div className="rounded-lg bg-c-5 border border-c-15 p-3.5 flex items-start gap-2.5 text-[12px] text-c-80">
                <MapPin className="size-4 text-[#3BA93B] shrink-0 mt-0.5" />
                <div className="space-y-0.5 min-w-0">
                  {selectedElection && (
                    <p className="font-semibold text-c-100 truncate">
                      {selectedGroup?.name} &rarr; {selectedElection.name}
                    </p>
                  )}
                  <p className="text-c-60 truncate">
                    {[
                      selectedState?.name,
                      selectedLga?.name,
                      selectedWard?.name,
                      selectedPU ? `${selectedPU.pu_code ? `${selectedPU.pu_code} ` : ""}${selectedPU.name}` : null,
                    ]
                      .filter(Boolean)
                      .join(" / ")}
                  </p>
                </div>
              </div>
            )}
          </div>

          {/* Right: EC8A Sheet Image */}
          <Ec8aSheetUploadCard
            file={file}
            onFileChange={setFile}
            isSubmitting={isSubmitting}
          />
        </div>

        <Ec8aDeclaredFiguresCard
          ballotCounts={ballotCounts}
          onBallotCountsChange={setBallotCounts}
          partyVotes={partyVotes}
          onPartyVotesChange={setPartyVotes}
        />

        {/* Submit bar */}
        <div className="rounded-xl border border-c-15 bg-white px-6 py-4 flex items-center justify-between gap-4">
          <p className="text-[13px] text-c-50">
            {isReadyToSubmit
              ? "Ready to upload the EC8A sheet and cross-check your declared figures."
              : "Complete all 6 selections and attach an EC8A image to enable upload."}
          </p>
          <div className="flex items-center gap-4 shrink-0">
            <span className="inline-flex items-center rounded-full bg-c-5 border border-c-15 px-3.5 py-2 text-[13px] font-medium text-c-70 tabular-nums">
              Total Votes: <strong className="ml-1.5 text-c-100">{partyVotesSum.toLocaleString()}</strong>
            </span>
            <Button
              type="button"
              onClick={handleSubmit}
              disabled={!isReadyToSubmit || isSubmitting}
              className="h-11 px-6 rounded-lg bg-[#3BA93B] hover:bg-[#329332] text-white font-semibold text-[14px] disabled:opacity-50 shrink-0"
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
          </div>
        </div>

        {submitResult && <Ec8aCrossCheckResultCard result={submitResult} />}
      </div>
    </Layout>
  );
}
