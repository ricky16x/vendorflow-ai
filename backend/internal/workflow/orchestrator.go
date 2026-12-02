package workflow

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vendorflow-ai/backend/internal/ai"
	"github.com/vendorflow-ai/backend/internal/decision"
	"github.com/vendorflow-ai/backend/internal/models"
	"github.com/vendorflow-ai/backend/internal/repository"
	"github.com/vendorflow-ai/backend/internal/storage"
	"github.com/vendorflow-ai/backend/internal/validation"
)

// Orchestrator executes the 8-stage vendor onboarding pipeline and persists results.
type Orchestrator struct {
	store     repository.Store
	storage   storage.DocumentStorage
	extractor ai.DocumentExtractor
}

func NewOrchestrator(store repository.Store, storeStorage storage.DocumentStorage, extractor ai.DocumentExtractor) *Orchestrator {
	return &Orchestrator{
		store:     store,
		storage:   storeStorage,
		extractor: extractor,
	}
}

// ProcessSubmission runs all validation, AI extraction, decision, and persistence stages synchronously.
func (o *Orchestrator) ProcessSubmission(ctx context.Context, req models.VendorSubmissionRequest) (*models.VendorSubmissionResponse, error) {
	now := time.Now().UTC()
	vendorID := uuid.NewString()
	runID := uuid.NewString()

	var stages []models.StageResult
	var auditEvents []models.AuditEvent

	addAudit := func(eventType, msg string, meta map[string]any) {
		auditEvents = append(auditEvents, models.AuditEvent{
			ID:        uuid.NewString(),
			RunID:     runID,
			EventType: eventType,
			Message:   msg,
			Metadata:  meta,
			CreatedAt: time.Now().UTC(),
		})
	}

	// Stage 1: Submission received
	stages = append(stages, models.StageResult{
		Order:   1,
		Name:    "submission_received",
		Status:  models.StagePass,
		Message: fmt.Sprintf("Vendor onboarding submission received for %s.", strings.TrimSpace(req.CompanyName)),
		Details: map[string]any{"vendor_id": vendorID, "run_id": runID},
	})
	addAudit("SUBMISSION_RECEIVED", "Vendor onboarding submission received.", map[string]any{"company_name": req.CompanyName})

	// Stage 2: Required-field validation
	reqStage, missingFields := validation.CheckRequiredFields(req)
	stages = append(stages, reqStage)
	addAudit("REQUIRED_FIELDS_CHECKED", reqStage.Message, reqStage.Details)

	// Stage 3: Document presence/type validation
	docStage, docIssues := validation.CheckDocuments(req.Documents)
	stages = append(stages, docStage)
	addAudit("DOCUMENTS_CHECKED", docStage.Message, docStage.Details)

	var missingDocs, invalidDocs []string
	if docStage.Status == models.StageFail {
		invalidDocs = docIssues
	} else if docStage.Status == models.StageWarning {
		missingDocs = docIssues
	}

	// Stage 4: AI document extraction (advisory only)
	var payloads []ai.DocumentPayload
	if o.storage != nil {
		for _, d := range req.Documents {
			if strings.ToLower(strings.TrimSpace(d.MimeType)) == "application/pdf" && strings.TrimSpace(d.StoragePath) != "" {
				data, err := o.storage.Read(ctx, d.StoragePath)
				if err == nil && len(data) > 0 {
					payloads = append(payloads, ai.DocumentPayload{
						DocumentType: d.DocumentType,
						FileName:     d.FileName,
						Data:         data,
					})
				}
			}
		}
	}

	var aiResult *models.AIExtractionResult
	if o.extractor != nil {
		aiResult = o.extractor.Extract(ctx, payloads)
	} else {
		aiResult = &models.AIExtractionResult{
			Status:       models.AIStatusUnavailable,
			Provider:     "google_gemini",
			ErrorMessage: "AI extractor not configured.",
			ExtractedAt:  time.Now().UTC(),
		}
	}

	if aiResult.Status == models.AIStatusCompleted {
		aiResult.Discrepancies = validation.CompareExtractedFields(req, aiResult.FieldsExtracted)
	}

	var aiStage models.StageResult
	switch aiResult.Status {
	case models.AIStatusCompleted:
		if len(aiResult.Discrepancies) > 0 {
			aiStage = models.StageResult{
				Order:   4,
				Name:    "ai_extraction",
				Status:  models.StageWarning,
				Message: fmt.Sprintf("Gemini extracted %d field(s) across %d document(s) and flagged %d discrepancy(ies).", len(aiResult.FieldsExtracted), aiResult.DocumentsProcessed, len(aiResult.Discrepancies)),
				Details: map[string]any{"model": aiResult.Model, "discrepancies": len(aiResult.Discrepancies)},
			}
		} else {
			aiStage = models.StageResult{
				Order:   4,
				Name:    "ai_extraction",
				Status:  models.StagePass,
				Message: fmt.Sprintf("Gemini extracted %d field(s) across %d document(s) with no discrepancies.", len(aiResult.FieldsExtracted), aiResult.DocumentsProcessed),
				Details: map[string]any{"model": aiResult.Model, "documents_processed": aiResult.DocumentsProcessed},
			}
		}
	case models.AIStatusSkipped:
		aiStage = models.StageResult{
			Order:   4,
			Name:    "ai_extraction",
			Status:  models.StageSkipped,
			Message: aiResult.ErrorMessage,
		}
	default:
		aiStage = models.StageResult{
			Order:   4,
			Name:    "ai_extraction",
			Status:  models.StageWarning,
			Message: fmt.Sprintf("AI extraction %s (%s). Continuing with deterministic validation.", aiResult.Status, aiResult.ErrorMessage),
			Details: map[string]any{"ai_status": aiResult.Status},
		}
	}
	stages = append(stages, aiStage)
	addAudit("AI_EXTRACTION_FINISHED", aiStage.Message, map[string]any{"status": aiResult.Status, "model": aiResult.Model})

	// Stage 5: Country-specific tax ID format validation
	taxStage, taxValid := validation.CheckTaxIDFormat(req.Country, req.TaxID)
	stages = append(stages, taxStage)
	addAudit("TAX_ID_VALIDATED", taxStage.Message, taxStage.Details)

	// Stage 6: Company name vs bank account holder comparison
	nameStage, nameMatched := validation.CheckNameMatch(req.CompanyName, req.BankAccountHolder)
	stages = append(stages, nameStage)
	addAudit("NAME_MATCH_CHECKED", nameStage.Message, nameStage.Details)

	// Stage 7: Duplicate detection
	dupMatch, err := o.store.FindDuplicateVendor(ctx, req.Email, req.TaxID, req.CompanyName)
	if err != nil {
		return nil, err
	}
	var dupStage models.StageResult
	if dupMatch.Found {
		dupStage = models.StageResult{
			Order:   7,
			Name:    "duplicate_check",
			Status:  models.StageWarning,
			Message: dupMatch.Reason,
			Details: map[string]any{"duplicate_vendor_id": dupMatch.Match.ID},
		}
	} else {
		dupStage = models.StageResult{
			Order:   7,
			Name:    "duplicate_check",
			Status:  models.StagePass,
			Message: "No matching duplicate vendor found.",
		}
	}
	stages = append(stages, dupStage)
	addAudit("DUPLICATE_CHECKED", dupStage.Message, dupStage.Details)

	// Stage 8: Decision generation & persistence
	decOut := decision.Evaluate(decision.Input{
		MissingFields:    missingFields,
		MissingDocuments: missingDocs,
		InvalidDocuments: invalidDocs,
		TaxIDValid:       taxValid,
		NameMatched:      nameMatched,
		DuplicateFound:   dupMatch.Found,
		DuplicateReason:  dupMatch.Reason,
		AIExtraction:     aiResult,
	})

	stages = append(stages, models.StageResult{
		Order:   8,
		Name:    "decision_generation",
		Status:  models.StagePass,
		Message: fmt.Sprintf("Decision generated: %s. %s", decOut.Status, decOut.Summary),
		Details: map[string]any{"decision": decOut.Status, "reason_codes": decOut.ReasonCodes},
	})
	addAudit("DECISION_GENERATED", fmt.Sprintf("Final decision: %s", decOut.Status), map[string]any{"reason_codes": decOut.ReasonCodes})

	_, maskedBank := models.MaskBankAccount(req.BankAccountNumber)
	completedAt := time.Now().UTC()

	vendor := models.Vendor{
		ID:                 vendorID,
		CompanyName:        strings.TrimSpace(req.CompanyName),
		ContactPerson:      strings.TrimSpace(req.ContactPerson),
		Email:              strings.TrimSpace(req.Email),
		Country:            strings.ToUpper(strings.TrimSpace(req.Country)),
		TaxID:              strings.ToUpper(strings.TrimSpace(req.TaxID)),
		RegistrationNumber: strings.TrimSpace(req.RegistrationNumber),
		BankAccountHolder:  strings.TrimSpace(req.BankAccountHolder),
		BankAccountMasked:  maskedBank,
		Status:             decOut.Status,
		CreatedAt:          now,
		UpdatedAt:          completedAt,
	}

	var docs []models.VendorDocument
	for _, d := range req.Documents {
		docs = append(docs, models.VendorDocument{
			ID:           uuid.NewString(),
			VendorID:     vendorID,
			DocumentType: d.DocumentType,
			StoragePath:  d.StoragePath,
			FileName:     d.FileName,
			MimeType:     d.MimeType,
			SizeBytes:    d.SizeBytes,
			UploadedAt:   now,
		})
	}

	run := models.ProcessingRun{
		ID:              runID,
		VendorID:        vendorID,
		Status:          decOut.Status,
		Summary:         decOut.Summary,
		NextAction:      decOut.NextAction,
		FollowUpMessage: decOut.FollowUpMessage,
		ReasonCodes:     decOut.ReasonCodes,
		StartedAt:       now,
		CompletedAt:     &completedAt,
	}

	bundle := repository.SubmissionBundle{
		Vendor:       vendor,
		Documents:    docs,
		Run:          run,
		Stages:       stages,
		AIExtraction: aiResult,
		AuditEvents:  auditEvents,
	}

	if err := o.store.SaveSubmissionResult(ctx, bundle); err != nil {
		return nil, err
	}

	return &models.VendorSubmissionResponse{
		VendorID:        vendorID,
		RunID:           runID,
		Status:          decOut.Status,
		Summary:         decOut.Summary,
		Stages:          stages,
		NextAction:      decOut.NextAction,
		FollowUpMessage: decOut.FollowUpMessage,
		ReasonCodes:     decOut.ReasonCodes,
		AIExtraction:    aiResult,
	}, nil
}
