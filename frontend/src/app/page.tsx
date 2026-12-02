"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  PlusCircle,
  CheckCircle2,
  Clock,
  XCircle,
  FileText,
  AlertCircle,
  ArrowRight,
  RefreshCw,
} from "lucide-react";
import { ApiError, getDashboardMetrics, listVendors } from "@/lib/api";
import type { DashboardMetrics, VendorListItem } from "@/lib/types";
import { DecisionBadge } from "@/components/StatusBadge";

export default function DashboardPage() {
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);
  const [recent, setRecent] = useState<VendorListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadData = async () => {
    setLoading(true);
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
        setError("Unable to reach the Go backend API. Ensure the backend server is running.");
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const total = metrics?.total ?? 0;
  const approvedPct = total > 0 ? Math.round(((metrics?.approved ?? 0) / total) * 100) : 0;
  const pendingPct = total > 0 ? Math.round(((metrics?.pending ?? 0) / total) * 100) : 0;
  const rejectedPct = total > 0 ? Math.round(((metrics?.rejected ?? 0) / total) * 100) : 0;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Procurement Onboarding Dashboard
          </h1>
          <p className="text-sm text-slate-500 mt-0.5">
            Live metrics and recent vendor onboarding runs from PostgreSQL
          </p>
        </div>
        <div className="flex items-center gap-2.5">
          <button
            type="button"
            onClick={loadData}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
          >
            <RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} />
            Refresh
          </button>
          <Link
            href="/vendors/new"
            className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-700"
          >
            <PlusCircle className="h-4 w-4" />
            New Vendor
          </Link>
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-200 bg-rose-50 p-4 flex items-start gap-3 text-sm text-rose-800">
          <AlertCircle className="h-5 w-5 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>
            <p className="font-semibold">Backend / Database Connection Issue</p>
            <p className="mt-0.5">{error}</p>
          </div>
        </div>
      )}

      {/* Metrics Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <MetricCard
          title="Total Submissions"
          value={loading ? "—" : String(metrics?.total ?? 0)}
          icon={<FileText className="h-5 w-5 text-slate-600" />}
          accent="bg-slate-100"
        />
        <MetricCard
          title="Approved Vendors"
          value={loading ? "—" : String(metrics?.approved ?? 0)}
          icon={<CheckCircle2 className="h-5 w-5 text-emerald-600" />}
          accent="bg-emerald-50"
        />
        <MetricCard
          title="Pending Review"
          value={loading ? "—" : String(metrics?.pending ?? 0)}
          icon={<Clock className="h-5 w-5 text-amber-600" />}
          accent="bg-amber-50"
        />
        <MetricCard
          title="Rejected"
          value={loading ? "—" : String(metrics?.rejected ?? 0)}
          icon={<XCircle className="h-5 w-5 text-rose-600" />}
          accent="bg-rose-50"
        />
      </div>

      {/* Status Distribution Bar */}
      {!loading && metrics && total > 0 && (
        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm space-y-3">
          <div className="flex items-center justify-between text-sm">
            <span className="font-semibold text-slate-900">Status Distribution</span>
            <span className="text-xs text-slate-500">{total} total submission(s)</span>
          </div>
          <div className="h-3 w-full rounded-full bg-slate-100 overflow-hidden flex">
            {approvedPct > 0 && (
              <div
                style={{ width: `${approvedPct}%` }}
                className="bg-emerald-500 h-full"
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
                className="bg-rose-500 h-full"
                title={`Rejected: ${rejectedPct}%`}
              />
            )}
          </div>
          <div className="flex flex-wrap gap-4 text-xs text-slate-600">
            <span className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-full bg-emerald-500" />
              Approved ({approvedPct}%)
            </span>
            <span className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-full bg-amber-400" />
              Pending ({pendingPct}%)
            </span>
            <span className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-full bg-rose-500" />
              Rejected ({rejectedPct}%)
            </span>
          </div>
        </div>
      )}

      {/* AI Usage & Cache Savings */}
      {!loading && metrics?.ai_usage && (
        <div className="rounded-xl border border-indigo-100 bg-white p-5 shadow-sm">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <h2 className="text-sm font-semibold text-slate-900">
                Gemini AI Usage &amp; Cache Efficiency
              </h2>
              <p className="text-xs text-slate-500">
                Content-hash caching avoids re-extracting identical PDFs
              </p>
            </div>
            <div className="flex flex-wrap gap-6 text-xs">
              <div>
                <span className="text-slate-500 block">Runs Tracked</span>
                <span className="font-semibold text-slate-900 text-sm">
                  {metrics.ai_usage.total_extractions}
                </span>
              </div>
              <div>
                <span className="text-slate-500 block">Cache Hits</span>
                <span className="font-semibold text-emerald-700 text-sm">
                  {metrics.ai_usage.cache_hits}
                </span>
              </div>
              <div>
                <span className="text-slate-500 block">Input Tokens</span>
                <span className="font-mono font-semibold text-slate-900 text-sm">
                  {metrics.ai_usage.total_input_tokens.toLocaleString()}
                </span>
              </div>
              <div>
                <span className="text-slate-500 block">Output Tokens</span>
                <span className="font-mono font-semibold text-slate-900 text-sm">
                  {metrics.ai_usage.total_output_tokens.toLocaleString()}
                </span>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Recent Submissions Table */}
      <div className="rounded-xl border border-slate-200 bg-white shadow-sm overflow-hidden">
        <div className="px-5 py-4 border-b border-slate-200 flex items-center justify-between">
          <h2 className="text-sm font-semibold text-slate-900">
            Recent Processing Activity
          </h2>
          <Link
            href="/history"
            className="text-xs font-medium text-indigo-600 hover:text-indigo-700 inline-flex items-center gap-1"
          >
            View all history
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>

        {loading ? (
          <div className="p-8 text-center text-sm text-slate-500">
            Loading submissions from database...
          </div>
        ) : recent.length === 0 ? (
          <div className="p-10 text-center space-y-3">
            <p className="text-sm text-slate-600">
              No vendor submissions recorded yet.
            </p>
            <Link
              href="/vendors/new"
              className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-indigo-700"
            >
              <PlusCircle className="h-4 w-4" />
              Submit First Fictional Vendor
            </Link>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase text-slate-500 border-b border-slate-200">
                <tr>
                  <th className="px-5 py-3">Vendor</th>
                  <th className="px-5 py-3">Country</th>
                  <th className="px-5 py-3">Status</th>
                  <th className="px-5 py-3">Submitted</th>
                  <th className="px-5 py-3 text-right">Details</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {recent.map((item) => (
                  <tr key={item.id} className="hover:bg-slate-50/70">
                    <td className="px-5 py-3.5">
                      <div className="font-medium text-slate-900">
                        {item.company_name}
                      </div>
                      <div className="text-xs text-slate-500">{item.email}</div>
                    </td>
                    <td className="px-5 py-3.5 font-mono text-xs text-slate-700">
                      {item.country}
                    </td>
                    <td className="px-5 py-3.5">
                      <DecisionBadge status={item.status} />
                    </td>
                    <td className="px-5 py-3.5 text-xs text-slate-500">
                      {new Date(item.created_at).toLocaleString()}
                    </td>
                    <td className="px-5 py-3.5 text-right">
                      {item.latest_run_id ? (
                        <Link
                          href={`/runs/${item.latest_run_id}`}
                          className="text-xs font-semibold text-indigo-600 hover:text-indigo-800"
                        >
                          Inspect Run
                        </Link>
                      ) : (
                        <span className="text-xs text-slate-400">—</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

function MetricCard({
  title,
  value,
  icon,
  accent,
}: {
  title: string;
  value: string;
  icon: React.ReactNode;
  accent: string;
}) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm flex items-center justify-between">
      <div>
        <p className="text-xs font-medium text-slate-500 uppercase tracking-wider">
          {title}
        </p>
        <p className="text-2xl font-bold text-slate-900 mt-1">{value}</p>
      </div>
      <div className={`h-10 w-10 rounded-lg ${accent} flex items-center justify-center`}>
        {icon}
      </div>
    </div>
  );
}
