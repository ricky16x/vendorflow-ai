"use client";

import React, { useState } from "react";
import {
  Upload,
  FileCheck2,
  Loader2,
  AlertCircle,
  Sparkles,
  Trash2,
} from "lucide-react";
import { ApiError, submitVendor, uploadDocument } from "@/lib/api";
import { DEMO_PRESETS, type DemoPreset } from "@/lib/demoPresets";
import type { DocumentInput, VendorSubmissionResponse } from "@/lib/types";
import { WorkflowResultView } from "@/components/WorkflowResultView";

export default function NewVendorPage() {
  const [companyName, setCompanyName] = useState("");
  const [contactPerson, setContactPerson] = useState("");
  const [email, setEmail] = useState("");
  const [country, setCountry] = useState("IN");
  const [taxId, setTaxId] = useState("");
  const [registrationNumber, setRegistrationNumber] = useState("");
  const [bankAccountHolder, setBankAccountHolder] = useState("");
  const [bankAccountNumber, setBankAccountNumber] = useState("");

  const [companyRegDoc, setCompanyRegDoc] = useState<DocumentInput | null>(null);
  const [taxCertDoc, setTaxCertDoc] = useState<DocumentInput | null>(null);
  const [uploadingType, setUploadingType] = useState<string | null>(null);

  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<VendorSubmissionResponse | null>(null);

  const applyPreset = (preset: DemoPreset) => {
    setCompanyName(preset.company_name);
    setContactPerson(preset.contact_person);
    setEmail(preset.email);
    setCountry(preset.country);
    setTaxId(preset.tax_id);
    setRegistrationNumber(preset.registration_number);
    setBankAccountHolder(preset.bank_account_holder);
    setBankAccountNumber(preset.bank_account_number);
    setError(null);
    setResult(null);
  };

  const handleFileUpload = async (
    e: React.ChangeEvent<HTMLInputElement>,
    docType: "company_registration" | "tax_certificate"
  ) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setError(null);
    setUploadingType(docType);
    try {
      const uploaded = await uploadDocument(file, docType);
      if (docType === "company_registration") {
        setCompanyRegDoc(uploaded);
      } else {
        setTaxCertDoc(uploaded);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`Upload failed (${err.code}): ${err.message}`);
      } else {
        setError("Failed to upload PDF. Ensure the Go backend is running.");
      }
    } finally {
      setUploadingType(null);
      e.target.value = "";
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setResult(null);
    setSubmitting(true);

    const documents: DocumentInput[] = [];
    if (companyRegDoc) documents.push(companyRegDoc);
    if (taxCertDoc) documents.push(taxCertDoc);

    try {
      const resp = await submitVendor({
        company_name: companyName,
        contact_person: contactPerson,
        email,
        country,
        tax_id: taxId,
        registration_number: registrationNumber || undefined,
        bank_account_holder: bankAccountHolder,
        bank_account_number: bankAccountNumber,
        documents,
      });
      setResult(resp);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`${err.code}: ${err.message}`);
      } else {
        setError("Submission failed. Ensure the Go backend is running.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">
          New Vendor Onboarding
        </h1>
        <p className="text-sm text-slate-500 mt-0.5">
          Submit fictional vendor details and PDF documents for deterministic validation and Gemini extraction.
        </p>
      </div>

      {/* Fictional Demo Presets */}
      <div className="rounded-xl border border-indigo-100 bg-indigo-50/50 p-4 space-y-2.5">
        <div className="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-indigo-800">
          <Sparkles className="h-3.5 w-3.5" />
          Fictional Demo Scenario Presets
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
          {DEMO_PRESETS.map((p) => (
            <button
              key={p.id}
              type="button"
              onClick={() => applyPreset(p)}
              className="text-left rounded-lg border border-indigo-200 bg-white p-3 hover:border-indigo-400 hover:shadow-sm transition"
            >
              <div className="text-xs font-semibold text-slate-900">
                {p.label}
              </div>
              <div className="text-[11px] text-slate-500 mt-1 line-clamp-2">
                {p.description}
              </div>
            </button>
          ))}
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-200 bg-rose-50 p-4 flex items-start gap-3 text-sm text-rose-800">
          <AlertCircle className="h-5 w-5 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>{error}</div>
        </div>
      )}

      <form
        onSubmit={handleSubmit}
        className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm space-y-6"
      >
        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <Field label="Legal Company Name *" htmlFor="company_name">
            <input
              id="company_name"
              required
              value={companyName}
              onChange={(e) => setCompanyName(e.target.value)}
              placeholder="e.g. Northstar Office Supplies Pvt Ltd"
              className="input-base"
            />
          </Field>

          <Field label="Contact Person *" htmlFor="contact_person">
            <input
              id="contact_person"
              required
              value={contactPerson}
              onChange={(e) => setContactPerson(e.target.value)}
              placeholder="e.g. Asha Mehta"
              className="input-base"
            />
          </Field>

          <Field label="Business Email *" htmlFor="email">
            <input
              id="email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="e.g. asha@northstar-demo.test"
              className="input-base"
            />
          </Field>

          <Field label="Country *" htmlFor="country">
            <select
              id="country"
              value={country}
              onChange={(e) => setCountry(e.target.value)}
              className="input-base"
            >
              <option value="IN">India (IN)</option>
              <option value="US">United States (US)</option>
              <option value="GB">United Kingdom (GB)</option>
              <option value="DE">Germany (DE)</option>
              <option value="SG">Singapore (SG)</option>
              <option value="CA">Canada (CA)</option>
              <option value="AU">Australia (AU)</option>
            </select>
          </Field>

          <Field label="Tax Identification Number *" htmlFor="tax_id">
            <input
              id="tax_id"
              required
              value={taxId}
              onChange={(e) => setTaxId(e.target.value)}
              placeholder="e.g. 27ABCDE1234F1Z5"
              className="input-base font-mono"
            />
          </Field>

          <Field label="Company Registration Number" htmlFor="reg_num">
            <input
              id="reg_num"
              value={registrationNumber}
              onChange={(e) => setRegistrationNumber(e.target.value)}
              placeholder="Optional (e.g. U74999MH2020PTC123456)"
              className="input-base font-mono"
            />
          </Field>

          <Field label="Bank Account Holder Name *" htmlFor="bank_holder">
            <input
              id="bank_holder"
              required
              value={bankAccountHolder}
              onChange={(e) => setBankAccountHolder(e.target.value)}
              placeholder="e.g. Northstar Office Supplies Pvt Ltd"
              className="input-base"
            />
          </Field>

          <Field
            label="Bank Account Number (Fictional / Demo Only)"
            htmlFor="bank_number"
          >
            <input
              id="bank_number"
              value={bankAccountNumber}
              onChange={(e) => setBankAccountNumber(e.target.value)}
              placeholder="e.g. DEMO-ACCT-0001 (masked on save)"
              className="input-base font-mono"
            />
          </Field>
        </div>

        {/* Supporting PDF Uploads */}
        <div className="border-t border-slate-200 pt-5 space-y-3">
          <h2 className="text-sm font-semibold text-slate-900">
            Supporting Documents (PDF, max 10 MB)
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <DocumentUploadBox
              title="Company Registration Document"
              doc={companyRegDoc}
              uploading={uploadingType === "company_registration"}
              onUpload={(e) => handleFileUpload(e, "company_registration")}
              onRemove={() => setCompanyRegDoc(null)}
            />
            <DocumentUploadBox
              title="Tax Registration Certificate"
              doc={taxCertDoc}
              uploading={uploadingType === "tax_certificate"}
              onUpload={(e) => handleFileUpload(e, "tax_certificate")}
              onRemove={() => setTaxCertDoc(null)}
            />
          </div>
        </div>

        <div className="flex items-center justify-end gap-3 pt-2">
          <button
            type="submit"
            disabled={submitting || uploadingType !== null}
            className="inline-flex items-center gap-2 rounded-lg bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-700 disabled:opacity-50"
          >
            {submitting ? (
              <>
                <Loader2 className="h-4 w-4 animate-spin" />
                Running Backend Workflow & Gemini Extraction...
              </>
            ) : (
              "Submit Vendor for Onboarding"
            )}
          </button>
        </div>
      </form>

      {/* Live Workflow Result */}
      {result && (
        <div className="pt-2">
          <h2 className="text-lg font-bold text-slate-900 mb-4">
            Live Workflow Execution Result
          </h2>
          <WorkflowResultView
            runId={result.run_id}
            status={result.status}
            summary={result.summary}
            nextAction={result.next_action}
            followUpMessage={result.follow_up_message}
            reasonCodes={result.reason_codes}
            stages={result.stages}
            aiExtraction={result.ai_extraction}
          />
        </div>
      )}

      <style jsx>{`
        .input-base {
          width: 100%;
          border-radius: 0.5rem;
          border: 1px solid #cbd5e1;
          background-color: #ffffff;
          padding: 0.5rem 0.75rem;
          font-size: 0.875rem;
          color: #0f172a;
        }
        .input-base:focus {
          outline: 2px solid #4f46e5;
          outline-offset: -1px;
        }
      `}</style>
    </div>
  );
}

function Field({
  label,
  htmlFor,
  children,
}: {
  label: string;
  htmlFor: string;
  children: React.ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <label
        htmlFor={htmlFor}
        className="block text-xs font-semibold text-slate-700"
      >
        {label}
      </label>
      {children}
    </div>
  );
}

function DocumentUploadBox({
  title,
  doc,
  uploading,
  onUpload,
  onRemove,
}: {
  title: string;
  doc: DocumentInput | null;
  uploading: boolean;
  onUpload: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onRemove: () => void;
}) {
  return (
    <div className="rounded-lg border border-dashed border-slate-300 bg-slate-50/60 p-4">
      <div className="text-xs font-semibold text-slate-800 mb-2">{title}</div>
      {doc ? (
        <div className="flex items-center justify-between gap-2 rounded-md bg-white p-2.5 border border-emerald-200">
          <div className="flex items-center gap-2 min-w-0">
            <FileCheck2 className="h-4 w-4 text-emerald-600 flex-shrink-0" />
            <span className="text-xs font-medium text-slate-900 truncate">
              {doc.file_name}
            </span>
          </div>
          <button
            type="button"
            onClick={onRemove}
            className="text-slate-400 hover:text-rose-600 p-1"
            aria-label={`Remove ${title}`}
          >
            <Trash2 className="h-4 w-4" />
          </button>
        </div>
      ) : (
        <label className="flex cursor-pointer items-center justify-center gap-2 rounded-md bg-white px-3 py-2.5 text-xs font-medium text-slate-700 border border-slate-200 hover:bg-slate-50">
          {uploading ? (
            <>
              <Loader2 className="h-4 w-4 animate-spin text-indigo-600" />
              Uploading PDF...
            </>
          ) : (
            <>
              <Upload className="h-4 w-4 text-slate-500" />
              Choose PDF file
            </>
          )}
          <input
            type="file"
            accept="application/pdf,.pdf"
            onChange={onUpload}
            disabled={uploading}
            className="hidden"
          />
        </label>
      )}
    </div>
  );
}
