import { useCallback, useEffect, useRef, useState } from "react";
import {
  MdAdd,
  MdCheck,
  MdEdit,
  MdKeyboardArrowUp,
  MdLogout,
  MdMenu,
} from "react-icons/md";
import { RiCloseLine, RiExternalLinkLine, RiServerLine } from "react-icons/ri";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../context/useAuth";
import { type BrokerStatus, useBrokerStatuses } from "../hooks/useBrokers";
import DashboardSelector, { type Dashboard } from "./DashboardSelector";

// Injected by docker/dev/docker-compose-dev.yml, one per worktree
const worktreeSlug = import.meta.env.VITE_WORKTREE_SLUG;

import packageJson from "../../package.json";

const ACTIVE_DASHBOARD_KEY = "mqtt_active_dashboard_id";

import { api } from "../api/client";
import { desktopBridge, isWailsDesktop } from "../desktop/bridge";
import { appPath } from "../runtime";

type AggregatedStatus = "CONNECTED" | "PARTIALLY CONNECTED" | "DISCONNECTED";

function computeAggregated(statuses: BrokerStatus[]): AggregatedStatus {
  const enabled = statuses.filter((s) => s.is_enabled);
  if (enabled.length === 0) return "DISCONNECTED";
  const connected = enabled.filter((s) => s.status === "CONNECTED").length;
  if (connected === enabled.length) return "CONNECTED";
  if (connected > 0) return "PARTIALLY CONNECTED";
  return "DISCONNECTED";
}

const NAV_LINKS = [
  { to: "/dashboard", label: "Dashboard" },
  { to: "/explorer", label: "Explorer" },
  { to: "/automations", label: "Automations" },
  { to: "/config", label: "Settings" },
];

/** Chip surface for the aggregated broker state, per the Claude Design mock. */
const aggChipClass: Record<AggregatedStatus, string> = {
  CONNECTED: "bg-base-200 border-base-300 hover:bg-base-300",
  "PARTIALLY CONNECTED": "bg-warning/10 border-warning/40 hover:bg-warning/20",
  DISCONNECTED: "bg-error/10 border-error/40 hover:bg-error/20",
};

const aggTextClass: Record<AggregatedStatus, string> = {
  CONNECTED: "text-base-content/70",
  "PARTIALLY CONNECTED": "text-warning",
  DISCONNECTED: "text-error",
};

/** Short summary of how many enabled brokers are currently connected. */
function brokerSummary(statuses: BrokerStatus[]): string {
  const enabled = statuses.filter((s) => s.is_enabled);
  if (enabled.length === 0) return "0";
  const connected = enabled.filter((s) => s.status === "CONNECTED").length;
  return `${connected}/${enabled.length}`;
}

const statusDot: Record<string, string> = {
  CONNECTED: "bg-success",
  CONNECTING: "bg-warning animate-pulse",
  DISCONNECTED: "bg-error",
  ERROR: "bg-error",
  DISABLED: "bg-neutral",
};

export default function Layout() {
  const location = useLocation();
  const navigate = useNavigate();
  const { authEnabled, authenticated, username, logout } = useAuth();
  const brokerStatuses = useBrokerStatuses();
  const [showCredits, setShowCredits] = useState(false);
  const [editMode, setEditMode] = useState(false);
  const [panelLibraryOpen, setPanelLibraryOpen] = useState(false);
  const [navHidden, setNavHidden] = useState(false);
  const [dashboards, setDashboards] = useState<Dashboard[]>([]);
  const [activeDashboardId, setActiveDashboardId] = useState<string>(() => {
    return localStorage.getItem(ACTIVE_DASHBOARD_KEY) ?? "";
  });
  const [dashboardsLoading, setDashboardsLoading] = useState(true);
  const [backendReady, setBackendReady] = useState(false);
  const [demoMode, setDemoMode] = useState(false);
  const [demoBannerDismissed, setDemoBannerDismissed] = useState(() => {
    try {
      return sessionStorage.getItem("mqtt_demo_banner_dismissed") === "1";
    } catch {
      return false;
    }
  });
  const [flyoutOpen, setFlyoutOpen] = useState(false);
  const flyoutRef = useRef<HTMLDivElement>(null);
  const flyoutTriggerRef = useRef<HTMLButtonElement>(null);
  const healthRetryRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const peekTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const onDashboard = location.pathname === "/dashboard";
  const isEditing = onDashboard && editMode;

  const [prevPathname, setPrevPathname] = useState(location.pathname);
  if (prevPathname !== location.pathname) {
    setPrevPathname(location.pathname);
    if (editMode) {
      setEditMode(false);
    }
    if (panelLibraryOpen) {
      setPanelLibraryOpen(false);
    }
  }

  const handleExternalLink = (e: React.MouseEvent<HTMLAnchorElement>) => {
    if (!isWailsDesktop()) return;
    const href = e.currentTarget.href;
    if (!href) return;
    e.preventDefault();
    desktopBridge.openExternalURL(href).catch(() => {});
  };

  const dismissDemoBanner = () => {
    setDemoBannerDismissed(true);
    try {
      sessionStorage.setItem("mqtt_demo_banner_dismissed", "1");
    } catch {
      // Ignore storage errors (e.g. disabled or restricted storage)
    }
  };

  // Health check with retry until backend responds
  useEffect(() => {
    const check = () =>
      api
        .get<{ status: string; demo_mode?: boolean }>("/api/health")
        .then((res) => {
          setBackendReady(true);
          if (res?.demo_mode) {
            setDemoMode(true);
          }
          if (healthRetryRef.current) {
            clearInterval(healthRetryRef.current);
            healthRetryRef.current = null;
          }
        })
        .catch(() => {});
    check();
    healthRetryRef.current = setInterval(check, 3000);
    return () => {
      if (healthRetryRef.current) clearInterval(healthRetryRef.current);
    };
  }, []);

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (flyoutRef.current && !flyoutRef.current.contains(e.target as Node)) {
        setFlyoutOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  // Navbar keyboard shortcuts: ⌘K/Ctrl+K opens the panel library, F hides the
  // bar, Esc closes the broker flyout.
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const el = e.target as HTMLElement | null;
      const typing =
        el?.tagName === "INPUT" ||
        el?.tagName === "TEXTAREA" ||
        el?.tagName === "SELECT" ||
        el?.isContentEditable === true;

      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        if (!isEditing) return;
        e.preventDefault();
        setFlyoutOpen(false);
        setPanelLibraryOpen((o) => !o);
        return;
      }
      if (e.key === "Escape") {
        setFlyoutOpen(false);
        return;
      }
      if (typing) return;
      if (e.key.toLowerCase() === "f" && onDashboard) {
        e.preventDefault();
        setFlyoutOpen(false);
        setNavHidden((v) => !v);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [onDashboard, isEditing]);

  useEffect(() => {
    if (!backendReady) return;
    if (dashboards.length > 0) {
      const params = new URLSearchParams(location.search);
      const qDash = params.get("dashboard");
      if (
        qDash &&
        dashboards.some((d) => d.id === qDash) &&
        qDash !== activeDashboardId
      ) {
        queueMicrotask(() => {
          setActiveDashboardId(qDash);
          localStorage.setItem(ACTIVE_DASHBOARD_KEY, qDash);
        });
      }
      return;
    }

    api
      .get<Dashboard[]>("/api/dashboards")
      .then((list) => {
        setDashboards(list);
        const params = new URLSearchParams(location.search);
        const qDash = params.get("dashboard");
        const stored = localStorage.getItem(ACTIVE_DASHBOARD_KEY);
        const target =
          qDash && list.some((d) => d.id === qDash) ? qDash : stored;
        const valid = list.find((d) => d.id === target);
        const defaultId = valid ? target! : (list[0]?.id ?? "");
        setActiveDashboardId(defaultId);
        localStorage.setItem(ACTIVE_DASHBOARD_KEY, defaultId);
      })
      .catch(() => {})
      .finally(() => setDashboardsLoading(false));
  }, [backendReady, location.search, dashboards, activeDashboardId]);

  const refreshDashboards = useCallback(() => {
    api
      .get<Dashboard[]>("/api/dashboards")
      .then((list) => {
        setDashboards(list);
        setActiveDashboardId((current) => {
          if (current && list.some((d) => d.id === current)) {
            return current;
          }
          const fallback = list[0]?.id ?? "";
          if (fallback) {
            localStorage.setItem(ACTIVE_DASHBOARD_KEY, fallback);
          } else {
            localStorage.removeItem(ACTIVE_DASHBOARD_KEY);
          }
          return fallback;
        });
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (!backendReady) return;
    window.addEventListener("focus", refreshDashboards);
    return () => window.removeEventListener("focus", refreshDashboards);
  }, [backendReady, refreshDashboards]);

  const switchDashboard = (id: string) => {
    window.scrollTo({ top: 0, left: 0, behavior: "instant" });
    setActiveDashboardId(id);
    if (id) {
      localStorage.setItem(ACTIVE_DASHBOARD_KEY, id);
    } else {
      localStorage.removeItem(ACTIVE_DASHBOARD_KEY);
    }
    const params = new URLSearchParams(location.search);
    if (params.has("dashboard") || params.has("panel")) {
      params.delete("dashboard");
      params.delete("panel");
      const nextSearch = params.toString();
      navigate(
        {
          pathname: location.pathname,
          search: nextSearch ? `?${nextSearch}` : "",
        },
        { replace: true },
      );
    }
  };

  const handleCreate = (d: Dashboard) => {
    setDashboards((prev) => [...prev, d]);
    switchDashboard(d.id);
  };

  const handleRename = (d: Dashboard) => {
    setDashboards((prev) => prev.map((x) => (x.id === d.id ? d : x)));
  };

  const handleDelete = (id: string) => {
    setDashboards((prev) => {
      const remaining = prev.filter((d) => d.id !== id);
      switchDashboard(remaining[0]?.id ?? "");
      return remaining;
    });
  };

  const showDashboardControls = onDashboard;
  const aggStatus = computeAggregated(brokerStatuses);
  const barHidden = navHidden && showDashboardControls;
  const visibleBrokers = brokerStatuses.slice(0, 6);
  const enabledBrokers = brokerStatuses.filter((s) => s.is_enabled);
  const connectedBrokers = enabledBrokers.filter(
    (s) => s.status === "CONNECTED",
  );

  const queryDashboard = new URLSearchParams(location.search).get("dashboard");
  const effectiveDashboardId =
    queryDashboard && dashboards.some((d) => d.id === queryDashboard)
      ? queryDashboard
      : activeDashboardId;

  return (
    <div className="min-h-screen flex flex-col">
      {showCredits && (
        <div className="modal modal-open">
          <div className="modal-box max-w-sm">
            <div className="flex items-center gap-3 mb-4">
              <img
                src={appPath("/logo.svg")}
                alt="mqtt-dashboard"
                className="h-8 w-auto"
              />
              <div>
                <h3 className="font-bold text-lg leading-tight">
                  MQTT Dashboard
                </h3>
                <p className="text-xs text-base-content/60">
                  Version {packageJson.version}
                </p>
              </div>
            </div>

            <div>
              <p className="mb-2">
                This project was made by{" "}
                <a
                  href="https://github.com/jmischler72"
                  target="_blank"
                  rel="noreferrer"
                  onClick={handleExternalLink}
                  className="link font-semibold"
                >
                  @jmischler72
                </a>{" "}
                and is open source on{" "}
                <a
                  href="https://github.com/jmischler72/mqtt-dashboard"
                  target="_blank"
                  rel="noreferrer"
                  onClick={handleExternalLink}
                  className="link"
                >
                  GitHub
                </a>
                .
              </p>
              <p className="mb-2 text-base-content/70">
                Thanks for checking it out!
              </p>
            </div>

            {/* Worktree slug in dev environment */}
            {import.meta.env.DEV && worktreeSlug && (
              <div className="mt-4 pt-3 border-t border-base-300 flex items-center gap-2 text-xs">
                <span className="text-base-content/60">Worktree:</span>
                <span className="badge badge-sm badge-primary font-mono">
                  {worktreeSlug}
                </span>
              </div>
            )}

            {/* Demo mode information */}
            {demoMode && (
              <div className="mt-4 pt-3 border-t border-base-300 text-xs">
                <div className="flex items-center gap-2 mb-1.5">
                  <span className="badge badge-sm badge-warning font-semibold">
                    Demo Mode Active
                  </span>
                </div>
                <p className="text-base-content/70">
                  This instance is running in demo mode with simulated sensors
                  and IoT devices. You can freely create and edit panels, test
                  dashboard layouts, and publish messages. Data and
                  configurations are periodically reset.
                </p>
              </div>
            )}

            <div className="modal-action">
              <button
                className="btn btn-sm btn-ghost"
                onClick={() => setShowCredits(false)}
              >
                Ok
              </button>
            </div>
          </div>
          <div
            className="modal-backdrop"
            onClick={() => setShowCredits(false)}
          />
        </div>
      )}
      <div className="sticky top-0 z-40 relative">
        {/* Demo instance banner */}
        {demoMode && !demoBannerDismissed && !barHidden && (
          <div
            role="region"
            aria-label="Demo instance notice"
            className="bg-base-100 border-b border-warning/30 text-xs text-base-content/90"
          >
            <div className="bg-warning/10 px-4 py-1.5 flex items-center justify-between">
              <div className="flex items-center gap-2.5 min-w-0">
                <span className="badge badge-warning badge-xs font-semibold uppercase tracking-wider shrink-0">
                  Demo
                </span>
                <span className="truncate">
                  Demo mode · Telemetry simulated · Resets periodically
                </span>
              </div>
              <div className="flex items-center gap-1.5 shrink-0 ml-3">
                <a
                  href="https://github.com/jmischler72/mqtt-dashboard"
                  target="_blank"
                  rel="noreferrer"
                  onClick={handleExternalLink}
                  className="btn btn-ghost btn-xs gap-1 font-normal opacity-75 hover:opacity-100"
                  title="View repository on GitHub"
                >
                  <span className="hidden md:inline">GitHub</span>
                  <RiExternalLinkLine className="text-xs" />
                </a>
                <button
                  onClick={dismissDemoBanner}
                  className="btn btn-ghost btn-xs btn-square text-base-content/60 hover:text-base-content"
                  aria-label="Dismiss demo banner"
                  title="Dismiss banner"
                >
                  <RiCloseLine className="text-sm" />
                </button>
              </div>
            </div>
          </div>
        )}

        {barHidden && (
          /* Focus mode, per the Claude Design mock: the bar collapses to a thin
             strip that keeps the edit accent and broker health visible. */
          <button
            type="button"
            onMouseEnter={() => {
              peekTimerRef.current = setTimeout(() => setNavHidden(false), 260);
            }}
            onMouseLeave={() => {
              if (peekTimerRef.current) clearTimeout(peekTimerRef.current);
            }}
            onClick={() => setNavHidden(false)}
            title="Show navbar (F)"
            aria-label="Show navbar"
            className="group relative w-full h-2.5 flex items-center justify-between px-4 bg-base-200 border-b border-base-300"
          >
            {isEditing && (
              <span
                aria-hidden="true"
                className="absolute inset-x-0 top-0 h-0.5 bg-primary"
              />
            )}
            <span className="h-[3px] w-6 rounded-full bg-base-content/20 transition-colors group-hover:bg-base-content/40" />
            <span className="flex items-center gap-1">
              {visibleBrokers.map((bs) => (
                <span
                  key={bs.id}
                  className={`w-[5px] h-[5px] rounded-full ${statusDot[bs.status] ?? "bg-neutral"}`}
                />
              ))}
            </span>
          </button>
        )}
        <nav
          className={`navbar bg-base-100 border-b border-base-300 px-2 sm:px-4 gap-1.5 sm:gap-2 ${barHidden ? "hidden" : ""}`}
        >
          {isEditing && (
            <span
              aria-hidden="true"
              className="absolute inset-x-0 top-0 h-0.5 bg-primary"
            />
          )}
          <img
            src={appPath("/logo.svg")}
            alt="mqtt-dashboard"
            className="h-7 sm:h-8 w-auto mx-1 sm:mx-2 cursor-pointer hover:opacity-80 transition-opacity"
            onClick={() => setShowCredits(!showCredits)}
          />

          {/* Mobile / collapsed: nav links collapse into a hamburger dropdown */}
          <div
            className={`dropdown ${
              showDashboardControls ? "lg:hidden" : "md:hidden"
            }`}
          >
            <button
              tabIndex={0}
              className="btn btn-sm btn-square btn-ghost"
              aria-label="Open navigation menu"
            >
              <MdMenu className="text-xl" />
            </button>
            <ul
              tabIndex={0}
              className="dropdown-content menu bg-base-100 border border-base-300 rounded-box z-50 mt-1 w-44 p-2 shadow"
            >
              {NAV_LINKS.map((link) => (
                <li key={link.to}>
                  <NavLink
                    to={link.to}
                    onClick={(e) => {
                      (e.currentTarget as HTMLElement).blur();
                    }}
                    className={({ isActive }) => (isActive ? "active" : "")}
                  >
                    {link.label}
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>

          {/* Desktop: inline nav links */}
          <div
            className={`items-center gap-2 ${
              showDashboardControls ? "hidden lg:flex" : "hidden md:flex"
            }`}
          >
            {NAV_LINKS.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                className={({ isActive }) =>
                  `btn btn-sm btn-ghost ${isActive ? "btn-active" : ""}`
                }
              >
                {link.label}
              </NavLink>
            ))}
          </div>

          <div className="ml-auto flex items-center gap-1 sm:gap-2 min-w-0">
            {showDashboardControls && !dashboardsLoading && (
              <DashboardSelector
                dashboards={dashboards}
                activeDashboardId={effectiveDashboardId}
                onSwitch={switchDashboard}
                onCreate={handleCreate}
                onRename={handleRename}
                onDelete={handleDelete}
                onRefresh={refreshDashboards}
              />
            )}

            {showDashboardControls && (
              <>
                <div
                  aria-hidden="true"
                  className="hidden sm:block h-6 w-px bg-base-300 mx-1"
                />
                {isEditing ? (
                  <>
                    <button
                      className="btn btn-sm btn-square sm:w-auto sm:px-3 btn-primary gap-1.5"
                      onClick={() => setPanelLibraryOpen(true)}
                      title="Add panel (⌘K)"
                    >
                      <MdAdd className="text-base" />
                      <span className="hidden sm:inline">Panel</span>
                      <kbd className="kbd kbd-xs hidden md:inline-flex">⌘K</kbd>
                    </button>
                    <button
                      className="btn btn-sm btn-outline px-2 sm:px-3 gap-1"
                      onClick={() => {
                        setEditMode(false);
                        setPanelLibraryOpen(false);
                      }}
                    >
                      <MdCheck className="text-base" />
                      <span>Done</span>
                    </button>
                  </>
                ) : (
                  <button
                    className="btn btn-sm btn-square sm:w-auto sm:px-3 btn-outline gap-1.5"
                    onClick={() => setEditMode(true)}
                    title="Edit layout"
                  >
                    <MdEdit className="text-base" />
                    <span className="hidden sm:inline">Edit</span>
                  </button>
                )}
              </>
            )}

            {/* Aggregated broker status with flyout */}
            <div
              aria-hidden="true"
              className="hidden sm:block h-6 w-px bg-base-300 mx-1"
            />
            <div
              className="relative shrink-0"
              ref={flyoutRef}
              onKeyDown={(e) => {
                if (e.key === "Escape") {
                  setFlyoutOpen(false);
                  flyoutTriggerRef.current?.focus();
                }
              }}
            >
              <button
                ref={flyoutTriggerRef}
                className={`h-8 shrink-0 flex items-center gap-1.5 sm:gap-2 pl-2 sm:pl-2.5 pr-1.5 sm:pr-2 rounded-lg border transition-colors ${aggChipClass[aggStatus]} ${flyoutOpen ? "brightness-95" : ""}`}
                onClick={() => setFlyoutOpen((o) => !o)}
                title={
                  enabledBrokers.length === 0
                    ? "No enabled brokers"
                    : `${connectedBrokers.length} of ${enabledBrokers.length} broker${enabledBrokers.length === 1 ? "" : "s"} connected`
                }
                aria-haspopup="menu"
                aria-expanded={flyoutOpen}
              >
                <RiServerLine className="text-sm shrink-0 opacity-70" />
                <span className="flex items-center gap-[3px]">
                  {visibleBrokers.length === 0 ? (
                    <span className="w-[5px] h-3 rounded-[2px] bg-neutral" />
                  ) : (
                    visibleBrokers.map((bs, i) => (
                      <span
                        key={bs.id}
                        className={`w-[5px] h-3 rounded-[2px] ${i >= 3 ? "hidden sm:block" : ""} ${statusDot[bs.status] ?? "bg-neutral"}`}
                      />
                    ))
                  )}
                  {brokerStatuses.length > visibleBrokers.length && (
                    <span className="hidden sm:inline text-[10px] leading-none text-base-content/40 tabular-nums">
                      +{brokerStatuses.length - visibleBrokers.length}
                    </span>
                  )}
                </span>
                <span
                  className={`hidden sm:inline text-xs tabular-nums font-medium ${aggTextClass[aggStatus]}`}
                >
                  {brokerSummary(brokerStatuses)}
                  <span className="hidden md:inline"> connected</span>
                </span>
                <span
                  aria-hidden="true"
                  className="w-0 h-0 border-x-[3.5px] border-x-transparent border-t-4 border-t-base-content/50"
                />
              </button>

              {flyoutOpen && (
                <div
                  role="menu"
                  aria-label="Broker status"
                  className="absolute right-0 top-full mt-1 z-50 w-[min(19rem,calc(100vw-1rem))] bg-base-100 border border-base-300 rounded-box shadow-lg"
                >
                  <div className="flex items-center justify-between px-4 pt-3 pb-2 border-b border-base-200">
                    <div className="flex items-center gap-1.5">
                      <RiServerLine className="text-sm text-base-content/60" />
                      <span className="text-xs font-semibold uppercase tracking-wider text-base-content/70">
                        Brokers
                      </span>
                    </div>
                    <span
                      className={`badge badge-sm font-mono text-[11px] font-medium ${
                        aggStatus === "CONNECTED"
                          ? "bg-success/15 text-success border-success/30"
                          : aggStatus === "PARTIALLY CONNECTED"
                            ? "bg-warning/15 text-warning border-warning/30"
                            : "bg-error/15 text-error border-error/30"
                      }`}
                    >
                      {enabledBrokers.length === 0
                        ? "No brokers"
                        : `${connectedBrokers.length}/${enabledBrokers.length} connected`}
                    </span>
                  </div>

                  {brokerStatuses.length === 0 ? (
                    <p className="text-xs text-base-content/50 px-4 py-3">
                      No brokers configured
                    </p>
                  ) : (
                    <ul className="menu w-full p-2">
                      {brokerStatuses.map((bs) => (
                        <li key={bs.id} className="w-full min-w-0">
                          <button
                            role="menuitem"
                            className="!flex w-full min-w-0 items-center gap-2.5 py-2"
                            onClick={() => {
                              navigate(
                                `/config?tab=brokers&broker=${encodeURIComponent(bs.id)}`,
                              );
                              setFlyoutOpen(false);
                              flyoutTriggerRef.current?.focus();
                            }}
                          >
                            <span
                              className={`w-2 h-2 rounded-full shrink-0 ${statusDot[bs.status] ?? "bg-neutral"}`}
                            />
                            <span className="flex flex-col min-w-0 flex-1">
                              <span className="flex items-center gap-1.5 min-w-0">
                                <span className="text-sm font-medium truncate">
                                  {bs.name}
                                </span>
                                {bs.status === "CONNECTED" &&
                                  bs.negotiated_version && (
                                    <span
                                      className={`badge badge-xs font-mono shrink-0 ${
                                        bs.negotiated_version === "5.0"
                                          ? "badge-primary badge-outline"
                                          : "badge-ghost"
                                      }`}
                                    >
                                      v{bs.negotiated_version}
                                    </span>
                                  )}
                              </span>
                              <span
                                className={`text-[11px] truncate ${
                                  bs.status_error
                                    ? "text-error"
                                    : "text-base-content/50"
                                }`}
                              >
                                {bs.status_error ??
                                  (bs.is_enabled ? "Enabled" : "Disabled")}
                              </span>
                            </span>
                            <span
                              className={`text-xs shrink-0 font-mono font-medium ${
                                bs.status === "CONNECTED"
                                  ? "text-success"
                                  : bs.status === "CONNECTING"
                                    ? "text-warning"
                                    : bs.is_enabled
                                      ? "text-error"
                                      : "text-base-content/40"
                              }`}
                            >
                              {bs.status === "CONNECTED"
                                ? "Connected"
                                : bs.status === "CONNECTING"
                                  ? "Connecting…"
                                  : bs.is_enabled
                                    ? "Disconnected"
                                    : "Disabled"}
                            </span>
                          </button>
                        </li>
                      ))}
                    </ul>
                  )}

                  <div className="border-t border-base-200">
                    <ul className="menu w-full p-2">
                      <li className="w-full min-w-0">
                        <button
                          role="menuitem"
                          className="!flex w-full min-w-0 items-center justify-between text-xs font-medium text-base-content/70 hover:text-base-content"
                          onClick={() => {
                            navigate("/config?tab=brokers");
                            setFlyoutOpen(false);
                            flyoutTriggerRef.current?.focus();
                          }}
                        >
                          <span>Manage brokers</span>
                          <span>→</span>
                        </button>
                      </li>
                    </ul>
                  </div>
                </div>
              )}
            </div>

            {authEnabled && authenticated && (
              <>
                <div
                  aria-hidden="true"
                  className="hidden sm:block h-6 w-px bg-base-300 mx-1"
                />
                <button
                  className="btn btn-ghost btn-sm btn-square text-base-content/70 hover:text-error"
                  onClick={async () => {
                    await logout();
                    navigate("/login");
                  }}
                  title={username ? `Sign out (${username})` : "Sign out"}
                  aria-label="Sign out"
                >
                  <MdLogout className="text-base" />
                </button>
              </>
            )}
          </div>
        </nav>

        {showDashboardControls && !barHidden && (
          <button
            onClick={() => setNavHidden(true)}
            title="Hide navbar (F)"
            aria-label="Hide navbar"
            className="absolute left-2 top-full flex items-center justify-center w-7 h-5 bg-base-100 border-l border-r border-b border-base-300 rounded-b-md text-base-content/60 hover:text-base-content"
          >
            <MdKeyboardArrowUp className="text-base" />
          </button>
        )}
      </div>

      {/* Focus mode still needs the edit controls: float them over the grid. */}
      {barHidden && isEditing && (
        <div className="fixed bottom-5 left-1/2 -translate-x-1/2 z-50 flex items-center gap-2 h-11 pl-3.5 pr-1.5 rounded-full bg-base-100 border border-base-300 shadow-xl">
          <span className="flex items-center gap-2 pr-1">
            <span className="w-1.5 h-1.5 rounded-full bg-primary" />
            <span className="text-xs text-base-content/70">Editing</span>
          </span>
          <button
            className="btn btn-sm btn-primary rounded-full gap-1.5"
            onClick={() => setPanelLibraryOpen(true)}
            title="Add panel (⌘K)"
          >
            <MdAdd className="text-base" />
            Add panel
          </button>
          <button
            className="btn btn-sm btn-outline rounded-full"
            onClick={() => {
              setEditMode(false);
              setPanelLibraryOpen(false);
            }}
          >
            Done
          </button>
        </div>
      )}
      <main className="flex-1">
        {!backendReady ? (
          <div className="flex items-center justify-center h-64 text-base-content/60">
            <div className="text-center">
              <span className="loading loading-spinner loading-lg mb-4" />
              <p className="text-xl">Connecting…</p>
            </div>
          </div>
        ) : (
          <Outlet
            context={{
              editMode: isEditing,
              setEditMode,
              activeDashboardId: effectiveDashboardId,
              dashboardsLoading,
              hasDashboards: dashboards.length > 0,
              brokerStatuses,
              panelLibraryOpen,
              setPanelLibraryOpen,
              dashboards,
              switchDashboard,
              demoMode,
            }}
          />
        )}
      </main>
    </div>
  );
}
