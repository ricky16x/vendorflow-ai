import React from "react";
import type { AIExtractionStatus, DecisionStatus, StageStatus } from "@/lib/types";

export function DecisionBadge({ status }: { status: DecisionStatus }) {
  const styles: Record<DecisionStatus, string> = {
    APPROVED: "bg-emerald-50 text-emerald-700 ring-emerald-600/20",
    PENDING: "bg-amber-50 text-amber-700 ring-amber-600/20",
    REJECTED: "bg-rose-50 text-rose-700 ring-rose-600/20",
  };

  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${styles[status]}`}
    >
      {status}
    </span>
  );
}

export function StageBadge({ status }: { status: StageStatus }) {
  const styles: Record<StageStatus, string> = {
    PASS: "bg-emerald-50 text-emerald-700 ring-emerald-600/20",
    WARNING: "bg-amber-50 text-amber-700 ring-amber-600/20",
    FAIL: "bg-rose-50 text-rose-700 ring-rose-600/20",
    SKIPPED: "bg-slate-100 text-slate-600 ring-slate-500/20",
  };

  return (
    <span
      className={`inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${styles[status]}`}
    >
      {status}
    </span>
  );
}

export function AIStatusBadge({ status }: { status: AIExtractionStatus }) {
  const styles: Record<AIExtractionStatus, string> = {
    COMPLETED: "bg-indigo-50 text-indigo-700 ring-indigo-600/20",
    UNAVAILABLE: "bg-amber-50 text-amber-700 ring-amber-600/20",
    INVALID_RESPONSE: "bg-rose-50 text-rose-700 ring-rose-600/20",
    SKIPPED: "bg-slate-100 text-slate-600 ring-slate-500/20",
  };

  return (
    <span
      className={`inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${styles[status]}`}
    >
      {status}
    </span>
  );
}
