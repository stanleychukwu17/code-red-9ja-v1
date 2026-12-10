import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { Award, CheckCircle2, Image as ImageIcon, MoveRight, Play, Video, X, XCircle } from "lucide-react";
import { getPollingUnitResultDetails } from "#/lib/server/election-results";

export type PreviewPartyScore = {
  partyShortName: string;
  barColor?: string;
  agentVotes?: number;
  inecVotes?: number;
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
  electionGroupId?: number;
  electionId?: number;
  partyId?: number;
  pollingUnitId?: number;
  scores?: PreviewPartyScore[];
  agents?: PreviewAgentSubmission[];
};

type ResultSheetPreviewDialogProps = {
  data: ResultSheetPreviewData | null;
  onOpenChange: (open: boolean) => void;
};

// Displays side-by-side EC8A sheet images, party score comparisons, and agent submissions in a modal.
export function ResultSheetPreviewDialog({ data, onOpenChange }: ResultSheetPreviewDialogProps) {
  const [inec_result_image_url, setInecResultImageUrl] = useState<string | null>(null);
  const [showAgentVideo, setShowAgentVideo] = useState(false);
  const [selectedAgent, setSelectedAgent] = useState<any>(null);

  const puData = data?.pu_data;
  const inecData = data?.inec_data;

  const pollingUnitId = data?.pollingUnitId ?? puData?.polling_unit_id ?? inecData?.polling_unit_id;
  const pollingUnitResultId = puData?.polling_unit_result_id;
  const electionGroupId = data?.electionGroupId ?? puData?.election_group_id ?? inecData?.election_group_id;
  const electionId = data?.electionId ?? puData?.election_id ?? inecData?.election_id;
  const partyId = data?.partyId ?? puData?.party_id;

  const fetchPUDetails = useServerFn(getPollingUnitResultDetails);
  const { data: puDetailsRes } = useQuery({
    queryKey: ["pu-result-details", electionId, electionGroupId, partyId, pollingUnitId, pollingUnitResultId],
    queryFn: () => fetchPUDetails({
      data: {
        partyId: partyId as number,
        electionId: electionId as number,
        electionGroupId: electionGroupId as number,
        pollingUnitId: pollingUnitId as number,
      },
    }),
    enabled: Boolean(data && electionId && electionGroupId && partyId && pollingUnitId),
    staleTime: 5 * 60 * 1000,
  });

  console.log(puDetailsRes)

  const fetchedInecResult = puDetailsRes?.data?.inec_result;

  // Keep inec_result_image_url in sync whenever data or fetched PU details change
  useEffect(() => {
    const nextInecUrl =
      inecData?.result_sheet_image_url ?? fetchedInecResult?.result_sheet_image_url ?? null;
    setInecResultImageUrl(nextInecUrl || null);
  }, [inecData, fetchedInecResult]);

  const puName = puData?.polling_unit_name ?? inecData?.polling_unit_name ?? "";
  const puCode = puData?.polling_unit_code ?? inecData?.polling_unit_code ?? "";
  const agentImageUrl = selectedAgent
    ? selectedAgent.result_sheet_image_url || undefined
    : puData
      ? (puData.result_sheet_image_url) : undefined;
  const agentVideoUrl = selectedAgent
    ? selectedAgent.result_sheet_video_url || undefined
    : puData?.result_sheet_video_url || undefined;

  const scores = useMemo(() => {
    const baseScores = data?.scores ?? [];
    const fetchedInecScores: any[] = fetchedInecResult?.scores ?? [];
    if (fetchedInecScores.length === 0) return baseScores;

    const inecVoteMap = new Map<string, number>();
    for (const sc of fetchedInecScores) {
      if (sc.party_short_name) {
        inecVoteMap.set(sc.party_short_name.toUpperCase(), sc.vote_count ?? 0);
      }
    }

    return baseScores.map((s) => ({
      ...s,
      inecVotes: s.inecVotes ?? inecVoteMap.get(s.partyShortName.toUpperCase()),
    }));
  }, [data?.scores, fetchedInecResult?.scores]);

  const maxVotes = Math.max(
    ...scores.map((s) => Math.max(s.agentVotes ?? 0, s.inecVotes ?? 0)),
    1,
  );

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
              <aside className="w-90 shrink-0 bg-card p-5 border-l border-border space-y-5">
                <div>
                  <h3 className="text-base font-semibold text-foreground inline-block border-b-2 border-emerald-400 pb-0.5">
                    Parties scores
                  </h3>
                </div>

                {scores.length === 0 ? (
                  <p className="text-xs text-muted-foreground">No party scores extracted yet.</p>
                ) : (
                  <div className="space-y-5">
                    {scores.map((sc, idx) => {
                      const primaryVotes = sc.agentVotes ?? sc.inecVotes ?? 0;
                      const widthPct = Math.max(12, Math.round((primaryVotes / maxVotes) * 100));
                      const badgeColor = sc.barColor || "#10b981";
                      const hasBoth = sc.agentVotes !== undefined && sc.inecVotes !== undefined;
                      const isMatch = hasBoth && sc.agentVotes === sc.inecVotes;

                      return (
                        <div key={sc.partyShortName} className="flex items-start gap-3">
                          <span
                            className="size-10 rounded-full flex items-center justify-center text-[11px] font-bold text-white shrink-0"
                            style={{ backgroundColor: badgeColor }}
                          >
                            {sc.partyShortName}
                          </span>

                          <div className="flex-1 min-w-0 space-y-1.5">
                            {idx === 0 && (
                              <span className="inline-flex items-center gap-1 rounded-md bg-emerald-500 px-2 py-0.5 text-[10px] font-semibold text-white">
                                <Award className="size-3" />
                                Leader
                              </span>
                            )}

                            <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                              <div
                                className="h-full rounded-full"
                                style={{ width: `${widthPct}%`, backgroundColor: badgeColor }}
                              />
                            </div>

                            <div className="flex items-center justify-between gap-2 text-[11px]">
                              {sc.agentVotes !== undefined && (
                                <div className="min-w-0">
                                  <p className="text-[10px] text-muted-foreground">Your agent</p>
                                  <p className="font-semibold text-foreground tabular-nums">
                                    {sc.partyShortName} - {sc.agentVotes}
                                  </p>
                                </div>
                              )}

                              {hasBoth && (
                                <span
                                  className={`inline-flex items-center gap-1 text-[10px] font-semibold shrink-0 ${isMatch ? "text-blue-600" : "text-red-600"
                                    }`}
                                >
                                  {isMatch ? (
                                    <CheckCircle2 className="size-3" />
                                  ) : (
                                    <XCircle className="size-3" />
                                  )}
                                  {isMatch ? "matches" : "mismatch"}
                                </span>
                              )}

                              {sc.inecVotes !== undefined && (
                                <div className="min-w-0 text-right ml-auto">
                                  <p className="text-[10px] text-muted-foreground">Inec upload</p>
                                  <p className="font-semibold text-foreground tabular-nums">
                                    {sc.partyShortName} - {sc.inecVotes}
                                  </p>
                                </div>
                              )}
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </aside>
            </div>

            {/* Bottom: Agent Submissions Strip */}
            {agents.length > 0 && (
              <div className="border-t border-border bg-muted/20 px-5 py-4 flex flex-wrap gap-3">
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
