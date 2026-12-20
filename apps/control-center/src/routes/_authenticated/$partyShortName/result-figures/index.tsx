/**
 * @file Result Figures Overview Page
 * @description High-level electoral race dashboard for Nigeria. Displays:
 * 1. Head-to-head visual comparison between the top 2 candidates (segmented dual progress bar & vote margin).
 * 2. Multi-tier scope leaderboard breakdown (total votes, states won, senatorial districts, federal constituencies,
 *    LGAs, state constituencies, wards, and polling units).
 */

import { HeaderTabs } from "@repo/ui/components/custom/AdminLayouts";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { useMemo, useState } from "react";
import { CandidateLeaderboard, formatDiff, type TabType } from "#/components/result-figures/CandidateLeaderboard";
import { HeadToHeadHero } from "#/components/result-figures/HeadToHeadHero";
import { type CandidateResultItem } from "#/components/tiles/candidate-result-tile";
import { useElection } from "#/hooks/useElection";
import { useElectionGroup } from "#/hooks/useElectionGroup";
import { useOperationalFilters } from "#/hooks/useOperationalFilters";
import { useUserParty } from "#/hooks/useUserParty";
import { QUERY_KEYS, RESULTS_STALE_TIME_MS } from "#/lib/config";
import { getResultFiguresOverview } from "#/lib/server/election-results";
import { ensureQuerySuccess } from "#/lib/shared/query-utils";
import { getPageHeader } from "#/lib/shared/meta";

export const Route = createFileRoute("/_authenticated/$partyShortName/result-figures/")({
  head: () => getPageHeader({ title: "Result Figures - Overview" }),
  component: ResultFiguresOverviewPage,
});

/**
 * ResultFiguresOverviewPage Component
 * Main page container managing server query state for election results
 * and top-level head-to-head calculations.
 */
function ResultFiguresOverviewPage() {
  const { partyShortName } = Route.useParams();
  const { party } = useUserParty();
  const { selectedGroup } = useElectionGroup();
  const { selectedElection } = useElection();
  const { stateId, senatorialDistrictId, federalConstituencyId, stateConstituencyId, lgaId, wardId } = useOperationalFilters();
  const [activeTab, setActiveTab] = useState<TabType>("general");
  const [source, setSource] = useState<"agents" | "inec">("agents");

  const fetchOverview = useServerFn(getResultFiguresOverview);

  const queryFilters = {
    partyId: party?.id,
    electionGroupId: selectedGroup?.id,
    electionId: selectedElection?.id,
    source,
    stateId,
    senatorialDistrictId,
    federalConstituencyId,
    stateConstituencyId,
    lgaId,
    wardId,
  };

  // Fetch pre-aggregated rollup overview (per-party votes and won-unit counts across all 7 tiers)
  const { data, isLoading } = useQuery({
    queryKey: [...QUERY_KEYS.resultFigures.overview, queryFilters],
    queryFn: async () => ensureQuerySuccess(
      await fetchOverview({
        data: {
          ...queryFilters,
          partyId: party?.id as number,
          electionId: selectedElection?.id as number,
        },
      }),
      "Failed to load result figures overview",
    ),
    enabled: Boolean(party?.id && selectedGroup?.id && selectedElection?.id),
    staleTime: RESULTS_STALE_TIME_MS,
  });

  const rawList: CandidateResultItem[] = data?.data?.candidate_results ?? [];

  const candidates: CandidateResultItem[] = useMemo(() => {
    return [...rawList].sort((a, b) =>
      Number(b.vote_count ?? b.votes ?? 0) - Number(a.vote_count ?? a.votes ?? 0),
    );
  }, [rawList]);

  // Top 2 candidates for the comparison hero
  const cand1 = candidates[0];
  const cand2 = candidates[1];

  const { cand1HeadPct, cand2HeadPct, diffText } = useMemo(() => {
    if (!cand1 || !cand2) {
      return { cand1HeadPct: 50, cand2HeadPct: 50, diffText: "0 diff" };
    }
    const v1 = Number(cand1.vote_count ?? cand1.votes ?? 0);
    const v2 = Number(cand2.vote_count ?? cand2.votes ?? 0);
    const sumVotes = v1 + v2;
    const p1 =
      sumVotes > 0 ? parseFloat(((v1 / sumVotes) * 100).toFixed(1)) : 50;
    const p2 = parseFloat((100 - p1).toFixed(1));
    const diff = Math.abs(v1 - v2);
    return {
      cand1HeadPct: p1,
      cand2HeadPct: p2,
      diffText: `${formatDiff(diff)} diff`,
    };
  }, [cand1, cand2]);

  const electionTitle = selectedElection?.name?.toUpperCase() || "ELECTION";

  return (
    <div className="w-full max-w-5xl mx-auto px-4 sm:px-6 py-4 flex flex-col items-center">
      {/* Agents / INEC rollup source switch */}
      <div className="mb-4">
        <HeaderTabs
          activeTab={source}
          tabs={[
            { id: "agents", label: "Agents", onClick: () => setSource("agents") },
            { id: "inec", label: "INEC", onClick: () => setSource("inec") },
          ]}
          activeTabClassName="bg-[#222] text-white shadow-sm"
          containerClassName="h-9"
        />
      </div>

      {isLoading ? (
        <div className="py-24 text-center text-c-50 text-[15px]">
          Loading election race data...
        </div>
      ) : !selectedElection?.id ? (
        <div className="py-24 text-center text-c-50 text-[15px]">
          Please select an active election to view the race.
        </div>
      ) : candidates.length === 0 ? (
        <div className="py-24 text-center text-c-50 text-[15px]">
          No candidate results reported for this election yet.
        </div>
      ) : (
        <div className="w-full space-y-12 py-12">
          <h1 className="text-2xl md:text-[32px] font-bold text-center uppercase text-c-90">
            {electionTitle}
          </h1>

          {/* Top 2 Head-to-Head Hero Comparison */}
          {cand1 && cand2 && (
            <HeadToHeadHero
              cand1={cand1}
              cand2={cand2}
              cand1HeadPct={cand1HeadPct}
              cand2HeadPct={cand2HeadPct}
              diffText={diffText}
              partyShortName={partyShortName}
            />
          )}

          {/* Scope Filter Tabs & Leaderboard Table */}
          <CandidateLeaderboard
            candidates={candidates}
            activeTab={activeTab}
            setActiveTab={setActiveTab}
          />
        </div>
      )}
    </div>
  );
}
