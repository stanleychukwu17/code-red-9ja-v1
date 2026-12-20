import { AppAvatar } from "@repo/ui/components/avatar";
import { Link } from "@tanstack/react-router";
import { formatPct, type CandidateResultItem, getCandidateDisplayInfo } from "#/components/tiles/candidate-result-tile";

export type HeadToHeadHeroProps = {
  cand1: CandidateResultItem;
  cand2: CandidateResultItem;
  cand1HeadPct: number;
  cand2HeadPct: number;
  diffText: string;
  partyShortName: string;
};

/**
 * HeadToHeadHero Component
 * Visually showcases a head-to-head comparison of the 1st and 2nd place candidates.
 * Features profile avatars, party color tags, dual percentage bars with center difference badge,
 * and total vote tallies.
 */
export function HeadToHeadHero({
  cand1,
  cand2,
  cand1HeadPct,
  cand2HeadPct,
  diffText,
  partyShortName,
}: HeadToHeadHeroProps) {
  const info1 = getCandidateDisplayInfo(cand1, 0);
  const info2 = getCandidateDisplayInfo(cand2, 1);

  return (
    <div className="w-full flex flex-col items-center">
      <div className="w-full flex items-center justify-between gap-4 sm:gap-6">
        {/* Candidate 1 Avatar (Left) */}
        <div className="shrink-0 flex flex-col items-center">
          <AppAvatar
            src={info1.avatar}
            alt={info1.displayName}
            className="size-[148px] md:size-36 border border-border"
          />
        </div>

        {/* Comparison Dual Bar in Center */}
        <div className="flex-1 min-w-0 flex flex-col gap-2">
          {/* Names and Party Labels */}
          <div className="flex items-end justify-between gap-2">
            <div className="text-left min-w-0">
              <h2 className="text-lg md:text-xl font-medium text-c-80 truncate">
                {info1.displayName}
              </h2>
              <span
                className="text-sm md:text-base font-medium"
                style={{ color: info1.color }}
              >
                {info1.partyShort}
              </span>
            </div>

            <div className="text-right min-w-0">
              <h2 className="text-lg md:text-xl font-medium text-c-80 truncate">
                {info2.displayName}
              </h2>
              <span
                className="text-sm md:text-base font-medium"
                style={{ color: info2.color }}
              >
                {info2.partyShort}
              </span>
            </div>
          </div>

          {/* Segmented Dual Bar with Center Diff Marker */}
          <div className="relative w-full h-12 sm:h-16 bg-neutral-100 dark:bg-neutral-800 rounded-sm overflow-visible flex items-stretch">
            {/* Cand 1 Segment */}
            <div
              className="h-full flex items-center justify-start transition-all duration-700 select-none overflow-hidden"
              style={{
                width: `${cand1HeadPct}%`,
                backgroundColor: info1.color,
              }}
            >
              <span className="text-xl sm:text-2xl md:text-3xl font-black text-white px-4">
                {formatPct(cand1HeadPct)}%
              </span>
            </div>

            {/* Center Divider & Difference Text */}
            <div className="absolute bottom-0 left-1/2 -translate-x-1/2 flex flex-col items-center pointer-events-none z-20">
              <span className="whitespace-nowrap text-xs md:text-sm font-medium text-c-80">
                {diffText}
              </span>
              <div className="h-18 w-0.5 bg-c-80" />
            </div>

            {/* Cand 2 Segment */}
            <div
              className="h-full flex items-center justify-end transition-all duration-700 select-none overflow-hidden"
              style={{
                width: `${cand2HeadPct}%`,
                backgroundColor: info2.color,
              }}
            >
              <span className="text-xl sm:text-2xl md:text-3xl font-black text-white px-4">
                {formatPct(cand2HeadPct)}%
              </span>
            </div>
          </div>

          {/* Vote Counts below bar */}
          <div className="flex items-center justify-between text-xs sm:text-sm text-c-80">
            <span>{info1.votes.toLocaleString()} votes</span>
            <span>{info2.votes.toLocaleString()} votes</span>
          </div>
        </div>

        {/* Candidate 2 Avatar (Right) */}
        <div className="shrink-0 flex flex-col items-center">
          <AppAvatar
            src={info2.avatar}
            alt={info2.displayName}
            className="size-[148px] md:size-36 border border-border"
          />
        </div>
      </div>

      {/* "See details" Link */}
      <div className="mt-5 text-center">
        <Link
          to="/$partyShortName/result-figures/candidates"
          params={{ partyShortName }}
          className="text-[14px] font-semibold text-neutral-900 dark:text-neutral-100 underline underline-offset-4 hover:text-neutral-600 dark:hover:text-neutral-300 transition-colors"
        >
          See details
        </Link>
      </div>
    </div>
  );
}
