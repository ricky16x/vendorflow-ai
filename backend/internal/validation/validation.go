package validation

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"

	"github.com/vendorflow-ai/backend/internal/models"
)

var (
	inGSTINRegex = regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z]{1}[1-9A-Z]{1}Z[0-9A-Z]{1}$`)
	usEINRegex   = regexp.MustCompile(`^[0-9]{2}-?[0-9]{7}$`)
	gbVATRegex   = regexp.MustCompile(`^(GB)?([0-9]{9}([0-9]{3})?|[A-Z]{2}[0-9]{3}|[0-9]{10})$`)
	deVATRegex   = regexp.MustCompile(`^DE[0-9]{9}$`)
	sgUENRegex   = regexp.MustCompile(`^([0-9]{8,9}[A-Z]|T[0-9]{2}[A-Z]{2}[0-9]{4}[A-Z])$`)
	caBNRegex    = regexp.MustCompile(`^[0-9]{9}(RC|RT|RP|RM)[0-9]{4}$`)
	auABNRegex   = regexp.MustCompile(`^[0-9]{11}$`)
	genericTaxID = regexp.MustCompile(`^[A-Z0-9\-]{5,25}$`)
)

// ValidateRequestShape performs basic HTTP request validation (returns 400-level errors for malformed requests).
func ValidateRequestShape(req models.VendorSubmissionRequest) error {
	if strings.TrimSpace(req.CompanyName) == "" {
		return fmt.Errorf("company_name is required")
	}
	if strings.TrimSpace(req.Email) != "" {
		if _, err := mail.ParseAddress(strings.TrimSpace(req.Email)); err != nil {
			return fmt.Errorf("email format is invalid")
		}
	}
	country := strings.ToUpper(strings.TrimSpace(req.Country))
	if country != "" && len(country) != 2 {
		return fmt.Errorf("country must be a 2-letter ISO code")
	}
	for _, doc := range req.Documents {
		if doc.DocumentType != string(models.DocCompanyRegistration) && doc.DocumentType != string(models.DocTaxCertificate) {
			return fmt.Errorf("unsupported document_type: %s", doc.DocumentType)
		}
		if doc.MimeType != "" && strings.ToLower(strings.TrimSpace(doc.MimeType)) != "application/pdf" {
			return fmt.Errorf("only application/pdf documents are supported, got %s", doc.MimeType)
		}
	}
	return nil
}

// CheckRequiredFields checks whether all mandatory onboarding fields are present.
func CheckRequiredFields(req models.VendorSubmissionRequest) (models.StageResult, []string) {
	var missing []string
	if strings.TrimSpace(req.CompanyName) == "" {
		missing = append(missing, "company_name")
	}
	if strings.TrimSpace(req.ContactPerson) == "" {
		missing = append(missing, "contact_person")
	}
	if strings.TrimSpace(req.Email) == "" {
		missing = append(missing, "email")
	} else if _, err := mail.ParseAddress(strings.TrimSpace(req.Email)); err != nil {
		missing = append(missing, "valid_email")
	}
	if len(strings.TrimSpace(req.Country)) != 2 {
		missing = append(missing, "country")
	}
	if strings.TrimSpace(req.TaxID) == "" {
		missing = append(missing, "tax_id")
	}
	if strings.TrimSpace(req.BankAccountHolder) == "" {
		missing = append(missing, "bank_account_holder")
	}

	if len(missing) > 0 {
		return models.StageResult{
			Order:   2,
			Name:    "required_fields",
			Status:  models.StageFail,
			Message: fmt.Sprintf("Missing or invalid required fields: %s.", strings.Join(missing, ", ")),
			Details: map[string]any{"missing_fields": missing},
		}, missing
	}

	return models.StageResult{
		Order:   2,
		Name:    "required_fields",
		Status:  models.StagePass,
		Message: "All required vendor and banking fields are present.",
	}, nil
}

// CheckDocuments verifies that both mandatory PDFs (company_registration and tax_certificate) are present.
func CheckDocuments(docs []models.DocumentInput) (models.StageResult, []string) {
	hasCompanyReg := false
	hasTaxCert := false
	var invalidDocs []string

	for _, d := range docs {
		mime := strings.ToLower(strings.TrimSpace(d.MimeType))
		if mime != "application/pdf" {
			invalidDocs = append(invalidDocs, fmt.Sprintf("%s (%s)", d.FileName, d.MimeType))
			continue
		}
		if strings.TrimSpace(d.StoragePath) == "" {
			invalidDocs = append(invalidDocs, fmt.Sprintf("%s (missing storage path)", d.FileName))
			continue
		}
		switch d.DocumentType {
		case string(models.DocCompanyRegistration):
			hasCompanyReg = true
		case string(models.DocTaxCertificate):
			hasTaxCert = true
		default:
			invalidDocs = append(invalidDocs, fmt.Sprintf("%s (unknown type %s)", d.FileName, d.DocumentType))
		}
	}

	if len(invalidDocs) > 0 {
		return models.StageResult{
			Order:   3,
			Name:    "documents",
			Status:  models.StageFail,
			Message: fmt.Sprintf("Invalid document submission: %s.", strings.Join(invalidDocs, ", ")),
			Details: map[string]any{"invalid_documents": invalidDocs},
		}, invalidDocs
	}

	var missing []string
	if !hasCompanyReg {
		missing = append(missing, "company_registration")
	}
	if !hasTaxCert {
		missing = append(missing, "tax_certificate")
	}

	if len(missing) > 0 {
		friendly := make([]string, 0, len(missing))
		for _, m := range missing {
			if m == "tax_certificate" {
				friendly = append(friendly, "tax registration certificate")
			} else {
				friendly = append(friendly, "company registration document")
			}
		}
		return models.StageResult{
			Order:   3,
			Name:    "documents",
			Status:  models.StageWarning,
			Message: fmt.Sprintf("Missing required supporting document(s): %s.", strings.Join(friendly, ", ")),
			Details: map[string]any{"missing_documents": missing},
		}, missing
	}

	return models.StageResult{
		Order:   3,
		Name:    "documents",
		Status:  models.StagePass,
		Message: "Both required PDF documents (company registration and tax certificate) are present.",
		Details: map[string]any{"document_count": len(docs)},
	}, nil
}

// CheckTaxIDFormat validates the tax ID against configured country-specific rules.
func CheckTaxIDFormat(country, taxID string) (models.StageResult, bool) {
	c := strings.ToUpper(strings.TrimSpace(country))
	t := strings.ToUpper(strings.TrimSpace(taxID))

	if t == "" {
		return models.StageResult{
			Order:   5,
			Name:    "tax_id_format",
			Status:  models.StageFail,
			Message: "Tax identification number is empty.",
			Details: map[string]any{"country": c},
		}, false
	}

	var valid bool
	var rule string

	switch c {
	case "IN":
		valid = inGSTINRegex.MatchString(t)
		rule = "India GSTIN (15-character alphanumeric, e.g. 27ABCDE1234F1Z5)"
	case "US":
		valid = usEINRegex.MatchString(t)
		rule = "US EIN (9 digits, e.g. 12-3456789)"
	case "GB":
		valid = gbVATRegex.MatchString(t)
		rule = "UK VAT/UTR format"
	case "DE":
		valid = deVATRegex.MatchString(t)
		rule = "Germany USt-IdNr (DE followed by 9 digits)"
	case "SG":
		valid = sgUENRegex.MatchString(t)
		rule = "Singapore UEN format"
	case "CA":
		valid = caBNRegex.MatchString(t)
		rule = "Canada Business Number (9 digits + program account)"
	case "AU":
		valid = auABNRegex.MatchString(t)
		rule = "Australia ABN (11 digits)"
	default:
		valid = genericTaxID.MatchString(t)
		rule = "Generic alphanumeric tax ID (5-25 characters)"
	}

	if !valid {
		return models.StageResult{
			Order:   5,
			Name:    "tax_id_format",
			Status:  models.StageWarning,
			Message: fmt.Sprintf("Tax ID %q does not match the configured format for %s (%s).", t, c, rule),
			Details: map[string]any{"country": c, "expected_rule": rule},
		}, false
	}

	return models.StageResult{
		Order:   5,
		Name:    "tax_id_format",
		Status:  models.StagePass,
		Message: fmt.Sprintf("Tax ID matches the configured %s format (%s).", c, rule),
		Details: map[string]any{"country": c, "rule": rule},
	}, true
}

// NormalizeCompanyName conservatively normalizes case, punctuation, whitespace, and common legal suffixes.
func NormalizeCompanyName(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	// Replace punctuation with spaces
	var b strings.Builder
	for _, r := range lower {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	tokens := strings.Fields(b.String())

	// Strip trailing legal suffixes
	suffixes := map[string]bool{
		"pvt": true, "private": true, "ltd": true, "limited": true,
		"llc": true, "inc": true, "incorporated": true, "corp": true,
		"corporation": true, "gmbh": true, "plc": true, "llp": true,
		"co": true, "company": true, "pty": true,
	}
	for len(tokens) > 1 && suffixes[tokens[len(tokens)-1]] {
		tokens = tokens[:len(tokens)-1]
	}
	return strings.Join(tokens, " ")
}

// CheckNameMatch compares legal company name and bank account holder name conservatively.
func CheckNameMatch(companyName, bankAccountHolder string) (models.StageResult, bool) {
	cRaw := strings.TrimSpace(companyName)
	bRaw := strings.TrimSpace(bankAccountHolder)

	if cRaw == "" || bRaw == "" {
		return models.StageResult{
			Order:   6,
			Name:    "name_match",
			Status:  models.StageWarning,
			Message: "Cannot compare names because company name or bank account holder is missing.",
		}, false
	}

	if strings.EqualFold(cRaw, bRaw) {
		return models.StageResult{
			Order:   6,
			Name:    "name_match",
			Status:  models.StagePass,
			Message: "Legal company name and bank account holder name match exactly.",
		}, true
	}

	normCompany := NormalizeCompanyName(cRaw)
	normBank := NormalizeCompanyName(bRaw)

	if normCompany != "" && normCompany == normBank {
		return models.StageResult{
			Order:   6,
			Name:    "name_match",
			Status:  models.StagePass,
			Message: "Legal company name and bank account holder name match after conservative suffix/punctuation normalization.",
			Details: map[string]any{"normalized_company": normCompany, "normalized_bank_holder": normBank},
		}, true
	}

	return models.StageResult{
		Order:   6,
		Name:    "name_match",
		Status:  models.StageWarning,
		Message: fmt.Sprintf("Bank account holder name %q differs from legal company name %q and requires manual verification.", bRaw, cRaw),
		Details: map[string]any{
			"company_name":           cRaw,
			"bank_account_holder":    bRaw,
			"normalized_company":     normCompany,
			"normalized_bank_holder": normBank,
		},
	}, false
}

// CompareExtractedFields compares Gemini-extracted fields against submitted form values.
func CompareExtractedFields(req models.VendorSubmissionRequest, extracted []models.ExtractedField) []models.Discrepancy {
	var discrepancies []models.Discrepancy
	for _, f := range extracted {
		val := strings.TrimSpace(f.Value)
		if val == "" {
			continue
		}
		switch f.Field {
		case "legal_company_name":
			if NormalizeCompanyName(val) != NormalizeCompanyName(req.CompanyName) {
				discrepancies = append(discrepancies, models.Discrepancy{
					Field:          "company_name",
					SubmittedValue: req.CompanyName,
					ExtractedValue: val,
					SourceDocument: f.SourceDocument,
					Severity:       "WARNING",
					Message:        fmt.Sprintf("Document (%s) lists company name %q, which differs from submitted %q.", f.SourceDocument, val, req.CompanyName),
				})
			}
		case "tax_id":
			normSub := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(req.TaxID), "-", ""))
			normExt := strings.ToUpper(strings.ReplaceAll(val, "-", ""))
			if normSub != normExt {
				discrepancies = append(discrepancies, models.Discrepancy{
					Field:          "tax_id",
					SubmittedValue: req.TaxID,
					ExtractedValue: val,
					SourceDocument: f.SourceDocument,
					Severity:       "WARNING",
					Message:        fmt.Sprintf("Document (%s) lists tax ID %q, which differs from submitted %q.", f.SourceDocument, val, req.TaxID),
				})
			}
		}
	}
	return discrepancies
}
