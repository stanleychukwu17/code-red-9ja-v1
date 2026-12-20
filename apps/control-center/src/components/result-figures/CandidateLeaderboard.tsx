import { HeaderTabs } from "@repo/ui/components/custom/AdminLayouts";
import { useMemo } from "react";
import { type CandidateResultItem, CandidateLeaderboardTile } from "#/components/tiles/candidate-result-tile";

/** Scope tab identifiers for sorting candidate rankings by geopolitical levels */
export type TabType = "general" | "states" | "district" | "fedConst" | "lgas" | "stateConst" | "wards" | "pollingUnits";

type TabDefinition = {
  id: TabType;
  label: string;
};

/** Geopolitical hierarchy tabs available for sorting race standings */
const SCOPE_TABS: TabDefinition[] = [
  { id: "general", label: "General" },
  { id: "states", label: "States" },
  { id: "district", label: "District" },
  { id: "fedConst", label: "Federal C." },
  { id: "lgas", label: "LGAs" },
  { id: "stateConst", label: "State C." },
  { id: "wards", label: "Wards" },
  { id: "pollingUnits", label: "Polling units" },
];

/** Formats vote differential numbers into readable suffixes (e.g. 1.2m, 45.3k) */
export function formatDiff(num: number): string {
  const abs = Math.abs(num);
  if (abs >= 1_000_000) {
    const val = (abs / 1_000_000).toFixed(1);
    return `${val.endsWith(".0") ? val.slice(0, -2) : val}m`;
  }
  if (abs >= 1_000) {
    const val = (abs / 1_000).toFixed(1);
    return `${val.endsWith(".0") ? val.slice(0, -2) : val}k`;
  }
  return abs.toLocaleString();
}

function getTabValue(cand: CandidateResultItem, tab: TabType): number {
  switch (tab) {
    case "states":
      return Number(cand.states_winning_count ?? 0);
    case "district":
      return Number(cand.senatorial_districts_winning_count ?? 0);
    case "fedConst":
      return Number(cand.federal_constituencies_winning_count ?? 0);
    case "lgas":
      return Number(cand.lgas_winning_count ?? 0);
    case "stateConst":
      return Number(cand.state_constituency_winning_count ?? 0);
    case "wards":
      return Number(cand.wards_winning_count ?? 0);
    case "pollingUnits":
      return Number(cand.polling_units_winning_count ?? 0);
    default:
      return Number(cand.vote_count ?? cand.votes ?? 0);
  }
}

function getTabUnitLabel(tab: TabType, count: number): string {
  switch (tab) {
    case "states":
      return count === 1 ? "state" : "states";
    case "district":
      return count === 1 ? "district" : "districts";
    case "fedConst":
    case "stateConst":
      return count === 1 ? "constituency" : "constituencies";
    case "lgas":
      return count === 1 ? "LGA" : "LGAs";
    case "wards":
      return count === 1 ? "ward" : "wards";
    case "pollingUnits":
      return count === 1 ? "polling unit" : "polling units";
    default:
      return count === 1 ? "vote" : "votes";
  }
}

function getTabShareTitle(tab: TabType): string {
  switch (tab) {
    case "states":
      return "State Share";
    case "district":
      return "District Share";
    case "fedConst":
      return "Federal C. Share";
    case "lgas":
      return "LGA Share";
    case "stateConst":
      return "State C. Share";
    case "wards":
      return "Ward Share";
    case "pollingUnits":
      return "PU Share";
    default:
      return "Vote Share";
  }
}

export type CandidateLeaderboardProps = {
  candidates: CandidateResultItem[];
  activeTab: TabType;
  setActiveTab: (tab: TabType) => void;
};

/**
 * CandidateLeaderboard Component
 * Renders the full candidate leaderboard table ordered by the selected scope metric (e.g. states won or overall votes).
 * Displays candidate party avatar/badge, vote/unit share percentage, and margin lead ahead of the next competitor.
 */
export function CandidateLeaderboard({ candidates, activeTab, setActiveTab }: CandidateLeaderboardProps) {
  const sortedCandidates = useMemo(() => {
    return [...candidates].sort((a, b) => {
      const valA = getTabValue(a, activeTab);
      const valB = getTabValue(b, activeTab);
      if (valB !== valA) return valB - valA;
      return (
        Number(b.vote_count ?? b.votes ?? 0) -
        Number(a.vote_count ?? a.votes ?? 0)
      );
    });
  }, [candidates, activeTab]);

  const totalTabMetric = useMemo(() => {
    if (activeTab === "general") {
      return candidates.reduce(
        (sum, c) => sum + (Number(c.vote_count ?? c.votes) || 0),
        0,
      );
    }
    return candidates.reduce((sum, c) => sum + getTabValue(c, activeTab), 0);
  }, [candidates, activeTab]);

  const getLeadingMetric = (cand: CandidateResultItem, index: number) => {
    const nextCand = sortedCandidates[index + 1];
    const val = getTabValue(cand, activeTab);
    const nextVal = nextCand ? getTabValue(nextCand, activeTab) : 0;
    const diff = val - nextVal;

    if (activeTab === "general") {
      return {
        primary: `${val.toLocaleString()} votes`,
        secondary:
          nextCand && diff >= 0 ? `${formatDiff(diff)} ahead` : undefined,
      };
    }

    const unitLabel = getTabUnitLabel(activeTab, val);
    return {
      primary: `${val.toLocaleString()} ${unitLabel}`,
      secondary:
        nextCand && diff >= 0 ? `${diff.toLocaleString()} ahead` : undefined,
    };
  };

  const getSharePercentage = (cand: CandidateResultItem) => {
    const val = getTabValue(cand, activeTab);
    if (activeTab === "general") {
      // Prefer backend-computed vote_share (calculated across all parties, not just the top 10)
      if (cand.vote_share !== undefined && cand.vote_share !== null) {
        return Number(cand.vote_share);
      }
      return totalTabMetric > 0
        ? (val / totalTabMetric) * 100
        : Number(cand.percentage ?? 0);
    }
    return totalTabMetric > 0 ? (val / totalTabMetric) * 100 : 0;
  };

  const shareTitle = getTabShareTitle(activeTab);

  return (
    <div className="w-full flex flex-col items-center">
      {/* Scope Filter Tabs using HeaderTabs */}
      <div className="w-full flex justify-center mt-12 mb-6">
        <HeaderTabs
          activeTab={activeTab}
          tabs={SCOPE_TABS.map((tab) => ({
            id: tab.id,
            label: tab.label,
            onClick: () => setActiveTab(tab.id),
          }))}
          activeTabClassName="bg-[#222] text-white shadow-sm"
          containerClassName="h-10"
        />
      </div>

      {/* Leaderboard Table */}
      <div className="w-full max-w-3xl border-t border-border">
        {/* Table Header */}
        <div className="flex items-center justify-between px-4 py-3 border-b border-border text-sm text-c-80">
          <span className="w-1/2 sm:w-2/5">Candidate</span>
          <span className="w-1/4 text-center">{shareTitle}</span>
          <span className="w-1/4 sm:w-1/3 text-right">Leading</span>
        </div>

        {/* Candidate Tiles */}
        <div>
          {sortedCandidates.map((cand, idx) => (
            <CandidateLeaderboardTile
              key={`${cand.party_short_name || cand.party?.short_name || idx}-${idx}`}
              data={cand}
              index={idx}
              sharePercentage={getSharePercentage(cand)}
              leadingMetric={getLeadingMetric(cand, idx)}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
