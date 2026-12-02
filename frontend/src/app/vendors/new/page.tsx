"use client";

import React, { useState } from "react";
import {
  UploadCloud,
  FileCheck2,
  Loader2,
  AlertCircle,
  Sparkles,
  Trash2,
  Building2,
  Receipt,
  Landmark,
  FileText,
} from "lucide-react";
import { ApiError, submitVendor, uploadDocument } from "@/lib/api";
import { DEMO_PRESETS, type DemoPreset } from "@/lib/demoPresets";
import type { DocumentInput, VendorSubmissionResponse } from "@/lib/types";
import { WorkflowResultView } from "@/components/WorkflowResultView";
import { Button } from "@/components/ui/Button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/Card";
import { Input, Select } from "@/components/ui/Input";
import { useToast } from "@/components/ui/Toast";

const TAX_HINTS: Record<string, string> = {
  IN: "India GSTIN format (15 chars, e.g. 27ABCDE1234F1Z5)",
  US: "US EIN format (9 digits, e.g. 12-3456789)",
  GB: "UK VAT / UTR format (e.g. GB123456789)",
  DE: "Germany USt-IdNr (DE + 9 digits, e.g. DE123456789)",
  SG: "Singapore UEN format",
  CA: "Canada Business Number (9 digits + program account)",
  AU: "Australia ABN (11 digits)",
};

function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "PDF";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export default function NewVendorPage() {
  const { showToast } = useToast();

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
    showToast(`Loaded preset: ${preset.label}`);
  };

  const processFile = async (
    file: File,
    docType: "company_registration" | "tax_certificate"
  ) => {
    setError(null);
    setUploadingType(docType);
    try {
      const uploaded = await uploadDocument(file, docType);
      if (docType === "company_registration") {
        setCompanyRegDoc(uploaded);
      } else {
        setTaxCertDoc(uploaded);
      }
      showToast(`Uploaded ${uploaded.file_name}`);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`Upload failed (${err.code}): ${err.message}`);
      } else {
        setError("Failed to upload PDF. Ensure the Go backend is running.");
      }
    } finally {
      setUploadingType(null);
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
      showToast(`Onboarding completed: ${resp.status}`);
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
        <h1 className="text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
          New Vendor Onboarding
        </h1>
        <p className="text-xs text-zinc-500 dark:text-zinc-400 mt-0.5">
          Submit fictional vendor details and supporting PDFs for deterministic validation and Groq AI extraction.
        </p>
      </div>

      {/* Fictional Demo Presets */}
      <Card className="bg-zinc-50/60 dark:bg-zinc-900/60">
        <CardContent className="py-3.5 px-4 space-y-2.5">
          <div className="flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
            <Sparkles className="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
            Fictional Demo Presets
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
            {DEMO_PRESETS.map((p) => (
              <button
                key={p.id}
                type="button"
                onClick={() => applyPreset(p)}
                className="text-left rounded-lg border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-950 p-3 hover:border-zinc-400 dark:hover:border-zinc-600 hover:shadow-2xs transition-all cursor-pointer"
              >
                <div className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">
                  {p.label}
                </div>
                <div className="text-[11px] text-zinc-500 dark:text-zinc-400 mt-1 line-clamp-2">
                  {p.description}
                </div>
              </button>
            ))}
          </div>
        </CardContent>
      </Card>

      {error && (
        <div className="rounded-xl border border-rose-200 bg-rose-50/80 p-4 flex items-start gap-3 text-xs text-rose-800">
          <AlertCircle className="h-4 w-4 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>{error}</div>
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-5">
        {/* Section 1: Company Information */}
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Building2 className="h-4 w-4 text-zinc-500" />
              <div>
                <CardTitle>1. Company Information</CardTitle>
                <CardDescription>
                  Primary legal entity and procurement point of contact
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              id="company_name"
              label="Legal Company Name *"
              required
              value={companyName}
              onChange={(e) => setCompanyName(e.target.value)}
              placeholder="e.g. Northstar Office Supplies Pvt Ltd"
            />
            <Input
              id="contact_person"
              label="Contact Person *"
              required
              value={contactPerson}
              onChange={(e) => setContactPerson(e.target.value)}
              placeholder="e.g. Asha Mehta"
            />
            <Input
              id="email"
              label="Business Email *"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="e.g. asha@northstar-demo.test"
            />
            <Select
              id="country"
              label="Country *"
              value={country}
              onChange={(e) => setCountry(e.target.value)}
            >
              <option value="IN">India (IN)</option>
              <option value="US">United States (US)</option>
              <option value="GB">United Kingdom (GB)</option>
              <option value="DE">Germany (DE)</option>
              <option value="SG">Singapore (SG)</option>
              <option value="CA">Canada (CA)</option>
              <option value="AU">Australia (AU)</option>
            </Select>
          </CardContent>
        </Card>

        {/* Section 2: Tax & Registration */}
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Receipt className="h-4 w-4 text-zinc-500" />
              <div>
                <CardTitle>2. Tax &amp; Registration</CardTitle>
                <CardDescription>
                  Validated against configured country tax ID format rules
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              id="tax_id"
              label="Tax Identification Number *"
              required
              mono
              value={taxId}
              onChange={(e) => setTaxId(e.target.value)}
              placeholder="e.g. 27ABCDE1234F1Z5"
              hint={TAX_HINTS[country] || "Alphanumeric tax identifier"}
            />
            <Input
              id="reg_num"
              label="Company Registration Number"
              mono
              value={registrationNumber}
              onChange={(e) => setRegistrationNumber(e.target.value)}
              placeholder="Optional (e.g. U74999MH2020PTC123456)"
              hint="Optional corporate registration identifier"
            />
          </CardContent>
        </Card>

        {/* Section 3: Banking Information */}
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Landmark className="h-4 w-4 text-zinc-500" />
              <div>
                <CardTitle>3. Banking Details (Fictional Demo Only)</CardTitle>
                <CardDescription>
                  Account holder is compared conservatively against legal company name; account numbers are masked
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              id="bank_holder"
              label="Bank Account Holder Name *"
              required
              value={bankAccountHolder}
              onChange={(e) => setBankAccountHolder(e.target.value)}
              placeholder="e.g. Northstar Office Supplies Pvt Ltd"
            />
            <Input
              id="bank_number"
              label="Bank Account Number (Demo / Masked)"
              mono
              value={bankAccountNumber}
              onChange={(e) => setBankAccountNumber(e.target.value)}
              placeholder="e.g. DEMO-ACCT-0001"
              hint="Only the last 4 characters are persisted"
            />
          </CardContent>
        </Card>

        {/* Section 4: Supporting Documents */}
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <FileText className="h-4 w-4 text-zinc-500" />
              <div>
                <CardTitle>4. Supporting PDF Documents</CardTitle>
                <CardDescription>
                  Drag and drop or select PDF files (max 10 MB each). Stored in private Supabase Storage.
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <DocumentDropzone
              title="Company Registration Document *"
              subtitle="Certificate of incorporation or business registration"
              doc={companyRegDoc}
              uploading={uploadingType === "company_registration"}
              onFileSelect={(f) => processFile(f, "company_registration")}
              onRemove={() => setCompanyRegDoc(null)}
            />
            <DocumentDropzone
              title="Tax Registration Certificate *"
              subtitle="Official tax / GST / EIN registration PDF"
              doc={taxCertDoc}
              uploading={uploadingType === "tax_certificate"}
              onFileSelect={(f) => processFile(f, "tax_certificate")}
              onRemove={() => setTaxCertDoc(null)}
            />
          </CardContent>
        </Card>

        <div className="flex items-center justify-end gap-3">
          <Button
            type="submit"
            disabled={submitting || uploadingType !== null}
          >
            {submitting ? (
              <>
                <Loader2 className="h-4 w-4 animate-spin" />
                Executing Backend Workflow...
              </>
            ) : (
              "Submit Vendor for Onboarding"
            )}
          </Button>
        </div>
      </form>

      {/* Live Workflow Execution Result */}
      {result && (
        <div className="pt-4 border-t border-zinc-200">
          <div className="mb-4">
            <h2 className="text-base font-semibold text-zinc-900">
              Live Workflow Execution Result
            </h2>
            <p className="text-xs text-zinc-500">
              Real-time stage outcomes and decision returned by the Go API
            </p>
          </div>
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
    </div>
  );
}

function DocumentDropzone({
  title,
  subtitle,
  doc,
  uploading,
  onFileSelect,
  onRemove,
}: {
  title: string;
  subtitle: string;
  doc: DocumentInput | null;
  uploading: boolean;
  onFileSelect: (file: File) => void;
  onRemove: () => void;
}) {
  const [dragging, setDragging] = useState(false);

  const handleDrop = (e: React.DragEvent<HTMLLabelElement>) => {
    e.preventDefault();
    setDragging(false);
    const file = e.dataTransfer.files?.[0];
    if (file) onFileSelect(file);
  };

  return (
    <div className="space-y-1.5">
      <div className="text-xs font-medium text-zinc-800 dark:text-zinc-200">{title}</div>
      {doc ? (
        <div className="flex items-center justify-between gap-3 rounded-xl border border-emerald-200 dark:border-emerald-800/70 bg-emerald-50/40 dark:bg-emerald-950/30 p-3.5">
          <div className="flex items-center gap-3 min-w-0">
            <div className="h-8 w-8 rounded-lg bg-emerald-100 dark:bg-emerald-900/60 text-emerald-700 dark:text-emerald-300 flex items-center justify-center flex-shrink-0">
              <FileCheck2 className="h-4 w-4" />
            </div>
            <div className="min-w-0">
              <div className="text-xs font-semibold text-zinc-900 dark:text-zinc-100 truncate">
                {doc.file_name}
              </div>
              <div className="text-[11px] text-zinc-500 dark:text-zinc-400">
                {doc.mime_type} &middot; {formatBytes(doc.size_bytes)} &middot; Uploaded
              </div>
            </div>
          </div>
          <button
            type="button"
            onClick={onRemove}
            className="p-1.5 rounded-md text-zinc-400 hover:text-rose-600 hover:bg-white dark:hover:bg-zinc-900 transition-colors cursor-pointer"
            aria-label={`Remove ${title}`}
          >
            <Trash2 className="h-4 w-4" />
          </button>
        </div>
      ) : (
        <label
          onDragOver={(e) => {
            e.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={handleDrop}
          className={`flex flex-col items-center justify-center gap-1.5 rounded-xl border border-dashed p-5 text-center cursor-pointer transition-colors ${
            dragging
              ? "border-indigo-500 bg-indigo-50/50 dark:bg-indigo-950/30"
              : "border-zinc-300 dark:border-zinc-700 bg-zinc-50/60 dark:bg-zinc-950/60 hover:bg-zinc-50 dark:hover:bg-zinc-900 hover:border-zinc-400 dark:hover:border-zinc-600"
          }`}
        >
          {uploading ? (
            <>
              <Loader2 className="h-5 w-5 animate-spin text-indigo-600 dark:text-indigo-400" />
              <span className="text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Uploading PDF to private storage...
              </span>
            </>
          ) : (
            <>
              <UploadCloud className="h-5 w-5 text-zinc-400 dark:text-zinc-500" />
              <span className="text-xs font-medium text-zinc-700 dark:text-zinc-300">
                Drop PDF here or <span className="text-indigo-600 dark:text-indigo-400">browse</span>
              </span>
              <span className="text-[11px] text-zinc-400 dark:text-zinc-500">{subtitle}</span>
            </>
          )}
          <input
            type="file"
            accept="application/pdf,.pdf"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) onFileSelect(f);
              e.target.value = "";
            }}
            disabled={uploading}
            className="hidden"
          />
        </label>
      )}
    </div>
  );
}
