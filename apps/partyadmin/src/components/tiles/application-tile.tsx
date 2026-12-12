/**
 * @file Application Row Tile & Table Header Components
 * @description Provides list row items for reviewing agent applications.
 * Displays applicant avatar, full name, target election, role badge (Polling Agent, Ward Supervisor, etc.),
 * assigned station, and direct decision action buttons (inline quick accept/reject or full modal review).
 */

import { useState, type MouseEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Ellipsis, Check, X } from "lucide-react";
import { Button } from "@repo/ui/components/button";
import { TileHeader, TileLeft, TileRight, TileRow } from "@repo/ui/components/tiles";
import { cn } from "@repo/ui/lib/utils";
import { PartyApplicationDialog } from "#/components/dialogs/party-application-dialog";
import { approveApplication, rejectApplication } from "#/lib/server/applications";
import { toast } from "sonner";

export type ApplicationType = {
  // Database fields
  id?: number;
  user_id?: number;
  party_id?: number;
  election_group_id?: number;
  status?: string;
  rejected_reason?: string | null;
  created_at?: string;
  updated_at?: string;
  first_name?: string;
  last_name?: string;
  full_name?: string;
  phone?: string | null;
  username?: string;
  avatar?: string | null;
  current_country?: number;
  current_state?: number;
  current_lga?: number;
  current_ward?: number;
  current_city?: number | null;
  election_group_name?: string;
  election_date?: string;
  party_name?: string;
  party_short_name?: string;
  state_name?: string;
  lga_name?: string;
  city_name?: string | null;
  polling_unit_id?: number | null;
  polling_unit_name?: string | null;
  polling_unit_code?: string | null;
  agents_count?: number;
  party_logo?: string;
  whatsapp_phone?: string | null;
  data_phone?: string | null;
  educational_status?: string | null;
  highest_degree?: string | null;
  graduation_year?: string | null;
  school_name?: string | null;
  religion?: string | null;
  marital_status?: string | null;
  ward_name?: string;
  address?: string | null;
  role?: string;
  app_state_id?: number | null;
  app_lga_id?: number | null;
  app_ward_id?: number | null;

  // Mock / UI fields
  name?: string;
  avatar_url?: string;
  election?: string;
  residence?: string;
  appliedOn?: string;
  decisionLabel?: string;
  decisionVariant?: "accept" | "reject" | "pending";
  stateId?: number;
  lgaId?: number;
};

/**
 * ApplicationTableHeader Component
 * Renders the table column labels for applications: User, Election, Role, Assignment/PU, Agents Count, Make Decision.
 */
export function ApplicationTableHeader() {
  return (
    <TileHeader>
      <TileLeft className="w-48 sm:w-60 min-w-0 shrink-0">
        <p className="truncate text-[16px]">User</p>
      </TileLeft>

      <TileRight>
        <p className="text-c-50 text-[14px] w-45 hidden lg:block">
          Election
        </p>
        <p className="text-c-50 text-[14px] w-35 hidden md:block">
          Role
        </p>
        <p className="text-c-50 text-[14px] w-40 hidden md:block">
          Assignment / PU
        </p>
        <p className="text-c-50 text-[14px] w-25 hidden xl:block">
          Agents Count
        </p>
        <p className="text-c-50 text-[14px] w-35">Make decision</p>
      </TileRight>
    </TileHeader>
  );
}

/**
 * Returns color styling and readable label for each supervisor/agent role.
 */
export const getRoleBadge = (role?: string) => {
  switch (role) {
    case "state_election_supervisor":
      return {
        label: "State Supervisor",
        className: "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400 dark:border-emerald-800",
      };
    case "lga_election_supervisor":
      return {
        label: "LGA Supervisor",
        className: "bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-400 dark:border-amber-800",
      };
    case "ward_election_supervisor":
      return {
        label: "Ward Supervisor",
        className: "bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-950/40 dark:text-purple-400 dark:border-purple-800",
      };
    default:
      return {
        label: "Polling Agent",
        className: "bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/40 dark:text-blue-400 dark:border-blue-800",
      };
  }
};

/**
 * Normalizes and extracts display data and details payload from an application.
 */
export function extractApplicationTileData(data: ApplicationType) {
  const name = (data.name || data.full_name)!;
  const avatar = data.avatar_url || data.avatar || "";
  const election = data.election || data.election_group_name;

  const stateName = data.state_name || "";
  const lgaName = data.lga_name || "";
  const cityName = data.city_name || "";
  const lgaVal = data.current_lga;
  const wardName = data.ward_name || "";

  let formattedResidence = "";
  if (stateName) formattedResidence += stateName;
  if (lgaName) formattedResidence += formattedResidence ? `, ${lgaName}` : lgaName;
  if (cityName) formattedResidence += formattedResidence ? `, ${cityName}` : cityName;

  if (!formattedResidence) {
    formattedResidence = `State: ${data.current_state || ""}, LGA: ${lgaVal || ""}`;
  }

  const residence = data.residence || formattedResidence;
  const pollingUnitName = data.polling_unit_name || "Not Specified";
  const agentsCount = data.agents_count ?? 0;

  const partyLogo = data.party_logo || "";
  const partyShortName = data.party_short_name || "";

  const phone = data.phone || "";

  let decisionLabel = data.decisionLabel || "Accept";
  if (!data.decisionLabel && data.status) {
    if (data.status === "accepted") {
      decisionLabel = "Approved";
    } else if (data.status === "rejected") {
      decisionLabel = "Rejected";
    }
  }

  const decisionVariant =
    data.decisionVariant ||
    (data.status === "pending"
      ? "pending"
      : data.status === "accepted"
        ? "accept"
        : "reject");

  const roleType = data.role || "polling_agent";
  const isSupervisor = roleType !== "polling_agent";

  let assignmentLocation = pollingUnitName;
  if (isSupervisor) {
    if (roleType === "ward_election_supervisor") {
      assignmentLocation = wardName ? `${wardName} Ward` : lgaName ? `${lgaName} LGA` : stateName || "Ward Supervisor";
    } else if (roleType === "lga_election_supervisor") {
      assignmentLocation = lgaName ? `${lgaName} LGA` : stateName || "LGA Supervisor";
    } else if (roleType === "state_election_supervisor") {
      assignmentLocation = stateName ? `${stateName} State` : "State Supervisor";
    }
  }

  const roleBadge = getRoleBadge(roleType);

  const applicationDetails = {
    id: data.id,
    userId: data.user_id,
    status: data.status,
    role: roleType,
    name,
    username: data.username,
    avatar,
    location: residence,
    election,
    phone: phone || undefined,
    callingPhone: phone || undefined,
    whatsappPhone: data.whatsapp_phone || undefined,
    dataPhone: data.data_phone || undefined,
    schoolName: data.school_name || undefined,
    degree: data.highest_degree || undefined,
    graduationYear: data.graduation_year || undefined,
    educationalStatus: data.educational_status || undefined,
    address: data.address || undefined,
    stateName: stateName || undefined,
    lgaName: lgaName || undefined,
    wardName: wardName || undefined,
    pollingUnitName: pollingUnitName || undefined,
    wardId: data.app_ward_id || data.current_ward || undefined,
    pollingUnitId: data.polling_unit_id || undefined,
    electionGroupId: data.election_group_id || undefined,
    partyId: data.party_id || undefined,
    stateId: data.app_state_id || data.current_state || data.stateId,
    lgaId: data.app_lga_id || data.current_lga || data.lgaId || undefined,
    partyLogo,
    partyShortName,
  };

  return {
    name,
    avatar,
    election,
    assignmentLocation,
    isSupervisor,
    agentsCount,
    decisionLabel,
    decisionVariant,
    roleBadge,
    applicationDetails,
  };
}

export type ApplicationTableTileProps = {
  data: ApplicationType;
  refetch?: () => void;
};

/**
 * ApplicationTableTile Component
 * List row component representing an individual application.
 * Supports quick-action inline buttons (Accept/Reject) as well as clicking to open the detailed review modal.
 */
export function ApplicationTableTile({ data, refetch }: ApplicationTableTileProps) {
  const queryClient = useQueryClient();
  const [isDialogOpen, setIsDialogOpen] = useState(false);

  // Mutation to approve application and invalidate cached list
  const approveMutation = useMutation({
    mutationFn: (variables: {
      id: number;
      pollingUnitID?: number;
      roleType?: string;
      stateId?: number;
      lgaId?: number;
      wardId?: number;
    }) => approveApplication({ data: variables }),
    onSuccess: (res) => {
      if (res && res.success) {
        queryClient.invalidateQueries({ queryKey: ["applications"] });
        if (refetch) refetch();
      } else {
        throw new Error(res?.message || "Failed to approve application");
      }
    },
  });

  // Mutation to reject application with an optional reason and refresh data
  const rejectMutation = useMutation({
    mutationFn: (variables: { id: number; reason?: string }) => rejectApplication({ data: variables }),
    onSuccess: (res) => {
      if (res && res.success) {
        queryClient.invalidateQueries({ queryKey: ["applications"] });
        if (refetch) refetch();
      } else {
        throw new Error(res?.message || "Failed to reject application");
      }
    },
  });

  // Extract display values (names, badges, election info, status) from raw application data
  const {
    name,
    avatar,
    election,
    assignmentLocation,
    isSupervisor,
    agentsCount,
    decisionLabel,
    decisionVariant,
    roleBadge,
    applicationDetails,
  } = extractApplicationTileData(data);

  // Open the full application details dialog modal
  const handleOpenDialog = () => {
    setIsDialogOpen(true);
  };

  // Quick action: Approve application directly from the tile
  const handleTileAccept = async (e: MouseEvent) => {
    e.stopPropagation(); // Prevent opening the details modal when clicking approve
    if (data.id === undefined) {
      toast.error("Application ID is missing");
      return;
    }

    const pollingUnitID = data.polling_unit_id || undefined;

    // Polling unit must be assigned before approving; open modal to pick one if missing
    if (!pollingUnitID) {
      handleOpenDialog();
      return;
    }

    const stateId = data.app_state_id || data.stateId || data.current_state || undefined;
    const lgaId = data.app_lga_id || data.lgaId || data.current_lga || undefined;
    const wardId = data.app_ward_id || data.current_ward || undefined;

    try {
      await approveMutation.mutateAsync({
        id: data.id,
        pollingUnitID,
        roleType: data.role || "polling_agent",
        stateId,
        lgaId,
        wardId,
      });
      toast.success("Application approved successfully!");
    } catch (err: any) {
      toast.error(err.message || "Failed to approve application");
    }
  };

  // Quick action: Reject application directly from the tile
  const handleTileReject = async (e: MouseEvent) => {
    e.stopPropagation(); // Prevent opening the details modal when clicking reject
    if (data.id === undefined) {
      toast.error("Application ID is missing");
      return;
    }
    try {
      await rejectMutation.mutateAsync({ id: data.id });
      toast.success("Application rejected");
    } catch (err: any) {
      toast.error(err.message || "Failed to reject application");
    }
  };

  return (
    <TileRow onClick={handleOpenDialog}>
      <TileLeft className="w-48 sm:w-60 min-w-0 shrink-0">
        <div className="flex items-center gap-4 w-full min-w-0">
          <img
            src={avatar}
            alt={name}
            className="size-9 rounded-full object-cover shrink-0"
          />
          <p className="truncate min-w-0 flex-1 text-[16px] text-[#222]">{name}</p>
        </div>
      </TileLeft>

      <TileRight className="flex justify-between">
        <div className="w-45 truncate hidden lg:block text-[#313131]">
          <p className="w-35 truncate">{election}</p>
        </div>
        <div className="w-35 hidden md:flex items-center">
          <span
            className={cn(
              "px-2.5 py-0.5 text-xs font-semibold rounded-full border",
              roleBadge.className,
            )}
          >
            {roleBadge.label}
          </span>
        </div>
        <p
          className="w-40 truncate hidden md:block text-[#313131]"
          title={assignmentLocation}
        >
          {assignmentLocation}
        </p>
        <p className="w-25 hidden xl:block text-[#313131]">
          {isSupervisor ? "—" : agentsCount}
        </p>
        <div
          className="w-35 flex gap-2"
          onClick={(e) => e.stopPropagation()}
        >
          {decisionVariant === "pending" ? (
            <>
              <Button
                onClick={handleTileAccept}
                disabled={approveMutation.isPending || rejectMutation.isPending}
                className="rounded-full bg-[#10dd84] hover:bg-[#08cf79] text-c-80 p-0 size-8 border-none"
              >
                <Check className="size-4 stroke-3" />
              </Button>
              <Button
                onClick={handleTileReject}
                disabled={approveMutation.isPending || rejectMutation.isPending}
                className="rounded-full bg-[#ececec] hover:bg-[#e6e6e6] text-c-80 p-0 size-8 border-none"
              >
                <X className="size-4 stroke-3" />
              </Button>
            </>
          ) : (
            <DecisionPill
              variant={decisionVariant}
              className="w-full max-w-35"
              disabled={true}
            >
              {decisionLabel}
            </DecisionPill>
          )}
        </div>
      </TileRight>

      {isDialogOpen && (
        <PartyApplicationDialog
          open={isDialogOpen}
          onClose={() => {
            setIsDialogOpen(false);
            if (refetch) refetch();
          }}
          application={applicationDetails as any}
        />
      )}
    </TileRow>
  );
}

type DecisionPillProps = {
  children: string;
  variant: "accept" | "reject" | "pending";
  className?: string;
  onClick?: (e: MouseEvent) => void;
  disabled?: boolean;
};

function DecisionPill({ children, variant, className, onClick, disabled }: DecisionPillProps) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      className={cn(
        "h-8 rounded-10 px-3 text-[14px] font-semibold transition truncate text-center cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed",
        variant === "accept" && "bg-[#10dd84] text-[#083b25] hover:bg-[#08cf79]",
        variant === "reject" && "bg-[#ececec] text-[#5e6a64] hover:bg-[#e6e6e6]",
        variant === "pending" && "bg-[#ececec] text-[#5e6a64] hover:bg-[#e6e6e6]",
        className,
      )}
    >
      {children}
    </button>
  );
}
