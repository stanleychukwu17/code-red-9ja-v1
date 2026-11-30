import { Link } from "@tanstack/react-router";
import { APP_URL } from "#/lib/config";

type ActivePartyPillProps = {
  party?: {
    logo?: string | null;
    short_name?: string | null;
  } | null;
  partyShortName: string;
  isAdminOrSuperAdmin?: boolean;
};

/**
 * Compact header pill showing the active party's logo/badge, short name,
 * and a quick switch link for admin users.
 */
export function ActivePartyPill({
  party,
  partyShortName,
  isAdminOrSuperAdmin,
}: ActivePartyPillProps) {
  return (
    <div className="flex items-center gap-2 px-2.5 py-1 rounded-xl bg-sidebar-softer">
      {party?.logo ? (
        <img
          src={party.logo}
          alt={party.short_name ?? partyShortName}
          className="size-5 rounded-full object-cover"
        />
      ) : (
        <span className="size-5 rounded-full bg-primary/20 text-primary text-[10px] font-bold flex items-center justify-center uppercase">
          {partyShortName.slice(0, 2)}
        </span>
      )}
      <span className="text-xs font-bold text-foreground uppercase tracking-wider">
        {partyShortName}
      </span>
      {isAdminOrSuperAdmin && (
        <Link
          to={APP_URL.parties}
          className="text-[10px] text-muted-foreground hover:text-primary transition-colors ml-1 underline decoration-dotted"
        >
          Change
        </Link>
      )}
    </div>
  );
}
