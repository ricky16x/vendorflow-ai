"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { ArrowLeft, FileText, AlertCircle, Clock } from "lucide-react";
import { ApiError, getRunDetail } from "@/lib/api";
import type { RunDetailResponse } from "@/lib/types";
import { WorkflowResultView } from "@/components/WorkflowResultView";

export default function RunDetailPage() {
  const params = useParams<{ id: string }>();
  const runId = params?.id;

  const [detail, setDetail] = useState<RunDetailResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!runId) return;
    setLoading(true);
    setError(null);
    getRunDetail(runId)
      .then((res) => setDetail(res))
      .catch((err) => {
        if (err instanceof ApiError) {
          setError(`${err.code}: ${err.message}`);
        } else {
          setError("Failed to load run details.");
        }
      })
      .finally(() => setLoading(false));
  }, [runId]);

  if (loading) {
    return (
      <div className="p-8 text-center text-sm text-slate-500">
        Loading run audit record...
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="space-y-4">
        <Link
          href="/history"
          className="inline-flex items-center gap-1.5 text-sm font-medium text-slate-600 hover:text-slate-900"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to History
        </Link>
        <div className="rounded-xl border border-rose-200 bg-rose-50 p-4 flex items-start gap-3 text-sm text-rose-800">
          <AlertCircle className="h-5 w-5 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>{error || "Processing run not found."}</div>
        </div>
      </div>
    );
  }

  const { run, vendor, documents, stages, ai_extraction, audit_events } = detail;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <Link
            href="/history"
            className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 hover:text-slate-900 mb-2"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Back to Processing History
          </Link>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            {vendor.company_name}
          </h1>
          <p className="text-xs font-mono text-slate-500 mt-0.5">
            Run ID: {run.id} | Created: {new Date(run.started_at).toLocaleString()}
          </p>
        </div>
      </div>

      {/* Vendor Summary & Uploaded Documents */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm space-y-3">
          <h2 className="text-sm font-semibold text-slate-900">
            Submitted Vendor Information
          </h2>
          <dl className="grid grid-cols-2 gap-x-4 gap-y-2.5 text-sm">
            <InfoItem label="Contact Person" value={vendor.contact_person} />
            <InfoItem label="Email" value={vendor.email} />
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
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm space-y-3">
          <h2 className="text-sm font-semibold text-slate-900">
            Uploaded Supporting Documents
          </h2>
          {documents.length === 0 ? (
            <p className="text-sm text-slate-500">
              No supporting PDF documents were attached to this submission.
            </p>
          ) : (
            <ul className="divide-y divide-slate-100">
              {documents.map((d) => (
                <li key={d.id} className="py-2.5 flex items-center gap-3">
                  <FileText className="h-4 w-4 text-indigo-600 flex-shrink-0" />
                  <div className="min-w-0 flex-1">
                    <div className="text-sm font-medium text-slate-900 truncate">
                      {d.file_name}
                    </div>
                    <div className="text-xs text-slate-500">
                      Type: <span className="font-mono">{d.document_type}</span> |{" "}
                      {d.mime_type}
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>

      {/* Stages, Decision & AI Extraction */}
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

      {/* Audit Trail */}
      <div className="rounded-xl border border-slate-200 bg-white shadow-sm overflow-hidden">
        <div className="px-5 py-4 border-b border-slate-200 flex items-center gap-2">
          <Clock className="h-4 w-4 text-slate-500" />
          <h2 className="text-sm font-semibold text-slate-900">
            Audit Trail ({audit_events.length} events)
          </h2>
        </div>
        <div className="divide-y divide-slate-100">
          {audit_events.map((ev) => (
            <div
              key={ev.id}
              className="px-5 py-3 flex flex-wrap items-center justify-between gap-2 text-xs"
            >
              <div className="flex items-center gap-2.5">
                <span className="font-mono font-semibold text-slate-700 bg-slate-100 px-2 py-0.5 rounded">
                  {ev.event_type}
                </span>
                <span className="text-slate-700">{ev.message}</span>
              </div>
              <span className="text-slate-400">
                {new Date(ev.created_at).toLocaleString()}
              </span>
            </div>
          ))}
        </div>
      </div>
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
      <dt className="text-xs text-slate-500">{label}</dt>
      <dd
        className={`text-slate-900 font-medium mt-0.5 break-all ${
          mono ? "font-mono text-xs" : ""
        }`}
      >
        {value}
      </dd>
    </div>
  );
}
