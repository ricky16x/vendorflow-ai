"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  PlusCircle,
  CheckCircle2,
  Clock,
  XCircle,
  Layers,
  AlertCircle,
  ArrowRight,
  RefreshCw,
  Cpu,
} from "lucide-react";
import { ApiError, getDashboardMetrics, listVendors } from "@/lib/api";
import type { DashboardMetrics, VendorListItem } from "@/lib/types";
import { AIStatusBadge, DecisionBadge } from "@/components/StatusBadge";
import { Button } from "@/components/ui/Button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/Card";
import { Skeleton, TableSkeleton } from "@/components/ui/Skeleton";
import { EmptyState } from "@/components/ui/EmptyState";

export default function DashboardPage() {
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);
  const [recent, setRecent] = useState<VendorListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadData = async (showSpinner = true) => {
    if (showSpinner) setLoading(true);
    setError(null);
    try {
      const [m, v] = await Promise.all([
        getDashboardMetrics(),
        listVendors({ page: 1, pageSize: 8 }),
      ]);
      setMetrics(m);
      setRecent(v.items || []);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`${err.code}: ${err.message}`);
      } else {
        setError(
          "Unable to reach the Go backend API. Ensure the backend server is running."
        );
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    let active = true;
    Promise.all([getDashboardMetrics(), listVendors({ page: 1, pageSize: 8 })])
      .then(([m, v]) => {
        if (!active) return;
        setMetrics(m);
        setRecent(v.items || []);
        setError(null);
      })
      .catch((err) => {
        if (!active) return;
        if (err instanceof ApiError) {
          setError(`${err.code}: ${err.message}`);
        } else {
          setError(
            "Unable to reach the Go backend API. Ensure the backend server is running."
          );
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  const total = metrics?.total ?? 0;
  const approvedPct =
    total > 0 ? Math.round(((metrics?.approved ?? 0) / total) * 100) : 0;
  const pendingPct =
    total > 0 ? Math.round(((metrics?.pending ?? 0) / total) * 100) : 0;
  const rejectedPct =
    total > 0 ? Math.round(((metrics?.rejected ?? 0) / total) * 100) : 0;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
            Procurement Overview
          </h1>
          <p className="text-xs text-zinc-500 dark:text-zinc-400 mt-0.5">
            Live vendor onboarding metrics, validation distribution, and Groq AI usage
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => loadData(true)}
            disabled={loading}
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            Refresh
          </Button>
          <Link href="/vendors/new">
            <Button variant="primary" size="sm">
              <PlusCircle className="h-3.5 w-3.5" />
              New Submission
            </Button>
          </Link>
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-200 bg-rose-50/80 p-4 flex items-start gap-3 text-xs text-rose-800">
          <AlertCircle className="h-4 w-4 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>
            <p className="font-semibold">Backend / Database Connection Issue</p>
            <p className="mt-0.5">{error}</p>
          </div>
        </div>
      )}

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <KpiCard
          title="Total Vendors"
          value={metrics?.total}
          loading={loading}
          subtitle="Persisted in Supabase"
          icon={<Layers className="h-4 w-4 text-zinc-500" />}
        />
        <KpiCard
          title="Approved"
          value={metrics?.approved}
          loading={loading}
          subtitle={`${approvedPct}% approval rate`}
          icon={<CheckCircle2 className="h-4 w-4 text-emerald-600" />}
        />
        <KpiCard
          title="Pending Review"
          value={metrics?.pending}
          loading={loading}
          subtitle={`${pendingPct}% awaiting action`}
          icon={<Clock className="h-4 w-4 text-amber-600" />}
        />
        <KpiCard
          title="Rejected"
          value={metrics?.rejected}
          loading={loading}
          subtitle={`${rejectedPct}% rejected`}
          icon={<XCircle className="h-4 w-4 text-rose-600" />}
        />
      </div>

      {/* Distribution + AI Health Row */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <Card className="lg:col-span-2">
          <CardHeader>
            <div>
              <CardTitle>Status Distribution</CardTitle>
              <CardDescription>
                Breakdown across {total} persisted onboarding run(s)
              </CardDescription>
            </div>
          </CardHeader>
          <CardContent className="space-y-4">
            {loading ? (
              <Skeleton className="h-3 w-full rounded-full" />
            ) : total === 0 ? (
              <p className="text-xs text-zinc-500">
                Submit your first vendor to visualize status distribution.
              </p>
            ) : (
              <>
                <div className="h-2.5 w-full rounded-full bg-zinc-100 dark:bg-zinc-800 overflow-hidden flex gap-0.5">
                  {approvedPct > 0 && (
                    <div
                      style={{ width: `${approvedPct}%` }}
                      className="bg-emerald-500 h-full rounded-l-full"
                      title={`Approved: ${approvedPct}%`}
                    />
                  )}
                  {pendingPct > 0 && (
                    <div
                      style={{ width: `${pendingPct}%` }}
                      className="bg-amber-400 h-full"
                      title={`Pending: ${pendingPct}%`}
                    />
                  )}
                  {rejectedPct > 0 && (
                    <div
                      style={{ width: `${rejectedPct}%` }}
                      className="bg-rose-500 h-full rounded-r-full"
                      title={`Rejected: ${rejectedPct}%`}
                    />
                  )}
                </div>
                <div className="flex flex-wrap gap-6 text-xs text-zinc-600 dark:text-zinc-400">
                  <span className="flex items-center gap-2">
                    <span className="h-2 w-2 rounded-full bg-emerald-500" />
                    Approved ({metrics?.approved ?? 0} &middot; {approvedPct}%)
                  </span>
                  <span className="flex items-center gap-2">
                    <span className="h-2 w-2 rounded-full bg-amber-400" />
                    Pending ({metrics?.pending ?? 0} &middot; {pendingPct}%)
                  </span>
                  <span className="flex items-center gap-2">
                    <span className="h-2 w-2 rounded-full bg-rose-500" />
                    Rejected ({metrics?.rejected ?? 0} &middot; {rejectedPct}%)
                  </span>
                </div>
              </>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Cpu className="h-4 w-4 text-indigo-600" />
              <CardTitle>Groq AI &amp; Cache</CardTitle>
            </div>
          </CardHeader>
          <CardContent>
            {loading ? (
              <div className="space-y-2">
                <Skeleton className="h-4 w-28" />
                <Skeleton className="h-4 w-36" />
              </div>
            ) : metrics?.ai_usage ? (
              <dl className="grid grid-cols-2 gap-3 text-xs">
                <div>
                  <dt className="text-zinc-500 dark:text-zinc-400">Extractions</dt>
                  <dd className="font-semibold text-zinc-900 dark:text-zinc-100 text-sm tabular-nums mt-0.5">
                    {metrics.ai_usage.total_extractions}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500 dark:text-zinc-400">Cache Hits</dt>
                  <dd className="font-semibold text-emerald-700 dark:text-emerald-400 text-sm tabular-nums mt-0.5">
                    {metrics.ai_usage.cache_hits}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500 dark:text-zinc-400">Input Tokens</dt>
                  <dd className="font-mono font-semibold text-zinc-900 dark:text-zinc-100 text-sm tabular-nums mt-0.5">
                    {metrics.ai_usage.total_input_tokens.toLocaleString()}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500 dark:text-zinc-400">Output Tokens</dt>
                  <dd className="font-mono font-semibold text-zinc-900 dark:text-zinc-100 text-sm tabular-nums mt-0.5">
                    {metrics.ai_usage.total_output_tokens.toLocaleString()}
                  </dd>
                </div>
              </dl>
            ) : (
              <p className="text-xs text-zinc-500">No AI extraction metrics yet.</p>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Recent Submissions Table */}
      <Card className="overflow-hidden">
        <CardHeader>
          <div>
            <CardTitle>Recent Submissions</CardTitle>
            <CardDescription>
              Latest vendor onboarding runs and validation outcomes
            </CardDescription>
          </div>
          <Link
            href="/history"
            className="text-xs font-medium text-zinc-600 hover:text-zinc-900 inline-flex items-center gap-1"
          >
            View all
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </CardHeader>

        {loading ? (
          <TableSkeleton rows={5} />
        ) : recent.length === 0 ? (
          <EmptyState
            icon={<Layers className="h-5 w-5" />}
            title="No vendor submissions yet"
            description="Submit a fictional vendor with supporting PDFs to inspect the 8-stage workflow."
            action={
              <Link href="/vendors/new">
                <Button size="sm">
                  <PlusCircle className="h-3.5 w-3.5" />
                  New Submission
                </Button>
              </Link>
            }
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-zinc-50/80 dark:bg-zinc-950/60 text-[11px] font-semibold uppercase tracking-wider text-zinc-400 border-b border-zinc-200/80 dark:border-zinc-800">
                <tr>
                  <th className="px-5 py-3">Vendor</th>
                  <th className="px-5 py-3">Country</th>
                  <th className="px-5 py-3">Decision</th>
                  <th className="px-5 py-3">AI Extraction</th>
                  <th className="px-5 py-3">Submitted</th>
                  <th className="px-5 py-3 text-right">Audit</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100 dark:divide-zinc-800">
                {recent.map((item) => (
                  <tr
                    key={item.id}
                    className="hover:bg-zinc-50/70 dark:hover:bg-zinc-800/40 transition-colors"
                  >
                    <td className="px-5 py-3.5">
                      <div className="font-medium text-zinc-900 dark:text-zinc-100 text-[13px]">
                        {item.company_name}
                      </div>
                      <div className="text-[11px] text-zinc-500 dark:text-zinc-400">{item.email}</div>
                    </td>
                    <td className="px-5 py-3.5 font-mono text-zinc-700 dark:text-zinc-300">
                      {item.country}
                    </td>
                    <td className="px-5 py-3.5">
                      <DecisionBadge status={item.status} />
                    </td>
                    <td className="px-5 py-3.5">
                      {item.ai_status ? (
                        <AIStatusBadge status={item.ai_status} />
                      ) : (
                        <span className="text-zinc-400">—</span>
                      )}
                    </td>
                    <td className="px-5 py-3.5 text-zinc-500 dark:text-zinc-400 whitespace-nowrap tabular-nums">
                      {new Date(item.created_at).toLocaleString()}
                    </td>
                    <td className="px-5 py-3.5 text-right whitespace-nowrap">
                      {item.latest_run_id ? (
                        <Link
                          href={`/runs/${item.latest_run_id}`}
                          className="font-medium text-indigo-600 hover:text-indigo-800 dark:text-indigo-400 dark:hover:text-indigo-300"
                        >
                          Inspect &rarr;
                        </Link>
                      ) : (
                        "—"
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  );
}

function KpiCard({
  title,
  value,
  loading,
  subtitle,
  icon,
}: {
  title: string;
  value?: number;
  loading: boolean;
  subtitle: string;
  icon: React.ReactNode;
}) {
  return (
    <Card>
      <CardContent className="space-y-2">
        <div className="flex items-center justify-between">
          <span className="text-xs font-medium text-zinc-500 dark:text-zinc-400">{title}</span>
          {icon}
        </div>
        {loading ? (
          <Skeleton className="h-7 w-16" />
        ) : (
          <div className="text-2xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100 tabular-nums">
            {value ?? 0}
          </div>
        )}
        <p className="text-[11px] text-zinc-400 dark:text-zinc-500">{subtitle}</p>
      </CardContent>
    </Card>
  );
}
