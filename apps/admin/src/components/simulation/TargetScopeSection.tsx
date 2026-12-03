import { useEffect, useState, type Dispatch, type SetStateAction } from "react";
import { useMutation } from "@tanstack/react-query";
import {
  useElectionGroups,
  useNigeriaStates,
  useParties,
} from "#/hooks";
import { seedApprovedPartyAgents } from "#/lib/server/simulation";
import { UserPlus } from "lucide-react";
import { toast } from "sonner";

// 2 states from each of Nigeria's 6 geopolitical zones (12 states total)
export const TWO_PER_ZONE_STATE_IDS = [
  25, 31, // South West: Lagos, Oyo
  14, 4, // South East: Enugu, Anambra
  33, 10, // South South: Rivers, Delta
  20, 19, // North West: Kano, Kaduna
  8, 2, // North East: BorNo, AdamAwa
  15, 7, // North Central: FCT, Benue
];

type TargetScopeSectionProps = {
  electionGroupId: number;
  setElectionGroupId: (id: number) => void;
  partyId: number;
  setPartyId: (id: number) => void;
  selectedStateIds: number[];
  setSelectedStateIds: Dispatch<SetStateAction<number[]>>;
  maxPerState: number;
  setMaxPerState: (val: number) => void;
  includeAgents: boolean;
  setIncludeAgents: (val: boolean) => void;
  includeSupervisors: boolean;
  setIncludeSupervisors: (val: boolean) => void;
};

/**
 * Simulation target scope configuration (election group, party, states, roles).
 */
export function TargetScopeSection({
  electionGroupId,
  setElectionGroupId,
  partyId,
  setPartyId,
  selectedStateIds,
  setSelectedStateIds,
  maxPerState,
  setMaxPerState,
  includeAgents,
  setIncludeAgents,
  includeSupervisors,
  setIncludeSupervisors,
}: TargetScopeSectionProps) {
  // When true, skip PUs (and wards/LGAs) that already have agents/supervisors for the selected party
  const [onlyUnassignedPUs, setOnlyUnassignedPUs] = useState<boolean>(false);

  // Seed approved polling unit agents directly for the selected party & states
  const seedAgentsMutation = useMutation({
    mutationFn: async () => {
      const res = await seedApprovedPartyAgents({
        data: {
          party_id: partyId,
          state_ids: selectedStateIds.length > 0 ? selectedStateIds : undefined,
          count: maxPerState > 0 ? maxPerState : 300,
          election_group_id: electionGroupId > 0 ? electionGroupId : undefined,
          only_unassigned_pus: onlyUnassignedPUs,
        },
      });
      if (!res?.success || !res.data) {
        throw new Error(res?.message || "Failed to seed approved agents");
      }
      return res.data;
    },
    onSuccess: (data) => {
      toast.success(
        `Seeded ${data.agents_assigned.toLocaleString()} PU agents & ${data.supervisors_assigned.toLocaleString()} supervisors across ${data.state_ids.length} state(s)`,
      );
    },
    onError: (err: any) => {
      toast.error(err?.message || "Failed to seed approved agents");
    },
  });

  // Fetch Election Groups (shared admin cache)
  const { data: electionGroups = [] } = useElectionGroups();

  // Auto-select first election group once loaded
  useEffect(() => {
    if (electionGroupId === 0 && electionGroups.length > 0) {
      setElectionGroupId(electionGroups[0]!.id);
    }
  }, [electionGroupId, electionGroups, setElectionGroupId]);

  // Fetch Parties & Nigerian States (countryId 161) from shared admin caches
  const { data: parties = [] } = useParties();
  const { data: states = [] } = useNigeriaStates();

  // Auto-select first party once loaded
  useEffect(() => {
    if (partyId === 0 && parties.length > 0) {
      setPartyId(parties[0]!.id);
    }
  }, [partyId, parties, setPartyId]);

  // Toggle a state ID in the multi-select state filter
  const toggleState = (id: number) => {
    setSelectedStateIds((prev) =>
      prev.includes(id) ? prev.filter((s) => s !== id) : [...prev, id],
    );
  };

  return (
    <div className="rounded-xl border border-c-15 bg-white p-6 space-y-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-[16px] font-semibold text-c-100">
            1. Target Scope & Live DB Coverage
          </h2>
          <p className="text-[13px] text-c-50 mt-0.5">
            Runs strictly against existing assigned Polling Agents &
            Ward/LGA/State Supervisors, attaching media from synced{" "}
            <code className="text-c-80">asset_folders</code> IDs.
          </p>
        </div>
      </div>

      {/* Scope Controls: Election Group, Party, Max PUs/State */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        {/* Election Group selector (0 = none selected) */}
        <div>
          <label className="block text-[13px] font-medium text-c-80 mb-1.5">
            Election Group
          </label>
          <select
            value={electionGroupId}
            onChange={(e) => setElectionGroupId(Number(e.target.value))}
            className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[14px] text-c-100"
          >
            <option value={0}>Select election group...</option>
            {electionGroups.map((eg) => (
              <option key={eg.id} value={eg.id}>
                {eg.name} (#{eg.id})
              </option>
            ))}
          </select>
        </div>

        {/* Party Scope selector (0 = all parties) */}
        <div>
          <label className="block text-[13px] font-medium text-c-80 mb-1.5">
            Party Scope
          </label>
          <select
            value={partyId}
            onChange={(e) => setPartyId(Number(e.target.value))}
            className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[14px] text-c-100"
          >
            <option value={0}>Select party...</option>
            {parties.map((p) => (
              <option key={p.id} value={p.id}>
                {p.short_name} — {p.name}
              </option>
            ))}
          </select>
        </div>

        {/* Max PUs per State cap (0 = uncapped) */}
        <div>
          <label className="block text-[13px] font-medium text-c-80 mb-1.5">
            Max PUs per State (0 = All)
          </label>
          <input
            type="number"
            min={0}
            value={maxPerState}
            onChange={(e) =>
              setMaxPerState(Math.max(0, Number(e.target.value) || 0))
            }
            className="w-full rounded-lg border border-c-20 bg-white px-3 py-2 text-[14px] text-c-100"
          />
        </div>
      </div>

      {/* Role Toggles */}
      <div className="flex flex-wrap items-center gap-6 pt-1">
        <label className="inline-flex items-center gap-2 text-[13px] font-medium text-c-80 cursor-pointer">
          <input
            type="checkbox"
            checked={includeAgents}
            onChange={(e) => setIncludeAgents(e.target.checked)}
            className="size-4 rounded border-c-20"
          />
          <span>Include Polling Unit Agents</span>
        </label>
        <label className="inline-flex items-center gap-2 text-[13px] font-medium text-c-80 cursor-pointer">
          <input
            type="checkbox"
            checked={includeSupervisors}
            onChange={(e) => setIncludeSupervisors(e.target.checked)}
            className="size-4 rounded border-c-20"
          />
          <span>Include Ward / LGA / State Supervisors</span>
        </label>
      </div>

      {/* State Multi-select & Presets */}
      <div className="space-y-2.5 pt-2 border-t border-c-15">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="text-[13px] font-medium text-c-80">
            States Filter{" "}
            <span className="text-c-50 font-normal">
              ({selectedStateIds.length === 0 ? "All 36 States + FCT" : `${selectedStateIds.length} selected`})
            </span>
          </span>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => setSelectedStateIds(TWO_PER_ZONE_STATE_IDS)}
              className="rounded-lg border border-c-20 bg-c-5 px-3 py-1.5 text-[12px] font-medium text-c-90 hover:bg-c-10 cursor-pointer"
            >
              12-State Showcase (2 per Zone)
            </button>
            <button
              type="button"
              onClick={() => setSelectedStateIds([])}
              className="rounded-lg border border-c-20 bg-white px-3 py-1.5 text-[12px] font-medium text-c-80 hover:bg-c-5 cursor-pointer"
            >
              All 36 States + FCT
            </button>
            {selectedStateIds.length > 0 && (
              <button
                type="button"
                onClick={() => setSelectedStateIds([])}
                className="rounded-lg px-2.5 py-1.5 text-[12px] text-c-50 hover:text-c-90 cursor-pointer"
              >
                Clear Filter
              </button>
            )}
          </div>
        </div>

        <div className="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto p-2 rounded-lg border border-c-15 bg-c-5/40">
          {states.map((st) => {
            const selected = selectedStateIds.includes(st.id);
            return (
              <button
                key={st.id}
                type="button"
                onClick={() => toggleState(st.id)}
                className={`rounded-md px-2.5 py-1 text-[12px] font-medium transition cursor-pointer ${selected
                  ? "bg-c-100 text-white"
                  : "bg-white border border-c-15 text-c-70 hover:bg-c-10"
                  }`}
              >
                {st.name}
              </button>
            );
          })}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div className="flex flex-wrap items-center gap-4">
            <span className="text-[12px] text-c-50">
              {partyId <= 0
                ? "Select a specific Party Scope above to seed approved agents."
                : selectedStateIds.length === 0
                  ? "Select at least one state above to seed approved agents."
                  : `Will seed up to ${maxPerState > 0 ? maxPerState : 300} approved agents per state (${selectedStateIds.length} selected).`}
            </span>
            <label className="inline-flex items-center gap-1.5 text-[12px] font-medium text-c-80 cursor-pointer">
              <input
                type="checkbox"
                checked={onlyUnassignedPUs}
                onChange={(e) => setOnlyUnassignedPUs(e.target.checked)}
                className="size-3.5 rounded border-c-20"
              />
              <span>Only PUs without agents</span>
            </label>
          </div>
          <button
            type="button"
            disabled={
              seedAgentsMutation.isPending ||
              partyId <= 0 ||
              electionGroupId <= 0 ||
              selectedStateIds.length === 0
            }
            onClick={() => seedAgentsMutation.mutate()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-c-20 bg-white px-3 py-1.5 text-[12px] font-medium text-c-90 hover:bg-c-5 disabled:opacity-50 cursor-pointer"
          >
            <UserPlus className="size-3.5" />
            <span>
              {seedAgentsMutation.isPending
                ? "Seeding Agents..."
                : "Seed Approved Agents"}
            </span>
          </button>
        </div>
      </div>
    </div>
  );
}
