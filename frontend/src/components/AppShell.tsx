"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  PlusCircle,
  History,
  ShieldCheck,
  Menu,
  X,
  ArrowUpRight,
  Sun,
  Moon,
} from "lucide-react";
import { ApiError, checkHealth } from "@/lib/api";
import { useTheme } from "./ThemeProvider";

const navItems = [
  { href: "/", label: "Overview", icon: LayoutDashboard },
  { href: "/vendors/new", label: "New Submission", icon: PlusCircle },
  { href: "/history", label: "Vendor History", icon: History },
];

function getPageTitle(pathname: string): string {
  if (pathname === "/") return "Procurement Overview";
  if (pathname.startsWith("/vendors/new")) return "New Vendor Onboarding";
  if (pathname.startsWith("/history")) return "Vendor History";
  if (pathname.startsWith("/runs/")) return "Onboarding Run Audit";
  return "VendorFlow AI";
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { theme, toggleTheme } = useTheme();
  const [apiStatus, setApiStatus] = useState<{
    state: "checking" | "healthy" | "error";
    label: string;
    detail?: string;
  }>({ state: "checking", label: "Checking" });
  const [mobileOpen, setMobileOpen] = useState(false);

  useEffect(() => {
    checkHealth()
      .then(() => setApiStatus({ state: "healthy", label: "Healthy" }))
      .catch((err) => {
        if (err instanceof ApiError) {
          const label =
            err.code === "CONFIG_ERROR"
              ? "Config Error"
              : err.code === "NETWORK_OR_CORS_ERROR"
              ? "Network / CORS"
              : err.code;
          setApiStatus({ state: "error", label, detail: err.message });
        } else {
          setApiStatus({
            state: "error",
            label: "Error",
            detail: "Unexpected health check failure",
          });
        }
      });
  }, []);

  return (
    <div className="min-h-screen bg-zinc-50 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100 flex flex-col md:flex-row">
      {/* Mobile Header */}
      <div className="md:hidden flex items-center justify-between bg-white dark:bg-zinc-900 border-b border-zinc-200 dark:border-zinc-800 px-4 h-14">
        <Link href="/" className="flex items-center gap-2 font-semibold text-sm">
          <div className="h-7 w-7 rounded-lg bg-zinc-900 dark:bg-zinc-100 flex items-center justify-center">
            <ShieldCheck className="h-4 w-4 text-white dark:text-zinc-900" />
          </div>
          <span>VendorFlow AI</span>
        </Link>
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            onClick={toggleTheme}
            className="p-1.5 rounded-md text-zinc-600 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 cursor-pointer"
            aria-label="Toggle color theme"
          >
            {theme === "dark" ? (
              <Sun className="h-4 w-4" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </button>
          <button
            type="button"
            onClick={() => setMobileOpen(!mobileOpen)}
            className="p-1.5 rounded-md text-zinc-600 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800"
            aria-label="Toggle navigation"
          >
            {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </button>
        </div>
      </div>

      {/* Refined Left Sidebar */}
      <aside
        className={`${
          mobileOpen ? "block" : "hidden"
        } md:flex md:flex-col w-full md:w-60 bg-white dark:bg-zinc-900 border-r border-zinc-200/90 dark:border-zinc-800 flex-shrink-0`}
      >
        <div className="hidden md:flex items-center gap-2.5 px-5 h-14 border-b border-zinc-100 dark:border-zinc-800">
          <div className="h-7 w-7 rounded-lg bg-zinc-900 dark:bg-zinc-100 flex items-center justify-center shadow-2xs">
            <ShieldCheck className="h-4 w-4 text-white dark:text-zinc-900" />
          </div>
          <div className="leading-tight">
            <div className="font-semibold text-[13px] tracking-tight text-zinc-900 dark:text-zinc-100">
              VendorFlow AI
            </div>
            <div className="text-[11px] text-zinc-500 dark:text-zinc-400">
              Enterprise Onboarding
            </div>
          </div>
        </div>

        <div className="px-3 py-4 flex-1">
          <div className="px-2.5 pb-2 text-[10px] font-semibold uppercase tracking-wider text-zinc-400 dark:text-zinc-500">
            Workspace
          </div>
          <nav className="space-y-0.5" aria-label="Main navigation">
            {navItems.map((item) => {
              const active =
                item.href === "/"
                  ? pathname === "/"
                  : pathname.startsWith(item.href);
              const Icon = item.icon;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMobileOpen(false)}
                  className={`flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-[13px] font-medium transition-colors ${
                    active
                      ? "bg-zinc-100 text-zinc-900 dark:bg-zinc-800 dark:text-zinc-100"
                      : "text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800/60 dark:hover:text-zinc-100"
                  }`}
                >
                  <Icon
                    className={`h-4 w-4 ${
                      active
                        ? "text-zinc-900 dark:text-zinc-100"
                        : "text-zinc-400 dark:text-zinc-500"
                    }`}
                  />
                  {item.label}
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="p-4 border-t border-zinc-100 dark:border-zinc-800 space-y-2.5 text-xs">
          <div
            className="flex items-center justify-between rounded-lg bg-zinc-50 dark:bg-zinc-950 px-3 py-2 border border-zinc-200/70 dark:border-zinc-800"
            title={apiStatus.detail || "Backend health status"}
          >
            <span className="text-zinc-600 dark:text-zinc-400 font-medium">Go API</span>
            <span className="inline-flex items-center gap-1.5 font-medium text-zinc-700 dark:text-zinc-300">
              <span
                className={`h-2 w-2 rounded-full ${
                  apiStatus.state === "healthy"
                    ? "bg-emerald-500"
                    : apiStatus.state === "error"
                    ? "bg-rose-500"
                    : "bg-zinc-400"
                }`}
              />
              {apiStatus.label}
            </span>
          </div>
          <p className="text-[11px] leading-relaxed text-zinc-400 dark:text-zinc-500 px-0.5">
            Preliminary compliance &amp; format screening. Use fictional data for demos.
          </p>
        </div>
      </aside>

      {/* Main Column */}
      <div className="flex-1 min-w-0 flex flex-col">
        {/* Top Header Bar */}
        <header className="hidden md:flex items-center justify-between h-14 px-8 bg-white/80 dark:bg-zinc-900/80 backdrop-blur-xs border-b border-zinc-200/80 dark:border-zinc-800 sticky top-0 z-20">
          <div className="flex items-center gap-2 text-xs text-zinc-500 dark:text-zinc-400">
            <span className="font-medium text-zinc-400 dark:text-zinc-500">VendorFlow</span>
            <span>/</span>
            <span className="font-medium text-zinc-900 dark:text-zinc-100">
              {getPageTitle(pathname)}
            </span>
          </div>
          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={toggleTheme}
              className="inline-flex items-center gap-1.5 rounded-lg border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-950 px-2.5 py-1.5 text-xs font-medium text-zinc-600 dark:text-zinc-300 hover:bg-zinc-50 dark:hover:bg-zinc-800 transition-colors cursor-pointer"
              aria-label="Toggle color theme"
            >
              {theme === "dark" ? (
                <>
                  <Sun className="h-3.5 w-3.5 text-amber-400" />
                  Light
                </>
              ) : (
                <>
                  <Moon className="h-3.5 w-3.5 text-zinc-500" />
                  Dark
                </>
              )}
            </button>
            <Link
              href="/vendors/new"
              className="inline-flex items-center gap-1.5 rounded-lg bg-zinc-900 dark:bg-zinc-100 px-3 py-1.5 text-xs font-medium text-white dark:text-zinc-900 hover:bg-zinc-800 dark:hover:bg-white transition-colors"
            >
              New Vendor
              <ArrowUpRight className="h-3.5 w-3.5 text-zinc-400 dark:text-zinc-600" />
            </Link>
          </div>
        </header>

        <main className="flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
          {children}
        </main>
      </div>
    </div>
  );
}
