import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Image as ImageIcon, MoveRight, Play, Video, X } from "lucide-react";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useUserParty } from "#/hooks/useUserParty";
import { getPollingUnitResultDetails } from "#/lib/server/election-results";
import { PreviewPartyScoresSidebar } from "./PreviewPartyScoresSidebar";

export type PreviewPartyScore = {
  partyShortName: string;
  barColor?: string;
  agentPartyVote?: number;
  inecPartyVote?: number;
};

export type PreviewAgentSubmission = {
  id: string | number;
  agentName: string;
  avatarUrl?: string;
  partyLabel?: string;
  hasImage?: boolean;
  hasVideo?: boolean;
  onSelect?: () => void;
};

export type ResultSheetPreviewData = {
  pu_data?: any;
  inec_data?: any;
  scores?: PreviewPartyScore[];
  agents?: PreviewAgentSubmission[];
};

type ResultSheetPreviewDialogProps = {
  data: ResultSheetPreviewData | null;
  onOpenChange: (open: boolean) => void;
};

// Displays side-by-side EC8A sheet images, party score comparisons, and agent submissions in a modal.
export function ResultSheetPreviewDialog({ data, onOpenChange }: ResultSheetPreviewDialogProps) {
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const electionGroupId = selectedGroup?.id;
  const electionId = selectedElection?.id;
  const partyId = party?.id;
  const puData = data?.pu_data;
  const inecData = data?.inec_data;
  const includeInec = !inecData;   // Ask for INEC data only if we don't have it yet
  const includeFinal = !puData;    // Ask for agent final data only if we don't have it yet
  const pollingUnitId = puData?.polling_unit_id ?? inecData?.polling_unit_id;
  const puName = puData?.polling_unit_name ?? inecData?.polling_unit_name ?? "";
  const puCode = puData?.polling_unit_code ?? inecData?.polling_unit_code ?? "";

  console.log(data)
  // Track the INEC image, video toggle, and clicked agent inside the modal
  const [inec_result_image_url, setInecResultImageUrl] = useState<string | null>(null);
  const [showAgentVideo, setShowAgentVideo] = useState(false);
  const [selectedAgent, setSelectedAgent] = useState<any>(null);



  // Load this polling unit's agents and whichever result (INEC or final) the modal doesn't already have
  const fetchPUDetails = useServerFn(getPollingUnitResultDetails);
  const { data: puDetailsRes } = useQuery({
    queryKey: ["pu-result-details", electionId, electionGroupId, partyId, pollingUnitId, includeInec, includeFinal],
    queryFn: () => fetchPUDetails({
      data: {
        partyId: partyId as number,
        electionId: electionId as number,
        electionGroupId: electionGroupId as number,
        pollingUnitId: pollingUnitId as number,
        includeInec,
        includeFinal,
      },
    }),
    enabled: Boolean(data && electionId && electionGroupId && partyId && pollingUnitId),
    staleTime: 10 * 60 * 1000, // 10minutes staleness
  });
  const fetchedInecResult = puDetailsRes?.data?.inec_result; // the inec
  const fetchedFinalResult = puDetailsRes?.data?.final_result;
  const resolvedPuData = puData ?? fetchedFinalResult;

  // Show the clicked agent's image, or the main PU sheet image
  const agentImageUrl = selectedAgent
    ? selectedAgent.result_sheet_image_url || undefined
    : resolvedPuData ? resolvedPuData.result_sheet_image_url || undefined : undefined;

  // Show the clicked agent's video, or the main PU video
  const agentVideoUrl = selectedAgent
    ? selectedAgent.result_sheet_video_url || undefined
    : resolvedPuData?.result_sheet_video_url || undefined;

  // Keep inec_result_image_url in sync whenever data or fetched PU details change
  useEffect(() => {
    const nextInecUrl = inecData?.result_sheet_image_url ?? fetchedInecResult?.result_sheet_image_url ?? null;
    setInecResultImageUrl(nextInecUrl || null);
  }, [inecData, fetchedInecResult]);


  // Add INEC and agent party vote counts so we can show if they match
  const scores = useMemo(() => {
    const baseScores = data?.scores ?? [];
    const fetchedInecScores: any[] = fetchedInecResult?.scores ?? [];
    const fetchedAgentScores: any[] = fetchedFinalResult?.candidate_results ?? [];

    // Lookup table of INEC votes by party short name
    const inecVoteMap = new Map<string, number>();
    for (const sc of fetchedInecScores) {
      if (sc.party_short_name) {
        inecVoteMap.set(sc.party_short_name.toUpperCase(), sc.vote_count ?? 0);
      }
    }

    // Lookup table of agent votes by party short name
    const agentVoteMap = new Map<string, number>();
    for (const sc of fetchedAgentScores) {
      if (sc.party_short_name) {
        agentVoteMap.set(sc.party_short_name.toUpperCase(), sc.vote_count ?? 0);
      }
    }

    return baseScores.map((s) => {
      const key = s.partyShortName.toUpperCase();
      return {
        ...s,
        agentPartyVote: s.agentPartyVote ?? agentVoteMap.get(key),
        inecPartyVote: s.inecPartyVote ?? inecVoteMap.get(key),
      };
    });
  }, [data?.scores, fetchedInecResult?.scores, fetchedFinalResult?.candidate_results]);


  // Build the list of party agents and what happens when you click one
  const agents: PreviewAgentSubmission[] = useMemo(() => {
    if (data?.agents && data.agents.length > 0) return data.agents;
    const rawAgents: any[] = puDetailsRes?.data?.agents ?? [];
    return rawAgents.map((a) => ({
      id: a.assignment_id ?? a.user_id,
      agentName: `${a.first_name ?? ""} ${a.last_name ?? ""}`.trim() || "Party Agent",
      avatarUrl: a.avatar || undefined,
      hasImage: Boolean(a.result_sheet_image_url),
      hasVideo: Boolean(a.result_sheet_video_url),
      onSelect:
        a.result_sheet_image_url || a.result_sheet_video_url
          ? () => {
            setSelectedAgent(a);
            setShowAgentVideo(false);
          }
          : undefined,
    }));
  }, [data?.agents, puDetailsRes?.data?.agents]);

  // Reset back to the default sheet image and agent whenever a different PU preview is opened
  useEffect(() => {
    setShowAgentVideo(false);
    setSelectedAgent(null);
  }, [data]);

  return (
    <Dialog open={Boolean(data)} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="w-screen h-screen max-w-none max-h-none rounded-none border-0 p-0 bg-card gap-0"
      >
        <button
          type="button"
          onClick={() => onOpenChange(false)}
          aria-label="Close preview"
          className="absolute top-3 right-3 z-50 size-9 rounded-full bg-background/90 hover:bg-muted border border-border flex items-center justify-center text-foreground shadow-sm cursor-pointer transition-colors"
        >
          <X className="size-4" />
        </button>

        {/* Top bar showing the polling unit name and code */}
        <DialogHeader className="px-5 py-3 pr-14 border-b border-border shrink-0">
          <DialogTitle className="text-sm font-semibold text-foreground">
            {puName} ({puCode})
          </DialogTitle>
        </DialogHeader>

        {data && (
          <div className="flex-1 min-h-0 flex flex-col overflow-y-auto">
            {/* Main Viewer + Parties Scores Sidebar */}
            <div className="flex-1 min-h-0 flex flex-col lg:flex-row">
              {/* Left: Dark EC8A Image Viewer */}
              <div
                className={`min-h-screen`}
              >
                <div className="flex-1 h-[90vh] bg-neutral-950 p-3 grid grid-cols-1 md:grid-cols-2 gap-3">
                  <div className="relative rounded-lg overflow-hidden bg-black flex items-center justify-center min-h-80">
                    <span className="absolute top-3 left-3 z-10 rounded-full bg-indigo-600 px-3 py-1 text-[11px] font-semibold text-white shadow-sm">
                      your agent upload
                    </span>
                    {showAgentVideo && agentVideoUrl ? (
                      <video
                        src={agentVideoUrl}
                        controls
                        autoPlay
                        className="max-h-[78vh] w-full object-contain"
                      />
                    ) : agentImageUrl ? (
                      <img
                        src={agentImageUrl}
                        alt={`Agent result sheet for PU ${puCode}`}
                        className="max-h-[78vh] w-full object-contain"
                      />
                    ) : (
                      <p className="text-xs text-neutral-400">No agent image uploaded</p>
                    )}

                    {agentVideoUrl && (
                      <button
                        type="button"
                        onClick={() => setShowAgentVideo((prev) => !prev)}
                        title={showAgentVideo ? "See image" : "See video"}
                        className="absolute bottom-3 right-3 z-10 group flex items-center gap-2 rounded-xl border border-white/25 bg-black/80 hover:bg-black px-3 py-2 text-white shadow-lg backdrop-blur-sm cursor-pointer transition-all"
                      >
                        <span className="size-7 rounded-full bg-indigo-600 group-hover:bg-indigo-500 flex items-center justify-center shrink-0 transition-colors">
                          {showAgentVideo ? (
                            <ImageIcon className="size-3.5" />
                          ) : (
                            <Play className="size-3.5 fill-white ml-0.5" />
                          )}
                        </span>
                        <span className="text-xs font-semibold tracking-tight">
                          {showAgentVideo ? "see image" : "see video"}
                        </span>
                      </button>
                    )}
                  </div>

                  <div className="relative rounded-lg overflow-hidden bg-black flex items-center justify-center min-h-80">
                    <span className="absolute top-3 left-3 z-10 rounded-full bg-cyan-500 px-3 py-1 text-[11px] font-semibold text-white shadow-sm">
                      Inec upload
                    </span>
                    {inec_result_image_url ? (
                      <img
                        src={inec_result_image_url}
                        alt={`INEC result sheet for PU ${puCode}`}
                        className="max-h-[78vh] w-full object-contain"
                      />
                    ) : (
                      <p className="text-xs text-neutral-400">No INEC upload yet</p>
                    )}
                  </div>
                </div>
              </div>

              {/* Right: Parties Scores Sidebar */}
              <PreviewPartyScoresSidebar scores={scores} />
            </div>

            {/* Bottom: Agent Submissions Strip */}
            {agents.length > 0 && (
              <div className="bg-muted/20 px-5 py-4 flex flex-wrap gap-3">
                {agents.map((agent) => {
                  const initials = agent.agentName
                    .split(" ")
                    .map((n) => n[0])
                    .join("")
                    .slice(0, 2)
                    .toUpperCase();

                  return (
                    <div
                      key={agent.id}
                      className="inline-flex items-center gap-3 rounded-full border border-border bg-card px-4 py-2 shadow-xs"
                    >
                      {agent.avatarUrl ? (
                        <img
                          src={agent.avatarUrl}
                          alt={agent.agentName}
                          className="size-9 rounded-full object-cover shrink-0"
                        />
                      ) : (
                        <span className="size-9 rounded-full bg-primary/10 text-primary text-xs font-bold flex items-center justify-center shrink-0">
                          {initials}
                        </span>
                      )}

                      <div className="min-w-0 space-y-0.5">
                        {agent.partyLabel && (
                          <p className="text-[10px] text-muted-foreground leading-none">
                            {agent.partyLabel}
                          </p>
                        )}
                        <p className="text-xs font-semibold text-foreground truncate">
                          {agent.agentName}
                        </p>
                        <div className="flex items-center gap-2 text-[10px] text-muted-foreground">
                          {agent.hasImage && (
                            <span className="inline-flex items-center gap-1">
                              <ImageIcon className="size-3" />
                              uploaded image
                            </span>
                          )}
                          {agent.hasVideo && (
                            <span className="inline-flex items-center gap-1">
                              <Video className="size-3" />
                              uploaded video
                            </span>
                          )}
                        </div>
                      </div>

                      {agent.onSelect && (
                        <button
                          type="button"
                          onClick={agent.onSelect}
                          className="inline-flex items-center gap-1 text-[11px] font-semibold text-primary hover:underline ml-2 cursor-pointer"
                        >
                          <span>See here</span>
                          <MoveRight className="size-3" />
                        </button>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
