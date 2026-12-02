import React from "react";
import Link from "next/link";
import {
  CheckCircle2,
  AlertTriangle,
  XCircle,
  SkipForward,
  Sparkles,
  ArrowRight,
  MessageSquare,
} from "lucide-react";
import type { AIExtractionResult, DecisionStatus, StageResult } from "@/lib/types";
import { AIStatusBadge, DecisionBadge, StageBadge } from "./StatusBadge";

interface WorkflowResultViewProps {
  runId: string;
  status: DecisionStatus;
  summary: string;
  nextAction: string;
  followUpMessage?: string;
  reasonCodes?: string[];
  stages: StageResult[];
  aiExtraction?: AIExtractionResult;
  showDetailLink?: boolean;
}

const STAGE_LABELS: Record<string, string> = {
  submission_received: "1. Submission Received",
  required_fields: "2. Input Validation",
  documents: "3. Document Verification",
  ai_extraction: "4. AI Document Extraction",
  tax_id_format: "5. Tax ID Format Check",
  name_match: "6. Company vs. Bank Holder Check",
  duplicate_check: "7. Duplicate Vendor Check",
  decision_generation: "8. Decision Generation & Persistence",
};

function StageIcon({ status }: { status: StageResult["status"] }) {
  switch (status) {
    case "PASS":
      return <CheckCircle2 className="h-5 w-5 text-emerald-600 flex-shrink-0" />;
    case "WARNING":
      return <AlertTriangle className="h-5 w-5 text-amber-600 flex-shrink-0" />;
    case "FAIL":
      return <XCircle className="h-5 w-5 text-rose-600 flex-shrink-0" />;
    default:
      return <SkipForward className="h-5 w-5 text-slate-400 flex-shrink-0" />;
  }
}

export function WorkflowResultView({
  runId,
  status,
  summary,
  nextAction,
  followUpMessage,
  reasonCodes,
  stages,
  aiExtraction,
  showDetailLink = true,
}: WorkflowResultViewProps) {
  const bannerStyle =
    status === "APPROVED"
      ? "border-emerald-200 bg-emerald-50/70"
      : status === "PENDING"
      ? "border-amber-200 bg-amber-50/70"
      : "border-rose-200 bg-rose-50/70";

  return (
    <div className="space-y-6">
      {/* Decision Banner */}
      <div className={`rounded-xl border p-5 ${bannerStyle}`}>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="space-y-1.5">
            <div className="flex items-center gap-2.5">
              <span className="text-xs font-semibold uppercase tracking-wider text-slate-500">
                Onboarding Decision
              </span>
              <DecisionBadge status={status} />
            </div>
            <p className="text-base font-medium text-slate-900">{summary}</p>
            <p className="text-sm text-slate-700">
              <span className="font-semibold">Next action:</span> {nextAction}
            </p>
            {reasonCodes && reasonCodes.length > 0 && (
              <div className="flex flex-wrap gap-1.5 pt-1">
                {reasonCodes.map((code) => (
                  <span
                    key={code}
                    className="rounded bg-white/80 px-2 py-0.5 font-mono text-[11px] text-slate-700 ring-1 ring-slate-300/70"
                  >
                    {code}
                  </span>
                ))}
              </div>
            )}
          </div>
          {showDetailLink && (
            <Link
              href={`/runs/${runId}`}
              className="inline-flex items-center gap-1.5 rounded-lg bg-white px-3 py-2 text-xs font-semibold text-slate-800 shadow-sm ring-1 ring-slate-300 hover:bg-slate-50"
            >
              View Full Run Audit
              <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          )}
        </div>
      </div>

      {/* Generated Follow-Up Message */}
      {followUpMessage && (
        <div className="rounded-xl border border-amber-200 bg-white p-5 shadow-sm">
          <div className="flex items-center gap-2 text-sm font-semibold text-slate-900 mb-2">
            <MessageSquare className="h-4 w-4 text-amber-600" />
            Generated Vendor Follow-Up Message
          </div>
          <p className="text-sm text-slate-700 bg-slate-50 rounded-lg p-3.5 border border-slate-200">
            {followUpMessage}
          </p>
        </div>
      )}

      {/* Ordered Workflow Stages */}
      <div className="rounded-xl border border-slate-200 bg-white shadow-sm overflow-hidden">
        <div className="px-5 py-4 border-b border-slate-200 flex items-center justify-between">
          <div>
            <h3 className="text-sm font-semibold text-slate-900">
              Backend Processing Stages
            </h3>
            <p className="text-xs text-slate-500">
              Actual stage results executed and persisted by the Go API
            </p>
          </div>
          <span className="text-xs font-mono text-slate-400">
            Run {runId.slice(0, 8)}
          </span>
        </div>
        <div className="divide-y divide-slate-100">
          {stages.map((st) => (
            <div
              key={st.order}
              className="px-5 py-3.5 flex items-start gap-3.5 hover:bg-slate-50/60"
            >
              <div className="mt-0.5">
                <StageIcon status={st.status} />
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-sm font-medium text-slate-900">
                    {STAGE_LABELS[st.name] || `${st.order}. ${st.name}`}
                  </span>
                  <StageBadge status={st.status} />
                </div>
                <p className="text-sm text-slate-600 mt-0.5">{st.message}</p>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* AI Document Extraction Panel */}
      {aiExtraction && (
        <div className="rounded-xl border border-slate-200 bg-white shadow-sm overflow-hidden">
          <div className="px-5 py-4 border-b border-slate-200 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Sparkles className="h-4 w-4 text-indigo-600" />
              <h3 className="text-sm font-semibold text-slate-900">
                AI Document Extraction (Advisory Only)
              </h3>
            </div>
            <div className="flex items-center gap-2">
              {aiExtraction.model && (
                <span className="text-xs font-mono text-slate-500 bg-slate-100 px-2 py-0.5 rounded">
                  {aiExtraction.model}
                </span>
              )}
              <AIStatusBadge status={aiExtraction.status} />
            </div>
          </div>

          <div className="p-5 space-y-4">
            {aiExtraction.status !== "COMPLETED" && (
              <div className="rounded-lg border border-amber-200 bg-amber-50 p-3.5 text-sm text-amber-900">
                <span className="font-semibold">Notice:</span>{" "}
                {aiExtraction.error_message ||
                  `AI extraction status is ${aiExtraction.status}. Deterministic validation continued without AI approval.`}
              </div>
            )}

            {aiExtraction.fields_extracted &&
              aiExtraction.fields_extracted.length > 0 && (
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-sm">
                    <thead>
                      <tr className="border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
                        <th className="pb-2 pr-4">Field</th>
                        <th className="pb-2 pr-4">Extracted Value</th>
                        <th className="pb-2 pr-4">Source Document</th>
                        <th className="pb-2">Confidence</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {aiExtraction.fields_extracted.map((f, idx) => (
                        <tr key={`${f.field}-${idx}`}>
                          <td className="py-2 pr-4 font-mono text-xs text-slate-700">
                            {f.field}
                          </td>
                          <td className="py-2 pr-4 font-medium text-slate-900">
                            {f.value}
                          </td>
                          <td className="py-2 pr-4 text-xs text-slate-600">
                            {f.source_document}
                          </td>
                          <td className="py-2 text-xs">
                            <span
                              className={`rounded px-1.5 py-0.5 font-medium ${
                                f.confidence === "LOW"
                                  ? "bg-amber-50 text-amber-700"
                                  : "bg-emerald-50 text-emerald-700"
                              }`}
                            >
                              {f.confidence}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

            {aiExtraction.discrepancies &&
              aiExtraction.discrepancies.length > 0 && (
                <div className="space-y-2">
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-amber-700">
                    Discrepancies Flagged for Review
                  </h4>
                  {aiExtraction.discrepancies.map((d, idx) => (
                    <div
                      key={idx}
                      className="rounded-lg border border-amber-200 bg-amber-50/70 p-3 text-sm text-amber-900"
                    >
                      <div className="font-medium">{d.message}</div>
                      <div className="text-xs text-amber-800 mt-1">
                        Submitted: <span className="font-mono">{d.submitted_value}</span>{" "}
                        | Extracted: <span className="font-mono">{d.extracted_value}</span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
          </div>
        </div>
      )}
    </div>
  );
}
