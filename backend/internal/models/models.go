package models

import (
	"strings"
	"time"
)

// DecisionStatus represents the final onboarding decision.
type DecisionStatus string

const (
	DecisionApproved DecisionStatus = "APPROVED"
	DecisionPending  DecisionStatus = "PENDING"
	DecisionRejected DecisionStatus = "REJECTED"
)

// StageStatus represents the outcome of a single workflow stage.
type StageStatus string

const (
	StagePass    StageStatus = "PASS"
	StageFail    StageStatus = "FAIL"
	StageWarning StageStatus = "WARNING"
	StageSkipped StageStatus = "SKIPPED"
)

// AIExtractionStatus represents the outcome of Gemini document extraction.
type AIExtractionStatus string

const (
	AIStatusCompleted       AIExtractionStatus = "COMPLETED"
	AIStatusUnavailable     AIExtractionStatus = "UNAVAILABLE"
	AIStatusInvalidResponse AIExtractionStatus = "INVALID_RESPONSE"
	AIStatusSkipped         AIExtractionStatus = "SKIPPED"
)

// DocumentType enumerates supported vendor document categories.
type DocumentType string

const (
	DocCompanyRegistration DocumentType = "company_registration"
	DocTaxCertificate      DocumentType = "tax_certificate"
)

// DocumentInput is the document metadata sent in POST /api/v1/vendors.
type DocumentInput struct {
	DocumentType string `json:"document_type"`
	StoragePath  string `json:"storage_path"`
	FileName     string `json:"file_name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes,omitempty"`
}

// VendorSubmissionRequest is the JSON payload for POST /api/v1/vendors.
type VendorSubmissionRequest struct {
	CompanyName        string          `json:"company_name"`
	ContactPerson      string          `json:"contact_person"`
	Email              string          `json:"email"`
	Country            string          `json:"country"`
	TaxID              string          `json:"tax_id"`
	RegistrationNumber string          `json:"registration_number,omitempty"`
	BankAccountHolder  string          `json:"bank_account_holder"`
	BankAccountNumber  string          `json:"bank_account_number"`
	Documents          []DocumentInput `json:"documents"`
}

// Vendor represents a persisted vendor record (never stores full bank account number).
type Vendor struct {
	ID                 string         `json:"id"`
	CompanyName        string         `json:"company_name"`
	ContactPerson      string         `json:"contact_person"`
	Email              string         `json:"email"`
	Country            string         `json:"country"`
	TaxID              string         `json:"tax_id"`
	RegistrationNumber string         `json:"registration_number,omitempty"`
	BankAccountHolder  string         `json:"bank_account_holder"`
	BankAccountMasked  string         `json:"bank_account_masked"`
	Status             DecisionStatus `json:"status"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

// VendorDocument represents a persisted document linked to a vendor.
type VendorDocument struct {
	ID           string    `json:"id"`
	VendorID     string    `json:"vendor_id"`
	DocumentType string    `json:"document_type"`
	StoragePath  string    `json:"storage_path"`
	FileName     string    `json:"file_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

// StageResult represents a single workflow stage outcome.
type StageResult struct {
	Order   int            `json:"order"`
	Name    string         `json:"name"`
	Status  StageStatus    `json:"status"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// ExtractedField represents a single field extracted by Gemini from a PDF.
type ExtractedField struct {
	Field          string `json:"field"`
	Value          string `json:"value"`
	SourceDocument string `json:"source_document"`
	Confidence     string `json:"confidence"`
	Evidence       string `json:"evidence,omitempty"`
	Page           int    `json:"page,omitempty"`
}

// Discrepancy represents a mismatch between submitted form data and AI-extracted PDF data.
type Discrepancy struct {
	Field          string `json:"field"`
	SubmittedValue string `json:"submitted_value"`
	ExtractedValue string `json:"extracted_value"`
	SourceDocument string `json:"source_document"`
	Severity       string `json:"severity"`
	Message        string `json:"message"`
}

// AIExtractionResult holds structured Gemini extraction output, usage metrics, and status.
type AIExtractionResult struct {
	Status             AIExtractionStatus `json:"status"`
	Provider           string             `json:"provider"`
	Model              string             `json:"model"`
	DocumentsProcessed int                `json:"documents_processed"`
	CacheHits          int                `json:"cache_hits"`
	InputTokens        int                `json:"input_tokens"`
	OutputTokens       int                `json:"output_tokens"`
	DurationMs         int64              `json:"duration_ms"`
	Attempts           int                `json:"attempts"`
	DocumentHashes     []string           `json:"document_hashes,omitempty"`
	FieldsExtracted    []ExtractedField   `json:"fields_extracted"`
	Discrepancies      []Discrepancy      `json:"discrepancies"`
	UncertainFields    []string           `json:"uncertain_fields,omitempty"`
	ErrorMessage       string             `json:"error_message,omitempty"`
	ExtractedAt        time.Time          `json:"extracted_at"`
}

// DocumentExtractionCache represents a persisted, content-hashed PDF extraction result.
type DocumentExtractionCache struct {
	DocumentHash         string             `json:"document_hash"`
	Model                string             `json:"model"`
	Status               AIExtractionStatus `json:"status"`
	FieldsExtracted      []ExtractedField   `json:"extracted_fields"`
	ExtractionConfidence string             `json:"extraction_confidence"`
	InputTokens          int                `json:"input_tokens"`
	OutputTokens         int                `json:"output_tokens"`
	DurationMs           int64              `json:"duration_ms"`
	Attempts             int                `json:"attempts"`
	ErrorMessage         string             `json:"error_message,omitempty"`
	CreatedAt            time.Time          `json:"created_at"`
}

// ProcessingRun represents a persisted onboarding run.
type ProcessingRun struct {
	ID              string         `json:"id"`
	VendorID        string         `json:"vendor_id"`
	Status          DecisionStatus `json:"status"`
	Summary         string         `json:"summary"`
	NextAction      string         `json:"next_action"`
	FollowUpMessage string         `json:"follow_up_message,omitempty"`
	ReasonCodes     []string       `json:"reason_codes"`
	StartedAt       time.Time      `json:"started_at"`
	CompletedAt     *time.Time     `json:"completed_at,omitempty"`
}

// AuditEvent represents an immutable audit log entry for a run.
type AuditEvent struct {
	ID        string         `json:"id"`
	RunID     string         `json:"run_id"`
	EventType string         `json:"event_type"`
	Message   string         `json:"message"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// VendorSubmissionResponse is returned by POST /api/v1/vendors.
type VendorSubmissionResponse struct {
	VendorID        string              `json:"vendor_id"`
	RunID           string              `json:"run_id"`
	Status          DecisionStatus      `json:"status"`
	Summary         string              `json:"summary"`
	Stages          []StageResult       `json:"stages"`
	NextAction      string              `json:"next_action"`
	FollowUpMessage string              `json:"follow_up_message,omitempty"`
	ReasonCodes     []string            `json:"reason_codes"`
	AIExtraction    *AIExtractionResult `json:"ai_extraction,omitempty"`
}

// VendorListItem is returned in GET /api/v1/vendors.
type VendorListItem struct {
	ID                string             `json:"id"`
	LatestRunID       string             `json:"latest_run_id,omitempty"`
	CompanyName       string             `json:"company_name"`
	Email             string             `json:"email"`
	Country           string             `json:"country"`
	Status            DecisionStatus     `json:"status"`
	AIStatus          AIExtractionStatus `json:"ai_status,omitempty"`
	Summary           string             `json:"summary,omitempty"`
	BankAccountMasked string             `json:"bank_account_masked,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
}

// VendorListResponse is the paginated response for GET /api/v1/vendors.
type VendorListResponse struct {
	Items    []VendorListItem `json:"items"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int              `json:"total"`
}

// AIUsageSummary aggregates Gemini token consumption and cache reuse for the dashboard.
type AIUsageSummary struct {
	TotalExtractions  int `json:"total_extractions"`
	CacheHits         int `json:"cache_hits"`
	TotalInputTokens  int `json:"total_input_tokens"`
	TotalOutputTokens int `json:"total_output_tokens"`
}

// DashboardMetrics is returned by GET /api/v1/dashboard/metrics.
type DashboardMetrics struct {
	Total    int             `json:"total"`
	Approved int             `json:"approved"`
	Pending  int             `json:"pending"`
	Rejected int             `json:"rejected"`
	AIUsage  *AIUsageSummary `json:"ai_usage,omitempty"`
}

// RunDetailResponse is returned by GET /api/v1/runs/:id.
type RunDetailResponse struct {
	Run          ProcessingRun       `json:"run"`
	Vendor       Vendor              `json:"vendor"`
	Documents    []VendorDocument    `json:"documents"`
	Stages       []StageResult       `json:"stages"`
	AIExtraction *AIExtractionResult `json:"ai_extraction,omitempty"`
	AuditEvents  []AuditEvent        `json:"audit_events"`
}

// MaskBankAccount returns only the last 4 characters prefixed with ****, never exposing full numbers.
func MaskBankAccount(raw string) (last4 string, masked string) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", ""
	}
	if len(cleaned) <= 4 {
		return cleaned, "****" + cleaned
	}
	l4 := cleaned[len(cleaned)-4:]
	return l4, "****" + l4
}
