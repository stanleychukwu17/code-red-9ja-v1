import type { FeedUpdateItem } from "./FeedHighlightsColumn";

type Participant = {
  userId: number;
  name: string;
  avatarUrl: string;
  location: string;
  count: number;
};

type FeedParticipantsSidebarProps = {
  updates: FeedUpdateItem[];
  selectedUserId?: number;
  onSelectUser: (userId?: number) => void;
};

function groupParticipants(updates: FeedUpdateItem[], isSupervisor: boolean): Participant[] {
  const byUser = new Map<number, Participant>();
  for (const u of updates) {
    const matchesRole = isSupervisor
      ? u.role_type !== "polling_agent"
      : u.role_type === "polling_agent";
    if (!matchesRole) continue;

    const existing = byUser.get(u.user_id);
    if (existing) {
      existing.count += 1;
      continue;
    }

    const name = `${u.user_first_name} ${u.user_last_name}`.trim() || "Field User";
    const avatarUrl =
      u.user_avatar ||
      `https://ui-avatars.com/api/?name=${encodeURIComponent(name)}&background=random`;
    const location = u.polling_unit_name || u.ward_name || u.lga_name || "";

    byUser.set(u.user_id, {
      userId: u.user_id,
      name,
      avatarUrl,
      location,
      count: 1,
    });
  }
  return Array.from(byUser.values());
}

function ParticipantSection({
  title,
  items,
  selectedUserId,
  onSelectUser,
  emptyLabel,
}: {
  title: string;
  items: Participant[];
  selectedUserId?: number;
  onSelectUser: (userId?: number) => void;
  emptyLabel: string;
}) {
  return (
    <section className="space-y-3">
      <div className="inline-block">
        <h2 className="text-lg font-semibold text-foreground leading-tight">{title}</h2>
        <div className="h-1.5 w-full rounded-full bg-linear-to-r from-lime-400 to-lime-300/60 -mt-1" />
      </div>

      {items.length === 0 ? (
        <p className="text-xs text-muted-foreground">{emptyLabel}</p>
      ) : (
        <div className="space-y-2">
          {items.map((person) => {
            const isSelected = selectedUserId === person.userId;
            return (
              <button
                key={person.userId}
                type="button"
                onClick={() => onSelectUser(isSelected ? undefined : person.userId)}
                className={`w-full flex items-center gap-2.5 rounded-lg p-2 text-left transition-colors cursor-pointer ${isSelected
                    ? "bg-lime-500/15 ring-1 ring-lime-500/40"
                    : "hover:bg-muted/60"
                  }`}
              >
                <img
                  src={person.avatarUrl}
                  alt={person.name}
                  className="size-8 rounded-full object-cover border border-border shrink-0"
                />
                <div className="min-w-0 flex-1">
                  <p className="text-xs font-semibold text-foreground truncate">{person.name}</p>
                  {person.location && (
                    <p className="text-[11px] text-muted-foreground truncate">{person.location}</p>
                  )}
                </div>
                <span className="text-[11px] font-medium tabular-nums text-muted-foreground shrink-0">
                  {person.count}
                </span>
              </button>
            );
          })}
        </div>
      )}
    </section>
  );
}

/**
 * Right-hand sidebar showing Agents and Supervisors who posted updates in the current scope.
 */
export function FeedParticipantsSidebar({
  updates,
  selectedUserId,
  onSelectUser,
}: FeedParticipantsSidebarProps) {
  const agents = groupParticipants(updates, false);
  const supervisors = groupParticipants(updates, true);

  return (
    <aside className="space-y-8">
      <ParticipantSection
        title="Agents"
        items={agents}
        selectedUserId={selectedUserId}
        onSelectUser={onSelectUser}
        emptyLabel="No polling unit agent updates yet."
      />
      <ParticipantSection
        title="Supervisors"
        items={supervisors}
        selectedUserId={selectedUserId}
        onSelectUser={onSelectUser}
        emptyLabel="No supervisor updates yet."
      />
    </aside>
  );
}
