package decision

import (
	"strings"
	"testing"

	"github.com/vendorflow-ai/backend/internal/models"
)

func TestEvaluateDecisions(t *testing.T) {
	// 1. Happy path -> APPROVED
	out := Evaluate(Input{
		TaxIDValid:  true,
		NameMatched: true,
	})
	if out.Status != models.DecisionApproved {
		t.Fatalf("expected APPROVED, got %s", out.Status)
	}

	// 2. Missing tax certificate -> PENDING with specific follow-up
	out = Evaluate(Input{
		MissingDocuments: []string{"tax_certificate"},
		TaxIDValid:       true,
		NameMatched:      true,
	})
	if out.Status != models.DecisionPending {
		t.Fatalf("expected PENDING, got %s", out.Status)
	}
	if !strings.Contains(strings.ToLower(out.FollowUpMessage), "tax registration certificate") {
		t.Fatalf("expected follow-up message to mention tax registration certificate, got %q", out.FollowUpMessage)
	}

	// 3. Name mismatch -> PENDING
	out = Evaluate(Input{
		TaxIDValid:  true,
		NameMatched: false,
	})
	if out.Status != models.DecisionPending {
		t.Fatalf("expected PENDING for name mismatch, got %s", out.Status)
	}

	// 4. Invalid document type -> REJECTED
	out = Evaluate(Input{
		InvalidDocuments: []string{"malware.exe (application/octet-stream)"},
	})
	if out.Status != models.DecisionRejected {
		t.Fatalf("expected REJECTED for invalid document, got %s", out.Status)
	}
}
