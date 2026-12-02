package workflow

import (
	"context"
	"testing"

	"github.com/vendorflow-ai/backend/internal/ai"
	"github.com/vendorflow-ai/backend/internal/models"
	"github.com/vendorflow-ai/backend/internal/repository"
	"github.com/vendorflow-ai/backend/internal/storage"
)

func TestRequiredEdgeCasesEndToEnd(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	docStore := storage.NewLocalStorage(tmpDir)

	_ = docStore.Save(ctx, "vendor-docs/company.pdf", []byte("%PDF-1.4 company"), "application/pdf")
	_ = docStore.Save(ctx, "vendor-docs/tax.pdf", []byte("%PDF-1.4 tax"), "application/pdf")

	// Use GeminiExtractor with empty key to verify deterministic checks still run cleanly when AI is unavailable
	extractor := ai.NewGeminiExtractor("", "gemini-2.5-flash")

	t.Run("Scenario 1: Happy path -> APPROVED", func(t *testing.T) {
		store := repository.NewMemoryStore()
		orch := NewOrchestrator(store, docStore, extractor)

		resp, err := orch.ProcessSubmission(ctx, models.VendorSubmissionRequest{
			CompanyName:       "Northstar Office Supplies Pvt Ltd",
			ContactPerson:     "Asha Mehta",
			Email:             "asha@northstar.test",
			Country:           "IN",
			TaxID:             "27ABCDE1234F1Z5",
			BankAccountHolder: "Northstar Office Supplies Pvt Ltd",
			BankAccountNumber: "DEMO-ACCOUNT-0001",
			Documents: []models.DocumentInput{
				{DocumentType: "company_registration", StoragePath: "vendor-docs/company.pdf", FileName: "company.pdf", MimeType: "application/pdf"},
				{DocumentType: "tax_certificate", StoragePath: "vendor-docs/tax.pdf", FileName: "tax.pdf", MimeType: "application/pdf"},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Status != models.DecisionApproved {
			t.Fatalf("expected APPROVED, got %s (%s)", resp.Status, resp.Summary)
		}
		if len(resp.Stages) != 8 {
			t.Fatalf("expected 8 stages, got %d", len(resp.Stages))
		}
	})

	t.Run("Scenario 2: Missing tax certificate -> PENDING", func(t *testing.T) {
		store := repository.NewMemoryStore()
		orch := NewOrchestrator(store, docStore, extractor)

		resp, err := orch.ProcessSubmission(ctx, models.VendorSubmissionRequest{
			CompanyName:       "BluePeak Logistics Ltd",
			ContactPerson:     "Vikram Rao",
			Email:             "vikram@bluepeak.test",
			Country:           "IN",
			TaxID:             "29ABCDE1234F1Z2",
			BankAccountHolder: "BluePeak Logistics Ltd",
			BankAccountNumber: "DEMO-ACCOUNT-0002",
			Documents: []models.DocumentInput{
				{DocumentType: "company_registration", StoragePath: "vendor-docs/company.pdf", FileName: "company.pdf", MimeType: "application/pdf"},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Status != models.DecisionPending {
			t.Fatalf("expected PENDING, got %s", resp.Status)
		}
		if resp.FollowUpMessage == "" {
			t.Fatalf("expected specific follow-up message for missing document")
		}
	})

	t.Run("Scenario 3: Bank account holder mismatch -> PENDING", func(t *testing.T) {
		store := repository.NewMemoryStore()
		orch := NewOrchestrator(store, docStore, extractor)

		resp, err := orch.ProcessSubmission(ctx, models.VendorSubmissionRequest{
			CompanyName:       "Crestline Manufacturing Inc",
			ContactPerson:     "Elena Cruz",
			Email:             "elena@crestline.test",
			Country:           "US",
			TaxID:             "12-3456789",
			BankAccountHolder: "Elena Cruz Personal Holdings",
			BankAccountNumber: "DEMO-ACCOUNT-0003",
			Documents: []models.DocumentInput{
				{DocumentType: "company_registration", StoragePath: "vendor-docs/company.pdf", FileName: "company.pdf", MimeType: "application/pdf"},
				{DocumentType: "tax_certificate", StoragePath: "vendor-docs/tax.pdf", FileName: "tax.pdf", MimeType: "application/pdf"},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Status != models.DecisionPending {
			t.Fatalf("expected PENDING, got %s", resp.Status)
		}
	})

	t.Run("Scenario 4: Invalid tax ID -> PENDING", func(t *testing.T) {
		store := repository.NewMemoryStore()
		orch := NewOrchestrator(store, docStore, extractor)

		resp, err := orch.ProcessSubmission(ctx, models.VendorSubmissionRequest{
			CompanyName:       "Horizon Traders Pvt Ltd",
			ContactPerson:     "Karan Shah",
			Email:             "karan@horizon.test",
			Country:           "IN",
			TaxID:             "BAD-TAX-123",
			BankAccountHolder: "Horizon Traders Pvt Ltd",
			BankAccountNumber: "DEMO-ACCOUNT-0004",
			Documents: []models.DocumentInput{
				{DocumentType: "company_registration", StoragePath: "vendor-docs/company.pdf", FileName: "company.pdf", MimeType: "application/pdf"},
				{DocumentType: "tax_certificate", StoragePath: "vendor-docs/tax.pdf", FileName: "tax.pdf", MimeType: "application/pdf"},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Status != models.DecisionPending {
			t.Fatalf("expected PENDING, got %s", resp.Status)
		}
	})

	t.Run("Duplicate detection -> PENDING", func(t *testing.T) {
		store := repository.NewMemoryStore()
		orch := NewOrchestrator(store, docStore, extractor)

		req := models.VendorSubmissionRequest{
			CompanyName:       "Northstar Office Supplies Pvt Ltd",
			ContactPerson:     "Asha Mehta",
			Email:             "asha@northstar.test",
			Country:           "IN",
			TaxID:             "27ABCDE1234F1Z5",
			BankAccountHolder: "Northstar Office Supplies Pvt Ltd",
			BankAccountNumber: "DEMO-ACCOUNT-0001",
			Documents: []models.DocumentInput{
				{DocumentType: "company_registration", StoragePath: "vendor-docs/company.pdf", FileName: "company.pdf", MimeType: "application/pdf"},
				{DocumentType: "tax_certificate", StoragePath: "vendor-docs/tax.pdf", FileName: "tax.pdf", MimeType: "application/pdf"},
			},
		}
		_, err := orch.ProcessSubmission(ctx, req)
		if err != nil {
			t.Fatalf("first submission failed: %v", err)
		}
		dupResp, err := orch.ProcessSubmission(ctx, req)
		if err != nil {
			t.Fatalf("second submission failed: %v", err)
		}
		if dupResp.Status != models.DecisionPending {
			t.Fatalf("expected duplicate submission to be PENDING, got %s", dupResp.Status)
		}
	})
}
