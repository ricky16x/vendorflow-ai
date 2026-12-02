package decision

import (
	"fmt"
	"strings"

	"github.com/vendorflow-ai/backend/internal/models"
)

// Input aggregates all deterministic stage checks and advisory AI extraction results.
type Input struct {
	MissingFields    []string
	MissingDocuments []string
	InvalidDocuments []string
	TaxIDValid       bool
	NameMatched      bool
	DuplicateFound   bool
	DuplicateReason  string
	AIExtraction     *models.AIExtractionResult
}

// Output holds the deterministic final decision and human-readable explanations.
type Output struct {
	Status          models.DecisionStatus
	Summary         string
	NextAction      string
	FollowUpMessage string
	ReasonCodes     []string
}

// Evaluate applies deterministic rules to produce APPROVED, PENDING, or REJECTED.
// AI extraction is advisory only and can never independently approve a vendor.
func Evaluate(in Input) Output {
	var reasonCodes []string
	var pendingReasons []string
	var followUpParts []string

	// Deterministic rejection only for clearly invalid document payload (e.g. non-PDF spoofing)
	if len(in.InvalidDocuments) > 0 {
		return Output{
			Status:          models.DecisionRejected,
			Summary:         fmt.Sprintf("Submission rejected due to invalid document(s): %s.", strings.Join(in.InvalidDocuments, ", ")),
			NextAction:      "Upload valid PDF documents for company registration and tax certificate and resubmit.",
			FollowUpMessage: fmt.Sprintf("Your vendor application was rejected because invalid document(s) were provided (%s). Please upload valid PDF files and submit again.", strings.Join(in.InvalidDocuments, ", ")),
			ReasonCodes:     []string{"INVALID_DOCUMENT_TYPE"},
		}
	}

	if len(in.MissingFields) > 0 {
		reasonCodes = append(reasonCodes, "MISSING_REQUIRED_FIELDS")
		pendingReasons = append(pendingReasons, fmt.Sprintf("missing required fields (%s)", strings.Join(in.MissingFields, ", ")))
		followUpParts = append(followUpParts, fmt.Sprintf("Please provide the missing required fields: %s.", strings.Join(in.MissingFields, ", ")))
	}

	if len(in.MissingDocuments) > 0 {
		reasonCodes = append(reasonCodes, "MISSING_DOCUMENTS")
		friendly := make([]string, 0, len(in.MissingDocuments))
		for _, d := range in.MissingDocuments {
			if d == "tax_certificate" {
				friendly = append(friendly, "tax registration certificate")
			} else {
				friendly = append(friendly, "company registration document")
			}
		}
		joined := strings.Join(friendly, " and ")
		pendingReasons = append(pendingReasons, fmt.Sprintf("missing %s", joined))
		followUpParts = append(followUpParts, fmt.Sprintf("Your vendor application is currently pending because the %s was not included. Please upload the missing document so that we can continue the verification process.", joined))
	}

	if !in.TaxIDValid {
		reasonCodes = append(reasonCodes, "INVALID_TAX_ID_FORMAT")
		pendingReasons = append(pendingReasons, "tax ID format does not match the configured country rule")
		followUpParts = append(followUpParts, "The submitted tax identification number does not match the expected format for your country. Please verify and provide a valid tax ID.")
	}

	if !in.NameMatched {
		reasonCodes = append(reasonCodes, "BANK_ACCOUNT_HOLDER_MISMATCH")
		pendingReasons = append(pendingReasons, "bank account holder name differs from the legal company name")
		followUpParts = append(followUpParts, "The bank account holder name does not match the legal company name. A procurement reviewer will verify the relationship or you may provide supporting authorization.")
	}

	if in.DuplicateFound {
		reasonCodes = append(reasonCodes, "POTENTIAL_DUPLICATE_VENDOR")
		pendingReasons = append(pendingReasons, in.DuplicateReason)
		followUpParts = append(followUpParts, "A matching vendor record already exists in our system. Our procurement team will review for duplicate onboarding.")
	}

	if in.AIExtraction != nil && len(in.AIExtraction.Discrepancies) > 0 {
		reasonCodes = append(reasonCodes, "AI_DOCUMENT_DISCREPANCY")
		pendingReasons = append(pendingReasons, fmt.Sprintf("%d document-to-form discrepancy(ies) flagged by AI extraction", len(in.AIExtraction.Discrepancies)))
		followUpParts = append(followUpParts, "Information extracted from your uploaded PDF(s) differs from the submitted form values and requires manual review.")
	}

	if len(pendingReasons) > 0 {
		return Output{
			Status:          models.DecisionPending,
			Summary:         fmt.Sprintf("Manual review required: %s.", strings.Join(pendingReasons, "; ")),
			NextAction:      buildNextAction(in),
			FollowUpMessage: strings.Join(followUpParts, " "),
			ReasonCodes:     reasonCodes,
		}
	}

	return Output{
		Status:          models.DecisionApproved,
		Summary:         "All deterministic validation checks passed. Required documents and consistent vendor details are present.",
		NextAction:      "No further action required for this preliminary review.",
		FollowUpMessage: "",
		ReasonCodes:     []string{"ALL_CHECKS_PASSED"},
	}
}

func buildNextAction(in Input) string {
	var actions []string
	if len(in.MissingDocuments) > 0 {
		for _, d := range in.MissingDocuments {
			if d == "tax_certificate" {
				actions = append(actions, "Request missing tax registration certificate from vendor")
			} else {
				actions = append(actions, "Request missing company registration document from vendor")
			}
		}
	}
	if !in.TaxIDValid {
		actions = append(actions, "Verify tax ID format with vendor")
	}
	if !in.NameMatched {
		actions = append(actions, "Manually verify bank account holder vs legal company name")
	}
	if in.DuplicateFound {
		actions = append(actions, "Review potential duplicate vendor record")
	}
	if in.AIExtraction != nil && len(in.AIExtraction.Discrepancies) > 0 {
		actions = append(actions, "Review AI-detected document discrepancies")
	}
	if len(actions) == 0 {
		return "Complete manual procurement review."
	}
	return strings.Join(actions, "; ") + "."
}
