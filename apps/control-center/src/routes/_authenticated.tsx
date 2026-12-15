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
import { Layers, AlertTriangle, Activity, Tv, FileCheck, Radio, BarChart3, HeartPulse, PieChart } from "lucide-react";
import { OperationalFilterBar } from "#/components/OperationalFilterBar";
import { HeaderRouteFilters } from "#/components/HeaderRouteFilters";
import { ActivePartyPill } from "#/components/ActivePartyPill";

import { APP_URL } from "#/lib/config";
import { logoutUser, checkIfRefreshTokenInCookie, getUserDetailsCookie } from "#/lib/server/auth/auth";
import { useUserParty } from "#/hooks/useUserParty";
import { useUser } from "#/hooks/useUser";
import { useAppDispatch, useAppSelector } from "@/redux/hooks";
import { updateAuthState } from "@/redux/slice/authSlice";
import { updateSiteState } from "@/redux/slice/siteSlice";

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

  const isAdminOrSuperAdmin = Boolean(
    user?.roles?.includes("admin") || user?.roles?.includes("super_admin")
  );

  useEffect(() => {
    setMounted(true);
  }, []);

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
      id: "result-analysis",
      label: "Result Analysis",
      icon: <PieChart className="size-5" />,
      selectedIcon: <PieChart className="size-5 text-primary" />,
      href: APP_URL.controlCenter.resultAnalysis(partyShortName),
    },
    {
      id: "result-figures",
      label: "Result Figures",
      icon: <BarChart3 className="size-5" />,
      selectedIcon: <BarChart3 className="size-5 text-primary" />,
      href: APP_URL.controlCenter.resultFigures(partyShortName),
    },
    {
      id: "field-health-check",
      label: "Field Health Check",
      icon: <HeartPulse className="size-5" />,
      selectedIcon: <HeartPulse className="size-5 text-primary" />,
      href: APP_URL.controlCenter.fieldHealthCheck(partyShortName),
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
      className="flex min-h-screen min-w-362 bg-background text-foreground"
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
        <div className="relative z-30 w-full no-scrollbar overflow-x-auto bg-sidebar-softer/30 border-b border-sidebar-mobile">
          <header className="h-21 py-2 min-w-550 px-6 flex items-center justify-between gap-4">
            {/* Left: Active Party Pill & Global Operational Filters */}
            <div className="flex items-end gap-3 shrink-0">
              <ActivePartyPill
                party={party}
                partyShortName={partyShortName}
                isAdminOrSuperAdmin={isAdminOrSuperAdmin}
              />

              <OperationalFilterBar />
            </div>

            {/* Right: Route-specific Filters */}
            <div className="flex items-end gap-3 shrink-0">
              <HeaderRouteFilters />
            </div>
          </header>
        </div>

        {/* Main Content Area */}
        <main className="flex-1 w-full p-4 md:p-6 mx-auto">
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
