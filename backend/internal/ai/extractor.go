package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vendorflow-ai/backend/internal/models"
)

// DocumentPayload represents an uploaded PDF ready for AI extraction.
type DocumentPayload struct {
	DocumentType string
	FileName     string
	Data         []byte
}

// DocumentExtractor defines the provider boundary for PDF structured extraction.
type DocumentExtractor interface {
	Extract(ctx context.Context, docs []DocumentPayload) *models.AIExtractionResult
}

// GeminiSchemaResponse is the strict JSON schema expected from Gemini.
type GeminiSchemaResponse struct {
	DocumentType       string           `json:"document_type"`
	LegalCompanyName   *string          `json:"legal_company_name"`
	TaxID              *string          `json:"tax_id"`
	RegistrationNumber *string          `json:"registration_number"`
	RegistrationDate   *string          `json:"registration_date"`
	IssuingAuthority   *string          `json:"issuing_authority"`
	Evidence           []GeminiEvidence `json:"evidence"`
	UncertainFields    []string         `json:"uncertain_fields"`
}

// GeminiEvidence holds an evidence snippet and page reference.
type GeminiEvidence struct {
	Field string `json:"field"`
	Text  string `json:"text"`
	Page  int    `json:"page"`
}

// GeminiExtractor calls the Google Gemini Developer API from the Go backend only.
type GeminiExtractor struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

// NewGeminiExtractor creates a GeminiExtractor with configurable API key and model.
func NewGeminiExtractor(apiKey, model string) *GeminiExtractor {
	return &GeminiExtractor{
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		baseURL:    "https://generativelanguage.googleapis.com/v1beta",
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// NewGeminiExtractorWithEndpoint allows overriding baseURL for unit tests.
func NewGeminiExtractorWithEndpoint(apiKey, model, baseURL string) *GeminiExtractor {
	g := NewGeminiExtractor(apiKey, model)
	g.baseURL = strings.TrimRight(baseURL, "/")
	return g
}

func (g *GeminiExtractor) Extract(ctx context.Context, docs []DocumentPayload) *models.AIExtractionResult {
	now := time.Now().UTC()
	res := &models.AIExtractionResult{
		Provider:        "google_gemini",
		Model:           g.model,
		FieldsExtracted: []models.ExtractedField{},
		Discrepancies:   []models.Discrepancy{},
		ExtractedAt:     now,
	}

	if len(docs) == 0 {
		res.Status = models.AIStatusSkipped
		res.ErrorMessage = "No eligible PDF documents were available for AI extraction."
		return res
	}

	if g.apiKey == "" {
		res.Status = models.AIStatusUnavailable
		res.ErrorMessage = "GEMINI_API_KEY is not configured; continuing with deterministic validation."
		return res
	}

	if g.model == "" {
		res.Status = models.AIStatusUnavailable
		res.ErrorMessage = "GEMINI_MODEL is not configured; continuing with deterministic validation."
		return res
	}

	var anyInvalid bool
	var lastErr string

	for _, doc := range docs {
		if len(doc.Data) == 0 {
			continue
		}
		parsed, errCode, err := g.extractSingleWithRetry(ctx, doc)
		if err != nil {
			lastErr = err.Error()
			if errCode == models.AIStatusInvalidResponse {
				anyInvalid = true
			}
			continue
		}

		res.DocumentsProcessed++
		confidence := "HIGH"
		uncertainSet := make(map[string]bool)
		for _, uf := range parsed.UncertainFields {
			uncertainSet[strings.TrimSpace(uf)] = true
			res.UncertainFields = append(res.UncertainFields, uf)
		}

		evidenceMap := make(map[string]GeminiEvidence)
		for _, ev := range parsed.Evidence {
			evidenceMap[ev.Field] = ev
		}

		appendField := func(fieldName string, val *string) {
			if val == nil || strings.TrimSpace(*val) == "" {
				return
			}
			conf := confidence
			if uncertainSet[fieldName] {
				conf = "LOW"
			}
			ev := evidenceMap[fieldName]
			res.FieldsExtracted = append(res.FieldsExtracted, models.ExtractedField{
				Field:          fieldName,
				Value:          strings.TrimSpace(*val),
				SourceDocument: doc.DocumentType,
				Confidence:     conf,
				Evidence:       ev.Text,
				Page:           ev.Page,
			})
		}

		if parsed.DocumentType != "" {
			dt := parsed.DocumentType
			appendField("document_type", &dt)
		}
		appendField("legal_company_name", parsed.LegalCompanyName)
		appendField("tax_id", parsed.TaxID)
		appendField("registration_number", parsed.RegistrationNumber)
		appendField("registration_date", parsed.RegistrationDate)
		appendField("issuing_authority", parsed.IssuingAuthority)
	}

	if res.DocumentsProcessed == 0 {
		if anyInvalid {
			res.Status = models.AIStatusInvalidResponse
		} else {
			res.Status = models.AIStatusUnavailable
		}
		if lastErr == "" {
			lastErr = "No documents could be read for AI extraction."
		}
		res.ErrorMessage = lastErr
		return res
	}

	res.Status = models.AIStatusCompleted
	return res
}

func (g *GeminiExtractor) extractSingleWithRetry(ctx context.Context, doc DocumentPayload) (*GeminiSchemaResponse, models.AIExtractionStatus, error) {
	var lastStatus models.AIExtractionStatus
	var lastErr error

	for attempt := 0; attempt < 2; attempt++ {
		parsed, status, err := g.callGemini(ctx, doc)
		if err == nil {
			return parsed, models.AIStatusCompleted, nil
		}
		lastStatus = status
		lastErr = err
		if status == models.AIStatusInvalidResponse {
			return nil, status, err
		}
		// Brief backoff on transient provider errors
		select {
		case <-ctx.Done():
			return nil, models.AIStatusUnavailable, ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}
	return nil, lastStatus, lastErr
}

func (g *GeminiExtractor) callGemini(ctx context.Context, doc DocumentPayload) (*GeminiSchemaResponse, models.AIExtractionStatus, error) {
	prompt := `You are a structured document extraction assistant for vendor onboarding.
Extract fields from the attached PDF document. Return ONLY valid JSON matching this exact structure:
{
  "document_type": "company_registration" | "tax_certificate" | "unknown",
  "legal_company_name": string or null,
  "tax_id": string or null,
  "registration_number": string or null,
  "registration_date": string or null,
  "issuing_authority": string or null,
  "evidence": [{"field": string, "text": string, "page": number}],
  "uncertain_fields": [string]
}
Rules:
- Use null if a field is not present or cannot be read. Do NOT guess.
- List any unclear or low-quality fields in uncertain_fields.
- Keep evidence snippets brief.`

	payload := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]any{
					{"text": prompt},
					{
						"inline_data": map[string]any{
							"mime_type": "application/pdf",
							"data":      base64.StdEncoding.EncodeToString(doc.Data),
						},
					},
				},
			},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"temperature":      0.1,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, models.AIStatusUnavailable, err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.baseURL, g.model, g.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, models.AIStatusUnavailable, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, models.AIStatusUnavailable, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, models.AIStatusUnavailable, fmt.Errorf("failed reading gemini response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, models.AIStatusUnavailable, fmt.Errorf("gemini rate limit or quota exceeded (429)")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, models.AIStatusUnavailable, fmt.Errorf("gemini API error (%d)", resp.StatusCode)
	}

	var apiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("invalid gemini envelope JSON: %w", err)
	}
	if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("gemini returned no candidate content")
	}

	rawJSON := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
	return ParseAndValidateGeminiJSON(rawJSON)
}

// ParseAndValidateGeminiJSON strictly validates Gemini's structured JSON output.
func ParseAndValidateGeminiJSON(raw string) (*GeminiSchemaResponse, models.AIExtractionStatus, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed GeminiSchemaResponse
	dec := json.NewDecoder(strings.NewReader(cleaned))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&parsed); err != nil {
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("gemini output failed schema validation: %w", err)
	}

	switch parsed.DocumentType {
	case "company_registration", "tax_certificate", "unknown":
	default:
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("gemini output returned invalid document_type %q", parsed.DocumentType)
	}

	return &parsed, models.AIStatusCompleted, nil
}
