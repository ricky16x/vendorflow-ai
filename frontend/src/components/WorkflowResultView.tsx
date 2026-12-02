"use client";

import React from "react";
import Link from "next/link";
import {
  CheckCircle2,
  AlertTriangle,
  XCircle,
  SkipForward,
  Cpu,
  ArrowRight,
  MessageSquare,
  Copy,
} from "lucide-react";
import type { AIExtractionResult, DecisionStatus, StageResult } from "@/lib/types";
import { AIStatusBadge, DecisionBadge, StageBadge } from "./StatusBadge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "./ui/Card";
import { Button } from "./ui/Button";
import { useToast } from "./ui/Toast";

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
  submission_received: "Submission Received",
  required_fields: "Required Fields Validation",
  documents: "Supporting Document Check",
  ai_extraction: "Groq AI Document Extraction",
  tax_id_format: "Country Tax ID Validation",
  name_match: "Company vs. Bank Account Holder",
  duplicate_check: "Duplicate Vendor Detection",
  decision_generation: "Deterministic Decision & Persistence",
};

function StageIcon({ status }: { status: StageResult["status"] }) {
  switch (status) {
    case "PASS":
      return <CheckCircle2 className="h-4 w-4 text-emerald-600 flex-shrink-0" />;
    case "WARNING":
      return <AlertTriangle className="h-4 w-4 text-amber-600 flex-shrink-0" />;
    case "FAIL":
      return <XCircle className="h-4 w-4 text-rose-600 flex-shrink-0" />;
    default:
      return <SkipForward className="h-4 w-4 text-zinc-400 flex-shrink-0" />;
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
  const { showToast } = useToast();

  const accentBorder =
    status === "APPROVED"
      ? "border-l-4 border-l-emerald-500"
      : status === "PENDING"
      ? "border-l-4 border-l-amber-500"
      : "border-l-4 border-l-rose-500";

  const copyFollowUp = () => {
    if (!followUpMessage) return;
    navigator.clipboard.writeText(followUpMessage);
    showToast("Follow-up message copied to clipboard");
  };

  return (
    <div className="space-y-5">
      {/* Decision Summary Card */}
      <Card className={accentBorder}>
        <CardContent className="space-y-3">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center gap-2.5">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                  Final Decision
                </span>
                <DecisionBadge status={status} />
              </div>
              <p className="text-[15px] font-semibold text-zinc-900 dark:text-zinc-100 leading-snug">
                {summary}
              </p>
              <p className="text-xs text-zinc-600 dark:text-zinc-400">
                <span className="font-semibold text-zinc-800 dark:text-zinc-200">Next action:</span>{" "}
                {nextAction}
              </p>
              {reasonCodes && reasonCodes.length > 0 && (
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {reasonCodes.map((code) => (
                    <span
                      key={code}
                      className="rounded-md bg-zinc-100 dark:bg-zinc-800 px-2 py-0.5 font-mono text-[11px] text-zinc-700 dark:text-zinc-300 border border-zinc-200/80 dark:border-zinc-700"
                    >
                      {code}
                    </span>
                  ))}
                </div>
              )}
            </div>
            {showDetailLink && (
              <Link href={`/runs/${runId}`}>
                <Button variant="secondary" size="sm">
                  Full Audit View
                  <ArrowRight className="h-3.5 w-3.5" />
                </Button>
              </Link>
            )}
          </div>
        </CardContent>
      </Card>

      {/* Generated Follow-Up Message */}
      {followUpMessage && (
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <MessageSquare className="h-4 w-4 text-amber-600" />
              <CardTitle>Vendor Follow-Up Message</CardTitle>
            </div>
            <Button variant="ghost" size="sm" onClick={copyFollowUp}>
              <Copy className="h-3.5 w-3.5" />
              Copy
            </Button>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-zinc-700 dark:text-zinc-300 bg-zinc-50 dark:bg-zinc-950 rounded-lg p-3.5 border border-zinc-200/80 dark:border-zinc-800 leading-relaxed">
              {followUpMessage}
            </p>
          </CardContent>
        </Card>
      )}

      {/* Ordered Workflow Stages Timeline */}
      <Card className="overflow-hidden">
        <CardHeader>
          <div>
            <CardTitle>Workflow Execution Timeline</CardTitle>
            <CardDescription>
              Ordered backend stages executed and persisted to PostgreSQL
            </CardDescription>
          </div>
          <span className="text-[11px] font-mono text-zinc-400">
            Run {runId.slice(0, 8)}
          </span>
        </CardHeader>
        <div className="divide-y divide-zinc-100 dark:divide-zinc-800">
          {stages.map((st) => (
            <div
              key={st.order}
              className="px-5 py-3.5 flex items-start gap-3.5 hover:bg-zinc-50/70 dark:hover:bg-zinc-800/40 transition-colors"
            >
              <div className="mt-0.5 flex items-center justify-center h-6 w-6 rounded-full bg-zinc-50 dark:bg-zinc-950 border border-zinc-200/80 dark:border-zinc-800">
                <StageIcon status={st.status} />
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-[13px] font-medium text-zinc-900 dark:text-zinc-100">
                    <span className="text-zinc-400 dark:text-zinc-500 font-mono mr-1.5 tabular-nums">
                      0{st.order}
                    </span>
                    {STAGE_LABELS[st.name] || st.name}
                  </span>
                  <StageBadge status={st.status} />
                </div>
                <p className="text-xs text-zinc-600 dark:text-zinc-400 mt-1 leading-relaxed">
                  {st.message}
                </p>
              </div>
            </div>
          ))}
        </div>
      </Card>

      {/* AI Document Extraction Panel */}
      {aiExtraction && (
        <Card className="overflow-hidden">
          <CardHeader>
            <div className="flex items-center gap-2">
              <Cpu className="h-4 w-4 text-indigo-600" />
              <div>
                <CardTitle>AI Document Extraction (Advisory)</CardTitle>
                <CardDescription>
                  Structured fields extracted via Groq; deterministic rules govern the final decision
                </CardDescription>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {aiExtraction.model && (
                <span className="text-[11px] font-mono text-zinc-600 dark:text-zinc-300 bg-zinc-100 dark:bg-zinc-800 px-2 py-0.5 rounded border border-zinc-200/70 dark:border-zinc-700">
                  {aiExtraction.model}
                </span>
              )}
              {typeof aiExtraction.cache_hits === "number" &&
                aiExtraction.cache_hits > 0 && (
                  <span className="text-[11px] font-medium text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950/60 px-2 py-0.5 rounded border border-emerald-200/70 dark:border-emerald-800">
                    {aiExtraction.cache_hits} cache hit
                  </span>
                )}
              <AIStatusBadge status={aiExtraction.status} />
            </div>
          </CardHeader>

          <CardContent className="space-y-4">
            {aiExtraction.status !== "COMPLETED" && (
              <div className="rounded-lg border border-amber-200 dark:border-amber-800/70 bg-amber-50/70 dark:bg-amber-950/40 p-3.5 text-xs text-amber-900 dark:text-amber-200 leading-relaxed">
                <span className="font-semibold">Notice:</span>{" "}
                {aiExtraction.error_message ||
                  `AI extraction status is ${aiExtraction.status}. Deterministic validation continued without AI approval.`}
              </div>
            )}

            {(aiExtraction.input_tokens || aiExtraction.output_tokens || aiExtraction.duration_ms) ? (
              <div className="flex flex-wrap gap-4 text-[11px] text-zinc-500 dark:text-zinc-400 border-b border-zinc-100 dark:border-zinc-800 pb-3">
                <span>
                  Input tokens:{" "}
                  <strong className="font-mono text-zinc-800 dark:text-zinc-200">
                    {aiExtraction.input_tokens ?? 0}
                  </strong>
                </span>
                <span>
                  Output tokens:{" "}
                  <strong className="font-mono text-zinc-800 dark:text-zinc-200">
                    {aiExtraction.output_tokens ?? 0}
                  </strong>
                </span>
                <span>
                  Duration:{" "}
                  <strong className="font-mono text-zinc-800 dark:text-zinc-200">
                    {aiExtraction.duration_ms ?? 0} ms
                  </strong>
                </span>
              </div>
            ) : null}

            {aiExtraction.fields_extracted &&
              aiExtraction.fields_extracted.length > 0 && (
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead>
                      <tr className="border-b border-zinc-200 dark:border-zinc-800 text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                        <th className="pb-2.5 pr-4">Field</th>
                        <th className="pb-2.5 pr-4">Extracted Value</th>
                        <th className="pb-2.5 pr-4">Source</th>
                        <th className="pb-2.5">Confidence</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100 dark:divide-zinc-800">
                      {aiExtraction.fields_extracted.map((f, idx) => (
                        <tr key={`${f.field}-${idx}`}>
                          <td className="py-2.5 pr-4 font-mono text-zinc-600 dark:text-zinc-400">
                            {f.field}
                          </td>
                          <td className="py-2.5 pr-4 font-medium text-zinc-900 dark:text-zinc-100">
                            {f.value}
                          </td>
                          <td className="py-2.5 pr-4 text-zinc-500 dark:text-zinc-400">
                            {f.source_document}
                          </td>
                          <td className="py-2.5">
                            <span
                              className={`inline-flex rounded px-1.5 py-0.5 text-[11px] font-medium ${
                                f.confidence === "LOW"
                                  ? "bg-amber-50 text-amber-700 dark:bg-amber-950/60 dark:text-amber-300"
                                  : "bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300"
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
                <div className="space-y-2 pt-1">
                  <h4 className="text-[11px] font-semibold uppercase tracking-wider text-amber-700 dark:text-amber-400">
                    Discrepancies Flagged for Review
                  </h4>
                  {aiExtraction.discrepancies.map((d, idx) => (
                    <div
                      key={idx}
                      className="rounded-lg border border-amber-200 dark:border-amber-800/70 bg-amber-50/60 dark:bg-amber-950/40 p-3 text-xs text-amber-900 dark:text-amber-200"
                    >
                      <div className="font-medium">{d.message}</div>
                      <div className="text-[11px] text-amber-800 dark:text-amber-300 mt-1">
                        Submitted: <span className="font-mono">{d.submitted_value}</span>{" "}
                        | Extracted: <span className="font-mono">{d.extracted_value}</span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
