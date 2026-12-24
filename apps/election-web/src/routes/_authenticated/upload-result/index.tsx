import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useState, useRef, useEffect, useMemo } from "react";
import { toast } from "sonner";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useElection } from "#/hooks/useElection";
import { useAssignments } from "#/hooks/useAssignments";
import { PageHeader } from "#/components/Headers";
import { getPageHeader } from "#/lib/shared/meta";
import { OfflineSyncBanner } from "#/components/OfflineSyncBanner";
import { Button } from "@repo/ui/components/button";
import { StickyFooter } from "#/components/Footers";
import { PageWrapper } from "#/components/Wrappers";
import { getMyCollationResults, getPollingUnitResults } from "#/lib/server/polling_unit_results";
import { saveResultToOutbox, type OutboxResultItem, type ResultFormType } from "#/lib/outbox-db";
import { extractImageMetadata, extractVideoMetadata, type ExtractedMediaMetadata } from "#/lib/media-metadata";
import { useOfflineResultOutbox } from "#/lib/use-offline-result-outbox";
import { QUERY_KEYS } from "#/lib/config";
import { convertToWebP } from "@repo/ui/lib/image";
import { DescriptiveText, TitleText } from "@repo/ui/components/custom/Texts";
import { ElectionResultCard, type ElectionMediaState } from "./components/ElectionResultCard";
import { AssignmentsLoadingScreen, NoActiveElectionGroup, NoEligibleElections, ResultUploadUnavailable } from "./components/UploadResultGuard";
import { UploadResultGuidanceStep } from "./components/UploadResultGuidanceStep";
import { MissingVideoDialog } from "./components/MissingVideoDialog";

export const Route = createFileRoute("/_authenticated/upload-result/")({
  head: () => getPageHeader({ title: "Upload Election Results" }),
  component: UploadResultFlow,
});

// Maps each agent/supervisor role to the INEC result form they upload
const FORM_BY_ROLE: Record<string, ResultFormType> = {
  polling_agent: "EC8A",
  ward_election_supervisor: "EC8B",
  lga_election_supervisor: "EC8C",
  state_election_supervisor: "EC8D",
};

/**
 * Two-Step Result Sheet Upload Flow for Polling Agents.
 *
 * Step 1: Visual guidance & example of a clear INEC Form EC8A capture.
 * Step 2: List of elections under the agent's watch, each with dedicated
 *         Upload Image and Upload Video actions plus submission status.
 */
function UploadResultFlow() {
  const navigate = useNavigate();

  const { selectedElectionGroup, electionDay } = useElection();
  const { pollingUnitAssignment, supervisorAssignment, pollingUnitId, elections, role_type, isLoading: assignmentsLoading } = useAssignments();
  const { pendingCount, pendingElectionIds, isOnline, refreshCount, triggerSync } = useOfflineResultOutbox();

  // Pick the form code (EC8A-EC8D) and page title based on the user's role
  const expectedForm: ResultFormType = (role_type && FORM_BY_ROLE[role_type]) || "EC8A";
  const isPollingUnitForm = expectedForm === "EC8A";
  const uploadTitle = `${!isPollingUnitForm ? "Upload Collation Results" : "Upload Election Results"} (${expectedForm})`;

  const scrollRef = useRef<HTMLDivElement>(null); // Lets us scroll back to the top
  const [step, setStep] = useState<1 | 2>(1); // 1 shows the guide, 2 shows the upload form

  // Per-election selected image/video files keyed by election ID
  const [mediaByElection, setMediaByElection] = useState<
    Record<number, ElectionMediaState>
  >({});

  const mediaByElectionRef = useRef(mediaByElection);
  mediaByElectionRef.current = mediaByElection;
  const [activeElectionId, setActiveElectionId] = useState<number | null>(null);
  const [submittingElectionId, setSubmittingElectionId] = useState<number | null>(null);
  const [disruptedByElection, setDisruptedByElection] = useState<Record<number, boolean>>({});
  const [disruptionCodeByElection, setDisruptionCodeByElection] = useState<Record<number, string>>({});
  const [disruptionReasonByElection, setDisruptionReasonByElection] = useState<Record<number, string>>({});
  const [videoWarningElectionId, setVideoWarningElectionId] = useState<number | null>(null);

  const imageInputRef = useRef<HTMLInputElement>(null);
  const videoInputRef = useRef<HTMLInputElement>(null);

  // Fetch already-submitted EC8A results for polling unit agents
  const { data: existingPUResultsRes } = useQuery({
    queryKey: QUERY_KEYS.pollingUnitResults(selectedElectionGroup?.id ?? 0, pollingUnitId ?? 0),
    enabled: isPollingUnitForm && !!selectedElectionGroup?.id && !!pollingUnitId,
    queryFn: () => getPollingUnitResults({
      data: {
        election_group_id: selectedElectionGroup!.id,
        polling_unit_id: pollingUnitId!,
        limit: 100,
      },
    }),
    staleTime: Infinity,
  });

  // Fetch already-submitted EC8B-EC8D collation results for supervisors
  const { data: existingCollationResultsRes } = useQuery({
    queryKey: QUERY_KEYS.myCollationResults(selectedElectionGroup?.id ?? 0),
    enabled: !isPollingUnitForm && !!selectedElectionGroup?.id,
    queryFn: () => getMyCollationResults({
      data: { election_group_id: selectedElectionGroup!.id },
    }),
    staleTime: Infinity,
  });

  // Track election IDs that already have submitted results for this role/scope
  const submittedElectionIds = useMemo(() => {
    const ids = new Set<number>();
    const activeRes = isPollingUnitForm ? existingPUResultsRes : existingCollationResultsRes;
    const list = activeRes?.data?.results || activeRes?.data;
    if (Array.isArray(list)) {
      for (const item of list) {
        if (item?.election_id) ids.add(Number(item.election_id));
      }
    }
    return ids;
  }, [isPollingUnitForm, existingPUResultsRes, existingCollationResultsRes]);

  // Reset scroll position when switching steps
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTo({ top: 0, behavior: "smooth" });
    }
  }, [step]);

  // Cleanup any created object URLs on unmount
  useEffect(() => {
    return () => {
      Object.values(mediaByElectionRef.current).forEach((entry) => {
        if (entry.image) URL.revokeObjectURL(entry.image.url);
        if (entry.video) URL.revokeObjectURL(entry.video.url);
      });
    };
  }, []);

  // Opens the camera/file picker for a specific election
  const triggerMediaPicker = (electionId: number, type: "image" | "video") => {
    setActiveElectionId(electionId);

    if (type === "image") {
      imageInputRef.current?.click();
    } else {
      videoInputRef.current?.click();
    }
  };

  // Store selected image or video file preview for the active election
  const handleMediaChange = (e: React.ChangeEvent<HTMLInputElement>, type: "image" | "video") => {
    const file = e.target.files?.[0];
    if (!file || activeElectionId === null) return;

    setMediaByElection((prev) => {
      const existing = prev[activeElectionId]?.[type];

      // Free memory from the previous preview URL if replacing an existing file
      if (existing) URL.revokeObjectURL(existing.url);

      return {
        ...prev,
        [activeElectionId]: {
          ...prev[activeElectionId],
          [type]: {
            url: URL.createObjectURL(file),
            type,
            file,
          },
        },
      };
    });

    e.target.value = "";
  };

  // Clear selected media and revoke its preview blob URL
  const removeMedia = (electionId: number, type: "image" | "video") => {
    setMediaByElection((prev) => {
      const current = prev[electionId];
      if (!current?.[type]) return prev;

      // Free preview blob URL before removing the entry from state
      URL.revokeObjectURL(current[type]!.url);
      const nextEntry = { ...current };
      delete nextEntry[type];

      return {
        ...prev,
        [electionId]: nextEntry,
      };
    });
  };

  // Step back to instructions or return to home
  const handleBack = () => {
    if (step === 2) {
      setStep(1);
    } else {
      navigate({ to: "/" });
    }
  };

  // Queue result image (compressed to WebP) and optional video into IndexedDB, then sync immediately if online
  const submitMutation = useMutation({
    mutationFn: async (electionId: number) => {
      if (!selectedElectionGroup?.id) throw new Error("No active election group.");

      if (isPollingUnitForm && !pollingUnitAssignment?.id) {
        throw new Error("No active polling unit assignment.");
      }
      if (!isPollingUnitForm && !supervisorAssignment?.data) {
        throw new Error("No active supervisor assignment.");
      }

      const isDisrupted = isPollingUnitForm && Boolean(disruptedByElection[electionId]);
      const disruptionCode = disruptionCodeByElection[electionId] ?? "";
      const disruptionReason = (disruptionReasonByElection[electionId] ?? "").trim();
      const media = mediaByElection[electionId]; // grabs the object of image and video uploaded

      // Require at least one piece of disruption info/media when disrupted, otherwise require the result sheet photo
      if (isDisrupted) {
        if (!disruptionCode && !disruptionReason && !media?.image && !media?.video) {
          throw new Error("Please select a disruption reason or attach details/media.");
        }
      } else if (!media?.image) {
        throw new Error("Please upload a result sheet image first.");
      }

      // Track which election card is currently submitting to show its spinner
      setSubmittingElectionId(electionId);

      let imageEntry: OutboxResultItem["image"];
      let imageMetadata: ExtractedMediaMetadata | undefined;
      if (media?.image) {
        // Extract EXIF & dimensions from the raw image File BEFORE WebP conversion strips EXIF.
        imageMetadata = await extractImageMetadata(media.image.file);

        // Shrink and convert the photo to WebP so it uploads faster
        let imageBlob: Blob = media.image.file;
        let imageName = media.image.file.name;
        try {
          const compressed = await convertToWebP(media.image.file, 0.85, 1600);
          imageBlob = compressed;
          imageName = compressed.name;
        } catch {
          // Fall back to original file if WebP compression fails
        }

        // Pack the final image name and data to save in the offline outbox
        imageEntry = { name: imageName, blob: imageBlob };
      }

      // Grab length and size info from the video if one was picked
      const videoMetadata: ExtractedMediaMetadata | undefined = media?.video
        ? await extractVideoMetadata(media.video.file)
        : undefined;

      // Build offline outbox record with form type, media, forensic metadata, and PU disruption info
      const outboxItem: OutboxResultItem = {
        id: `result_${expectedForm}_${electionId}_${Date.now()}_${Math.random().toString(36).substring(2, 8)}`,
        formType: expectedForm,
        electionId,
        electionGroupId: selectedElectionGroup.id,
        ...(isPollingUnitForm
          ? {
            pollingUnitId: pollingUnitId ?? 0,
            assignmentId: pollingUnitAssignment!.id,
            puOutcome: isDisrupted ? "disrupted" : "concluded",
            disruptionCode: isDisrupted && disruptionCode ? disruptionCode : undefined,
            disruptionReason: isDisrupted && disruptionReason ? disruptionReason : undefined,
          }
          : {}),
        image: imageEntry,
        video: media?.video ? { name: media.video.file.name, blob: media.video.file } : undefined,
        imageMetadata,
        videoMetadata,
        createdAt: Date.now(),
        syncStatus: "pending",
        retryCount: 0,
      };

      await saveResultToOutbox(outboxItem);
      await refreshCount();

      const synced = typeof navigator !== "undefined" && navigator.onLine
        ? await triggerSync() : 0;

      return { electionId, synced, isDisrupted };
    },

    onSuccess: ({ electionId, synced, isDisrupted }) => {
      removeMedia(electionId, "image");
      removeMedia(electionId, "video");
      // Reset disruption form fields after submitting a disrupted PU report
      if (isDisrupted) {
        setDisruptedByElection((prev) => ({ ...prev, [electionId]: false }));
        setDisruptionCodeByElection((prev) => ({ ...prev, [electionId]: "" }));
        setDisruptionReasonByElection((prev) => ({ ...prev, [electionId]: "" }));
      }

      if (synced > 0) {
        toast.success(isDisrupted ? "Disruption report submitted!" : "Result submitted successfully!");
      } else {
        toast.info("Saved offline. Your submission will sync automatically when connected.");
      }
    },

    onError: (err: any) => {
      toast.error(err.message || "Failed to save result");
    },

    onSettled: () => {
      setSubmittingElectionId(null);
    },
  });

  // Guards
  if (!selectedElectionGroup) return <NoActiveElectionGroup />;
  if (!import.meta.env.DEV && !electionDay) return <ResultUploadUnavailable onBack={() => navigate({ to: "/" })} />;
  if (assignmentsLoading) return <AssignmentsLoadingScreen />;
  if (elections.length === 0) return <NoEligibleElections onBack={() => navigate({ to: "/" })} />;

  return (
    <PageWrapper>
      {/* Top Header with step-aware back navigation */}
      <PageHeader onBackClick={handleBack} />

      <div ref={scrollRef} className="flex-1 overflow-y-auto pb-32">
        {/* STEP 1: Visual Guidance & Reference Example */}
        {step === 1 && <UploadResultGuidanceStep formType={expectedForm} />}

        {/* STEP 2: Elections Under Watch with Image & Video Upload Actions */}
        {step === 2 && (
          <div className="px-4 flex flex-col gap-5 max-w-160 mx-auto">
            <div className="space-y-1.5 mt-2">
              <TitleText
                text={uploadTitle}
                size="lg"
                className="text-c-90"
              />
              <DescriptiveText
                text="Select each election under your watch to upload the result sheet image and optional video."
                size="sm"
              />
            </div>

            {/* Offline / Pending Sync Banner */}
            <OfflineSyncBanner
              isOnline={isOnline}
              pendingCount={pendingCount}
              onSync={triggerSync}
              itemLabel="result"
            />

            <div className="flex flex-col gap-4">
              {elections.map((election: any) => (
                <ElectionResultCard
                  key={election.id}
                  election={election}
                  formType={expectedForm}
                  media={mediaByElection[election.id]}
                  isSubmitted={submittedElectionIds.has(Number(election.id))}
                  isQueuedOffline={pendingElectionIds.has(Number(election.id))}
                  isDisrupted={Boolean(disruptedByElection[election.id])}
                  disruptionCode={disruptionCodeByElection[election.id] ?? ""}
                  disruptionReason={disruptionReasonByElection[election.id] ?? ""}
                  isSubmittingThis={
                    submitMutation.isPending &&
                    submittingElectionId === election.id
                  }
                  isSubmitDisabled={submitMutation.isPending}
                  onTriggerMedia={(type) => triggerMediaPicker(election.id, type)}
                  onRemoveMedia={(type) => removeMedia(election.id, type)}

                  onToggleDisrupted={() =>
                    setDisruptedByElection((prev) => ({
                      ...prev,
                      [election.id]: !prev[election.id],
                    }))
                  }

                  onDisruptionCodeChange={(code) =>
                    setDisruptionCodeByElection((prev) => ({
                      ...prev,
                      [election.id]: code,
                    }))
                  }

                  onDisruptionReasonChange={(reason) =>
                    setDisruptionReasonByElection((prev) => ({
                      ...prev,
                      [election.id]: reason,
                    }))
                  }

                  onSubmit={() => {
                    if (!mediaByElection[election.id]?.video) {
                      setVideoWarningElectionId(election.id);
                      return;
                    }
                    submitMutation.mutate(election.id);
                  }}
                />
              ))}
            </div>
          </div>
        )}
      </div>

      {/* Hidden file inputs allowing camera capture or gallery selection on mobile */}
      <input
        type="file"
        accept="image/*"
        className="hidden"
        ref={imageInputRef}
        onChange={(e) => handleMediaChange(e, "image")}
      />
      <input
        type="file"
        accept="video/*"
        className="hidden"
        ref={videoInputRef}
        onChange={(e) => handleMediaChange(e, "video")}
      />

      {/* Warning dialog when submitting without a verification video */}
      {videoWarningElectionId !== null && (
        <MissingVideoDialog
          isDisrupted={Boolean(disruptedByElection[videoWarningElectionId])}
          onClose={() => setVideoWarningElectionId(null)}

          // Close the popup and send without a video
          onSkipAndSubmit={() => {
            const targetId = videoWarningElectionId;
            setVideoWarningElectionId(null);
            submitMutation.mutate(targetId);
          }}

          // Close the popup and open the video picker
          onAttachVideo={() => {
            const targetId = videoWarningElectionId;
            setVideoWarningElectionId(null);
            triggerMediaPicker(targetId, "video");
          }}
        />
      )}

      {/* Step 1 Sticky Footer: Next button */}
      {step === 1 && (
        <StickyFooter className="pb-14 bg-linear-to-t from-white via-white to-white/90">
          <Button
            type="button"
            variant="black"
            size="4xl"
            className="w-full rounded-full h-14 text-[16px] gap-2"
            onClick={() => setStep(2)}
          >
            Next
            <ArrowRight className="size-5" />
          </Button>
        </StickyFooter>
      )}
    </PageWrapper>
  );
}
