package validation

import (
	"testing"

	"github.com/vendorflow-ai/backend/internal/models"
)

func TestCheckTaxIDFormat(t *testing.T) {
	cases := []struct {
		country string
		taxID   string
		wantOK  bool
	}{
		{"IN", "27ABCDE1234F1Z5", true},
		{"IN", "INVALID-GST", false},
		{"US", "12-3456789", true},
		{"US", "12345", false},
		{"GB", "GB123456789", true},
		{"DE", "DE123456789", true},
		{"AU", "12345678901", true},
		{"AU", "1234", false},
	}

	for _, tc := range cases {
		stage, ok := CheckTaxIDFormat(tc.country, tc.taxID)
		if ok != tc.wantOK {
			t.Errorf("CheckTaxIDFormat(%q, %q) = %v (msg: %s), want %v", tc.country, tc.taxID, ok, stage.Message, tc.wantOK)
		}
	}
}

func TestCheckNameMatch(t *testing.T) {
	cases := []struct {
		company string
		holder  string
		wantOK  bool
	}{
		{"Northstar Office Supplies Pvt Ltd", "Northstar Office Supplies Pvt Ltd", true},
		{"Northstar Office Supplies Pvt. Ltd.", "northstar office supplies private limited", true},
		{"Acme Logistics LLC", "Acme Logistics", true},
		{"Northstar Office Supplies Pvt Ltd", "Rohan Verma Personal Account", false},
	}

	for _, tc := range cases {
		_, ok := CheckNameMatch(tc.company, tc.holder)
		if ok != tc.wantOK {
			t.Errorf("CheckNameMatch(%q, %q) = %v, want %v", tc.company, tc.holder, ok, tc.wantOK)
		}
	}
}

func TestCheckDocuments(t *testing.T) {
	both := []models.DocumentInput{
		{DocumentType: "company_registration", StoragePath: "a/b.pdf", FileName: "b.pdf", MimeType: "application/pdf"},
		{DocumentType: "tax_certificate", StoragePath: "a/t.pdf", FileName: "t.pdf", MimeType: "application/pdf"},
	}
	stage, issues := CheckDocuments(both)
	if stage.Status != models.StagePass || len(issues) != 0 {
		t.Fatalf("expected PASS with no issues, got %s (%v)", stage.Status, issues)
	}

	missingTax := []models.DocumentInput{
		{DocumentType: "company_registration", StoragePath: "a/b.pdf", FileName: "b.pdf", MimeType: "application/pdf"},
	}
	stage, issues = CheckDocuments(missingTax)
	if stage.Status != models.StageWarning || len(issues) != 1 || issues[0] != "tax_certificate" {
		t.Fatalf("expected WARNING for missing tax_certificate, got %s (%v)", stage.Status, issues)
	}

	badMime := []models.DocumentInput{
		{DocumentType: "company_registration", StoragePath: "a/b.png", FileName: "b.png", MimeType: "image/png"},
	}
	stage, _ = CheckDocuments(badMime)
	if stage.Status != models.StageFail {
		t.Fatalf("expected FAIL for non-PDF document, got %s", stage.Status)
	}
}

func TestCompareExtractedFields(t *testing.T) {
	req := models.VendorSubmissionRequest{
		CompanyName: "Northstar Office Supplies Pvt Ltd",
		TaxID:       "27ABCDE1234F1Z5",
	}
	extracted := []models.ExtractedField{
		{Field: "legal_company_name", Value: "Northstar Office Supplies Private Limited", SourceDocument: "company_registration"},
		{Field: "tax_id", Value: "27ZZZZZ9999F1Z5", SourceDocument: "tax_certificate"},
	}
	disc := CompareExtractedFields(req, extracted)
	if len(disc) != 1 || disc[0].Field != "tax_id" {
		t.Fatalf("expected 1 tax_id discrepancy, got %+v", disc)
	}
}
