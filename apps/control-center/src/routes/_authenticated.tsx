/**
 * @file Authenticated Layout Route Shell for Control Center
 * @description Master Situation Room Layout incorporating Free9ja's AppSidebarShell
 * with full support for both Light and Dark themes.
 */

import { useEffect, useState } from "react";
import { motion } from "framer-motion";
import { createFileRoute, Outlet, redirect, Link } from "@tanstack/react-router";
import { AppSidebarShell, type AppSidebarItem } from "@repo/ui/components/custom/AppSidebar";
import HomeIcon from "@repo/ui/icons/navbar/home-icon";
import HomeSolidIcon from "@repo/ui/icons/navbar/home-solid-icon";
import UserIcon from "@repo/ui/icons/navbar/user-icon";
import UserSolidIcon from "@repo/ui/icons/navbar/user-solid-icon";
import BalonIcon from "@repo/ui/icons/navbar/balon-icon";
import BalonSolidIcon from "@repo/ui/icons/navbar/balon-solid-icon";
import { Layers, AlertTriangle, Activity, Tv, Maximize, Minimize, Sun, Moon, FileCheck, Radio, BarChart3 } from "lucide-react";
import { OperationalFilterBar } from "#/components/OperationalFilterBar";

import { APP_URL } from "#/lib/config";
import { logoutUser, checkIfRefreshTokenInCookie, getUserDetailsCookie } from "#/lib/server/auth/auth";
import { useUserParty } from "#/hooks/useUserParty";
import { useUser } from "#/hooks/useUser";
import { useAppDispatch, useAppSelector } from "@/redux/hooks";
import { updateAuthState } from "@/redux/slice/authSlice";
import { updateSiteState } from "@/redux/slice/siteSlice";
import { useTheme } from "@repo/ui/hooks/use-theme";

export const Route = createFileRoute("/_authenticated")({
  beforeLoad: async ({ location }) => {
    const res = await checkIfRefreshTokenInCookie();
    const user = await getUserDetailsCookie();

    if (!res.success) {
      throw redirect({
        to: APP_URL.auth.login,
        search: { redirect: location.href },
      });
    }

    if (
      !user?.roles?.includes("super_admin")
    ) {
      throw new Error(
        "Access restricted. Only authorized party personnel or system administrators can enter the Control Center."
      );
    }
  },

  component: ControlCenterShell,
  errorComponent: ({ error }) => (
    <div className="min-h-screen bg-background text-foreground flex items-center justify-center p-6">
      <div className="max-w-md w-full p-6 rounded-2xl bg-destructive/10 border border-destructive/20 text-center">
        <h2 className="text-lg font-bold text-destructive mb-2">Access Denied</h2>
        <p className="text-xs text-destructive/80 mb-4">{error.message}</p>
        <Link
          to={APP_URL.auth.login}
          className="inline-block px-4 py-2 text-xs font-semibold rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 transition-colors"
        >
          Return to Login
        </Link>
      </div>
    </div>
  ),
});

function ControlCenterShell() {
  const [mounted, setMounted] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const { userDetails, sitePreference: initialSitePreference } = Route.useRouteContext() as any;

  const dispatch = useAppDispatch();
  const reduxSitePreference = useAppSelector((state) => state.site);
  const currentSitePreference = reduxSitePreference?.sideBarState
    ? reduxSitePreference
    : initialSitePreference;
  const isExpanded = currentSitePreference?.sideBarState !== "collapsed";

  const user = useUser();
  const { party } = useUserParty();
  const partyShortName = party?.short_name || user?.party?.short_name || "party";

  const { theme, setTheme } = useTheme();

  const isAdminOrSuperAdmin = Boolean(
    user?.roles?.includes("admin") || user?.roles?.includes("super_admin")
  );

  useEffect(() => {
    setMounted(true);
  }, []);

  const toggleFullscreen = () => {
    if (!document.fullscreenElement) {
      document.documentElement.requestFullscreen().catch(() => { });
      setIsFullscreen(true);
    } else {
      document.exitFullscreen().catch(() => { });
      setIsFullscreen(false);
    }
  };

  const toggleTheme = () => {
    const next = theme === "dark" ? "light" : "dark";
    setTheme(next);
  };

  const handleLogout = async () => {
    try {
      await logoutUser();
    } catch (e) {
      console.error(e);
    }
    dispatch(updateAuthState({ user: null }));
  };

  const handleSidebarStateChange = (sideBarState: "expanded" | "collapsed") => {
    dispatch(updateSiteState({ sideBarState }));
  };

  const sidebarItems: AppSidebarItem[] = [
    {
      id: "home",
      label: "Situation Room",
      icon: <HomeIcon />,
      selectedIcon: <HomeSolidIcon />,
      href: APP_URL.controlCenter.home(partyShortName),
    },
    {
      id: "live-field-updates",
      label: "Live Field Updates",
      icon: <Radio className="size-5" />,
      selectedIcon: <Radio className="size-5 text-primary" />,
      href: APP_URL.controlCenter.liveFieldUpdates(partyShortName),
    },
    {
      id: "incidents",
      label: "Incident & SOS Desk",
      icon: <Activity className="size-5" />,
      selectedIcon: <Activity className="size-5 text-primary" />,
      href: APP_URL.controlCenter.incidents(partyShortName),
    },
    {
      id: "results-uploaded",
      label: "Results Uploaded",
      icon: <FileCheck className="size-5" />,
      selectedIcon: <FileCheck className="size-5 text-primary" />,
      href: APP_URL.controlCenter.resultsUploaded(partyShortName),
    },
    {
      id: "figures-from-field",
      label: "Figures from Field",
      icon: <BarChart3 className="size-5" />,
      selectedIcon: <BarChart3 className="size-5 text-primary" />,
      href: APP_URL.controlCenter.figuresFromField(partyShortName),
    },
    {
      id: "collation",
      label: "Collation Waterfall",
      icon: <Layers className="size-5" />,
      selectedIcon: <Layers className="size-5 text-primary" />,
      href: APP_URL.controlCenter.collation(partyShortName),
    },
    {
      id: "discrepancies",
      label: "Discrepancy Matrix",
      icon: <AlertTriangle className="size-5" />,
      selectedIcon: <AlertTriangle className="size-5 text-primary" />,
      href: APP_URL.controlCenter.discrepancies(partyShortName),
    },
    {
      id: "agent-telemetry",
      label: "Agent Deployment",
      icon: <UserIcon />,
      selectedIcon: <UserSolidIcon />,
      href: APP_URL.controlCenter.agentTelemetry(partyShortName),
    },
    {
      id: "war-room",
      label: "Wall Display Mode",
      icon: <Tv className="size-5" />,
      selectedIcon: <Tv className="size-5 text-primary" />,
      href: APP_URL.controlCenter.warRoom(partyShortName),
    },
    ...(isAdminOrSuperAdmin
      ? [
        {
          id: "parties",
          label: "Switch Party",
          icon: <BalonIcon />,
          selectedIcon: <BalonSolidIcon />,
          href: APP_URL.parties,
        },
      ]
      : []),
  ];

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: mounted ? 1 : 0 }}
      transition={{ delay: 0.2, duration: 0.4 }}
      className="flex min-h-screen bg-background text-foreground"
    >
      <AppSidebarShell
        defaultOpen={isExpanded}
        userDetails={userDetails}
        items={sidebarItems}
        logoText="Control Center"
        onLogout={handleLogout}
        onSidebarStateChange={handleSidebarStateChange}
        homePageUrl={APP_URL.controlCenter.home(partyShortName)}
      />

      <div className="flex flex-col flex-1 w-full min-w-0 min-h-screen">
        {/* Top Situation Room Operational Command Bar */}
          <header className="sticky top-0 z-30 min-h-14 py-2 bg-sidebar-softer/50 px-4 md:px-6 flex items-center justify-between gap-4">
            {/* Left: Active Party Pill */}
              <div className="flex items-center gap-3 shrink-0">
                <div className="flex items-center gap-2 px-2.5 py-1 rounded-xl bg-sidebar-softer">
                  {party?.logo ? (
                    <img
                      src={party.logo}
                      alt={party.short_name}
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
              </div>

                {/* Center: Operational Filters */}
                <OperationalFilterBar />

              {/* Right: Actions (Theme Toggle, Fullscreen, User Indicator) */}
              <div className="flex items-center gap-2">
                <button
                  onClick={toggleTheme}
                  aria-label="Toggle Theme"
                  title={`Switch to ${theme === "dark" ? "light" : "dark"} mode`}
                  className="p-2 rounded-lg bg-sidebar-softer hover:bg-muted text-foreground transition-colors cursor-pointer"
                >
                  {theme === "dark" ? (
                    <Sun className="size-4 text-amber-400" />
                  ) : (
                    <Moon className="size-4 text-neutral-600" />
                  )}
                </button>

                <button
                  onClick={toggleFullscreen}
                  aria-label="Toggle Fullscreen"
                  className="p-2 rounded-lg bg-sidebar-softer hover:bg-muted text-foreground transition-colors cursor-pointer"
                >
                  {isFullscreen ? (
                    <Minimize className="size-4" />
                  ) : (
                    <Maximize className="size-4" />
                  )}
                </button>
              </div>
          </header>

          {/* Main Content Area */}
          <main className="flex-1 w-full p-4 md:p-6 max-w-7xl mx-auto">
            <Outlet />
          </main>

          {/* Persistent Bottom Footer */}
          <footer className="p-4 border-t border-border text-center text-xs text-muted-foreground font-medium">
            Free9ja Control Center &bull; Operational Command &bull; {partyShortName.toUpperCase()}
          </footer>
      </div>
    </motion.div>
  );
}
