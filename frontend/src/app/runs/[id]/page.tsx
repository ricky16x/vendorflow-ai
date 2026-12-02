"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import {
  ArrowLeft,
  FileText,
  AlertCircle,
  Clock,
  Building2,
  Cpu,
  ShieldCheck,
} from "lucide-react";
import { ApiError, getRunDetail } from "@/lib/api";
import type { RunDetailResponse } from "@/lib/types";
import { WorkflowResultView } from "@/components/WorkflowResultView";
import { DecisionBadge } from "@/components/StatusBadge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/Card";
import { Skeleton } from "@/components/ui/Skeleton";

type TabKey = "overview" | "submitted" | "audit";

export default function RunDetailPage() {
  const params = useParams<{ id: string }>();
  const runId = params?.id;

  const [detail, setDetail] = useState<RunDetailResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<TabKey>("overview");

  useEffect(() => {
    if (!runId) return;
    let active = true;
    getRunDetail(runId)
      .then((res) => {
        if (!active) return;
        setDetail(res);
        setError(null);
      })
      .catch((err) => {
        if (!active) return;
        if (err instanceof ApiError) {
          setError(`${err.code}: ${err.message}`);
        } else {
          setError("Failed to load run details.");
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [runId]);

  if (loading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-6 w-48" />
        <Skeleton className="h-32 w-full rounded-xl" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="space-y-4">
        <Link
          href="/history"
          className="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-600 hover:text-zinc-900"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back to History
        </Link>
        <div className="rounded-xl border border-rose-200 bg-rose-50/80 p-4 flex items-start gap-3 text-xs text-rose-800">
          <AlertCircle className="h-4 w-4 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>{error || "Processing run not found."}</div>
        </div>
      </div>
    );
  }

  const { run, vendor, documents, stages, ai_extraction, audit_events } = detail;

  const tabs: { key: TabKey; label: string; icon: React.ReactNode }[] = [
    {
      key: "overview",
      label: "Decision & Workflow",
      icon: <ShieldCheck className="h-3.5 w-3.5" />,
    },
    {
      key: "submitted",
      label: `Submitted Info & Docs (${documents.length})`,
      icon: <Building2 className="h-3.5 w-3.5" />,
    },
    {
      key: "audit",
      label: `Audit Trail (${audit_events.length})`,
      icon: <Clock className="h-3.5 w-3.5" />,
    },
  ];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <Link
            href="/history"
            className="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100 mb-2"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Vendor History
          </Link>
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
              {vendor.company_name}
            </h1>
            <DecisionBadge status={run.status} />
          </div>
          <p className="text-[11px] font-mono text-zinc-500 dark:text-zinc-400 mt-1">
            Run {run.id} &middot; Created{" "}
            {new Date(run.started_at).toLocaleString()}
          </p>
        </div>

        {ai_extraction && (
          <div className="inline-flex items-center gap-2 rounded-lg border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-3 py-1.5 text-xs text-zinc-600 dark:text-zinc-400">
            <Cpu className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
            <span>
              AI: <strong className="text-zinc-900 dark:text-zinc-100">{ai_extraction.status}</strong>
            </span>
          </div>
        )}
      </div>

      {/* Tabs */}
      <div className="border-b border-zinc-200 dark:border-zinc-800 flex gap-6 overflow-x-auto">
        {tabs.map((tab) => {
          const active = activeTab === tab.key;
          return (
            <button
              key={tab.key}
              type="button"
              onClick={() => setActiveTab(tab.key)}
              className={`inline-flex items-center gap-2 pb-3 text-xs font-medium border-b-2 transition-colors whitespace-nowrap cursor-pointer ${
                active
                  ? "border-zinc-900 text-zinc-900 dark:border-zinc-100 dark:text-zinc-100"
                  : "border-transparent text-zinc-500 hover:text-zinc-800 dark:text-zinc-400 dark:hover:text-zinc-200"
              }`}
            >
              {tab.icon}
              {tab.label}
            </button>
          );
        })}
      </div>

      {/* Tab Content */}
      {activeTab === "overview" && (
        <WorkflowResultView
          runId={run.id}
          status={run.status}
          summary={run.summary}
          nextAction={run.next_action}
          followUpMessage={run.follow_up_message}
          reasonCodes={run.reason_codes}
          stages={stages}
          aiExtraction={ai_extraction}
          showDetailLink={false}
        />
      )}

      {activeTab === "submitted" && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
          <Card>
            <CardHeader>
              <div>
                <CardTitle>Submitted Vendor Information</CardTitle>
                <CardDescription>
                  Form values persisted in Supabase PostgreSQL
                </CardDescription>
              </div>
            </CardHeader>
            <CardContent>
              <dl className="grid grid-cols-2 gap-x-4 gap-y-4 text-xs">
                <InfoItem label="Legal Company Name" value={vendor.company_name} />
                <InfoItem label="Contact Person" value={vendor.contact_person} />
                <InfoItem label="Business Email" value={vendor.email} />
                <InfoItem label="Country" value={vendor.country} mono />
                <InfoItem label="Tax ID" value={vendor.tax_id} mono />
                <InfoItem
                  label="Registration No."
                  value={vendor.registration_number || "—"}
                  mono
                />
                <InfoItem
                  label="Bank Account Holder"
                  value={vendor.bank_account_holder}
                />
                <InfoItem
                  label="Bank Account (Masked)"
                  value={vendor.bank_account_masked || "—"}
                  mono
                />
              </dl>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <div>
                <CardTitle>Uploaded Supporting Documents</CardTitle>
                <CardDescription>
                  Stored in private Supabase Storage bucket
                </CardDescription>
              </div>
            </CardHeader>
            <CardContent>
              {documents.length === 0 ? (
                <p className="text-xs text-zinc-500">
                  No supporting PDF documents were attached to this submission.
                </p>
              ) : (
                <ul className="divide-y divide-zinc-100">
                  {documents.map((d) => (
                    <li key={d.id} className="py-3 flex items-center gap-3">
                      <div className="h-8 w-8 rounded-lg bg-zinc-100 text-zinc-600 flex items-center justify-center flex-shrink-0">
                        <FileText className="h-4 w-4" />
                      </div>
                      <div className="min-w-0 flex-1">
                        <div className="text-xs font-semibold text-zinc-900 truncate">
                          {d.file_name}
                        </div>
                        <div className="text-[11px] text-zinc-500">
                          <span className="font-mono">{d.document_type}</span> &middot;{" "}
                          {d.mime_type}
                        </div>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {activeTab === "audit" && (
        <Card className="overflow-hidden">
          <CardHeader>
            <div>
              <CardTitle>Immutable Audit Trail</CardTitle>
              <CardDescription>
                Chronological backend events recorded during this onboarding run
              </CardDescription>
            </div>
          </CardHeader>
          <div className="divide-y divide-zinc-100">
            {audit_events.map((ev) => (
              <div
                key={ev.id}
                className="px-5 py-3.5 flex flex-wrap items-center justify-between gap-2 text-xs"
              >
                <div className="flex items-center gap-2.5">
                  <span className="font-mono text-[11px] font-semibold text-zinc-700 bg-zinc-100 px-2 py-0.5 rounded border border-zinc-200/70">
                    {ev.event_type}
                  </span>
                  <span className="text-zinc-700">{ev.message}</span>
                </div>
                <span className="text-[11px] text-zinc-400 tabular-nums">
                  {new Date(ev.created_at).toLocaleString()}
                </span>
              </div>
            ))}
          </div>
        </Card>
      )}
    </div>
  );
}

function InfoItem({
  label,
  value,
  mono,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div>
      <dt className="text-[11px] text-zinc-500 dark:text-zinc-400">{label}</dt>
      <dd
        className={`text-zinc-900 dark:text-zinc-100 font-medium mt-0.5 break-all ${
          mono ? "font-mono text-xs" : "text-xs"
        }`}
      >
        {value}
      </dd>
    </div>
  );
}
