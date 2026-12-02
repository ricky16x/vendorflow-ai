export type DecisionStatus = "APPROVED" | "PENDING" | "REJECTED";
export type StageStatus = "PASS" | "FAIL" | "WARNING" | "SKIPPED";
export type AIExtractionStatus = "COMPLETED" | "UNAVAILABLE" | "INVALID_RESPONSE" | "SKIPPED";

export interface DocumentInput {
  document_type: "company_registration" | "tax_certificate";
  storage_path: string;
  file_name: string;
  mime_type: string;
  size_bytes?: number;
}

export interface VendorSubmissionRequest {
  company_name: string;
  contact_person: string;
  email: string;
  country: string;
  tax_id: string;
  registration_number?: string;
  bank_account_holder: string;
  bank_account_number: string;
  documents: DocumentInput[];
}

export interface StageResult {
  order: number;
  name: string;
  status: StageStatus;
  message: string;
  details?: Record<string, unknown>;
}

export interface ExtractedField {
  field: string;
  value: string;
  source_document: string;
  confidence: string;
  evidence?: string;
  page?: number;
}

export interface Discrepancy {
  field: string;
  submitted_value: string;
  extracted_value: string;
  source_document: string;
  severity: string;
  message: string;
}

export interface AIExtractionResult {
  status: AIExtractionStatus;
  provider: string;
  model: string;
  documents_processed: number;
  cache_hits?: number;
  input_tokens?: number;
  output_tokens?: number;
  duration_ms?: number;
  attempts?: number;
  fields_extracted: ExtractedField[];
  discrepancies: Discrepancy[];
  uncertain_fields?: string[];
  error_message?: string;
  extracted_at: string;
}

export interface VendorSubmissionResponse {
  vendor_id: string;
  run_id: string;
  status: DecisionStatus;
  summary: string;
  stages: StageResult[];
  next_action: string;
  follow_up_message?: string;
  reason_codes: string[];
  ai_extraction?: AIExtractionResult;
}

export interface VendorListItem {
  id: string;
  latest_run_id?: string;
  company_name: string;
  email: string;
  country: string;
  status: DecisionStatus;
  ai_status?: AIExtractionStatus;
  summary?: string;
  bank_account_masked?: string;
  created_at: string;
}

export interface VendorListResponse {
  items: VendorListItem[];
  page: number;
  page_size: number;
  total: number;
}

export interface AIUsageSummary {
  total_extractions: number;
  cache_hits: number;
  total_input_tokens: number;
  total_output_tokens: number;
}

export interface DashboardMetrics {
  total: number;
  approved: number;
  pending: number;
  rejected: number;
  ai_usage?: AIUsageSummary;
}

export interface Vendor {
  id: string;
  company_name: string;
  contact_person: string;
  email: string;
  country: string;
  tax_id: string;
  registration_number?: string;
  bank_account_holder: string;
  bank_account_masked: string;
  status: DecisionStatus;
  created_at: string;
  updated_at: string;
}

export interface VendorDocument {
  id: string;
  vendor_id: string;
  document_type: string;
  storage_path: string;
  file_name: string;
  mime_type: string;
  size_bytes: number;
  uploaded_at: string;
}

export interface ProcessingRun {
  id: string;
  vendor_id: string;
  status: DecisionStatus;
  summary: string;
  next_action: string;
  follow_up_message?: string;
  reason_codes: string[];
  started_at: string;
  completed_at?: string;
}

export interface AuditEvent {
  id: string;
  run_id: string;
  event_type: string;
  message: string;
  metadata?: Record<string, unknown>;
  created_at: string;
}

export interface RunDetailResponse {
  run: ProcessingRun;
  vendor: Vendor;
  documents: VendorDocument[];
  stages: StageResult[];
  ai_extraction?: AIExtractionResult;
  audit_events: AuditEvent[];
}
