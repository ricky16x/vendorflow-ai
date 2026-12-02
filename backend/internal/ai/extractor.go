package ai

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vendorflow-ai/backend/internal/models"
)

// DocumentPayload represents an uploaded PDF ready for AI extraction.
type DocumentPayload struct {
	DocumentType string
	FileName     string
	Data         []byte
	ForceRetry   bool
}

// DocumentExtractor defines the provider boundary for PDF structured extraction.
type DocumentExtractor interface {
	Extract(ctx context.Context, docs []DocumentPayload) *models.AIExtractionResult
}

// ExtractionCache persists and retrieves per-document extraction results by content hash.
type ExtractionCache interface {
	GetCachedDocumentExtraction(ctx context.Context, docHash, model string) (*models.DocumentExtractionCache, error)
	SaveDocumentExtraction(ctx context.Context, entry models.DocumentExtractionCache) error
}

// GeminiSchemaResponse is the compact JSON schema expected from Gemini.
type GeminiSchemaResponse struct {
	DocumentType         string           `json:"document_type"`
	LegalCompanyName     *string          `json:"legal_company_name"`
	TaxID                *string          `json:"tax_id"`
	RegistrationNumber   *string          `json:"registration_number"`
	RegistrationDate     *string          `json:"registration_date"`
	IssuingAuthority     *string          `json:"issuing_authority"`
	Evidence             []GeminiEvidence `json:"evidence"`
	ExtractionConfidence string           `json:"extraction_confidence"`
}

// GeminiEvidence holds a brief evidence snippet and page reference.
type GeminiEvidence struct {
	Field string `json:"field"`
	Text  string `json:"text"`
	Page  int    `json:"page"`
}

type inFlightCall struct {
	wg  sync.WaitGroup
	res *models.DocumentExtractionCache
	err error
}

// GeminiExtractor calls the Google Gemini Developer API from the Go backend only.
type GeminiExtractor struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
	cache      ExtractionCache
	sem        chan struct{}

	mu       sync.Mutex
	inFlight map[string]*inFlightCall
}

// NewGeminiExtractor creates a GeminiExtractor with concurrency limiting and in-flight deduplication.
func NewGeminiExtractor(apiKey, model string, cache ...ExtractionCache) *GeminiExtractor {
	var c ExtractionCache
	if len(cache) > 0 {
		c = cache[0]
	}
	return &GeminiExtractor{
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		baseURL:    "https://generativelanguage.googleapis.com/v1beta",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		cache:      c,
		sem:        make(chan struct{}, 2), // limit to 2 concurrent Gemini requests
		inFlight:   make(map[string]*inFlightCall),
	}
}

// NewGeminiExtractorWithEndpoint allows overriding baseURL for unit tests.
func NewGeminiExtractorWithEndpoint(apiKey, model, baseURL string, cache ...ExtractionCache) *GeminiExtractor {
	g := NewGeminiExtractor(apiKey, model, cache...)
	g.baseURL = strings.TrimRight(baseURL, "/")
	return g
}

// ComputeDocumentHash returns the lowercase hex SHA-256 hash of a PDF's bytes.
func ComputeDocumentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (g *GeminiExtractor) Extract(ctx context.Context, docs []DocumentPayload) *models.AIExtractionResult {
	start := time.Now()
	res := &models.AIExtractionResult{
		Provider:        "google_gemini",
		Model:           g.model,
		FieldsExtracted: []models.ExtractedField{},
		Discrepancies:   []models.Discrepancy{},
		ExtractedAt:     start.UTC(),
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
		docHash := ComputeDocumentHash(doc.Data)
		res.DocumentHashes = append(res.DocumentHashes, docHash)

		// 1. Check persisted cache for idempotency unless explicit retry requested
		if !doc.ForceRetry && g.cache != nil {
			if cached, err := g.cache.GetCachedDocumentExtraction(ctx, docHash, g.model); err == nil && cached != nil && cached.Status == models.AIStatusCompleted {
				res.DocumentsProcessed++
				res.CacheHits++
				for _, f := range cached.FieldsExtracted {
					fCopy := f
					fCopy.SourceDocument = doc.DocumentType
					res.FieldsExtracted = append(res.FieldsExtracted, fCopy)
				}
				continue
			}
		}

		// 2. Deduplicate concurrent in-flight requests for the exact same document hash + model
		entry, err := g.extractDeduplicated(ctx, docHash, doc)
		if entry != nil {
			res.InputTokens += entry.InputTokens
			res.OutputTokens += entry.OutputTokens
			res.Attempts += entry.Attempts
		}
		if err != nil || entry == nil || entry.Status != models.AIStatusCompleted {
			if err != nil {
				lastErr = err.Error()
			} else if entry != nil {
				lastErr = entry.ErrorMessage
			}
			if entry != nil && entry.Status == models.AIStatusInvalidResponse {
				anyInvalid = true
			}
			continue
		}

		res.DocumentsProcessed++
		for _, f := range entry.FieldsExtracted {
			fCopy := f
			fCopy.SourceDocument = doc.DocumentType
			res.FieldsExtracted = append(res.FieldsExtracted, fCopy)
		}
	}

	res.DurationMs = time.Since(start).Milliseconds()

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

func (g *GeminiExtractor) extractDeduplicated(ctx context.Context, docHash string, doc DocumentPayload) (*models.DocumentExtractionCache, error) {
	key := docHash + ":" + g.model

	g.mu.Lock()
	if call, exists := g.inFlight[key]; exists {
		g.mu.Unlock()
		call.wg.Wait()
		return call.res, call.err
	}
	call := &inFlightCall{}
	call.wg.Add(1)
	g.inFlight[key] = call
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		delete(g.inFlight, key)
		g.mu.Unlock()
		call.wg.Done()
	}()

	// Acquire bounded concurrency semaphore
	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	case <-ctx.Done():
		call.err = ctx.Err()
		return nil, call.err
	}

	entry, err := g.extractSingleWithRetry(ctx, docHash, doc)
	call.res = entry
	call.err = err

	if g.cache != nil && entry != nil && entry.Status == models.AIStatusCompleted {
		_ = g.cache.SaveDocumentExtraction(ctx, *entry)
	}
	return entry, err
}

func (g *GeminiExtractor) extractSingleWithRetry(ctx context.Context, docHash string, doc DocumentPayload) (*models.DocumentExtractionCache, error) {
	const maxAttempts = 2 // 1 initial + at most 1 retry per document
	start := time.Now()
	var totalIn, totalOut int
	var lastStatus models.AIExtractionStatus
	var lastErr error
	attempts := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		attempts++
		parsed, usage, status, retryable, retryAfter, err := g.callGemini(ctx, doc)
		totalIn += usage.PromptTokens
		totalOut += usage.CandidatesTokens

		if err == nil {
			fields := schemaToFields(parsed, doc.DocumentType)
			return &models.DocumentExtractionCache{
				DocumentHash:         docHash,
				Model:                g.model,
				Status:               models.AIStatusCompleted,
				FieldsExtracted:      fields,
				ExtractionConfidence: normalizeConfidence(parsed.ExtractionConfidence),
				InputTokens:          totalIn,
				OutputTokens:         totalOut,
				DurationMs:           time.Since(start).Milliseconds(),
				Attempts:             attempts,
				CreatedAt:            time.Now().UTC(),
			}, nil
		}

		lastStatus = status
		lastErr = err

		// Do not retry non-retryable errors (400, 401/403, 404, INVALID_RESPONSE)
		if !retryable || attempt == maxAttempts-1 {
			break
		}

		wait := computeBackoff(attempt, retryAfter)
		select {
		case <-ctx.Done():
			return &models.DocumentExtractionCache{
				DocumentHash: docHash,
				Model:        g.model,
				Status:       models.AIStatusUnavailable,
				InputTokens:  totalIn,
				OutputTokens: totalOut,
				DurationMs:   time.Since(start).Milliseconds(),
				Attempts:     attempts,
				ErrorMessage: ctx.Err().Error(),
				CreatedAt:    time.Now().UTC(),
			}, ctx.Err()
		case <-time.After(wait):
		}
	}

	errMsg := ""
	if lastErr != nil {
		errMsg = lastErr.Error()
	}
	return &models.DocumentExtractionCache{
		DocumentHash: docHash,
		Model:        g.model,
		Status:       lastStatus,
		InputTokens:  totalIn,
		OutputTokens: totalOut,
		DurationMs:   time.Since(start).Milliseconds(),
		Attempts:     attempts,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now().UTC(),
	}, lastErr
}

type tokenUsage struct {
	PromptTokens     int
	CandidatesTokens int
}

func (g *GeminiExtractor) callGemini(ctx context.Context, doc DocumentPayload) (*GeminiSchemaResponse, tokenUsage, models.AIExtractionStatus, bool, time.Duration, error) {
	// Concise prompt to minimize input tokens; strict compact JSON output.
	prompt := `Extract vendor fields from the PDF as compact JSON:
{"document_type":"company_registration|tax_certificate|unknown","legal_company_name":string|null,"tax_id":string|null,"registration_number":string|null,"registration_date":string|null,"issuing_authority":string|null,"evidence":[{"field":string,"text":string,"page":number}],"extraction_confidence":"HIGH|MEDIUM|LOW"}
Use null if absent. Do not guess.`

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
			"temperature":      0.0,
			"maxOutputTokens":  320,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.baseURL, g.model, g.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, 0, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, 0, fmt.Errorf("failed reading gemini response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := parseRetryDelay(resp.Header.Get("Retry-After"), respBody)
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, retryAfter, fmt.Errorf("gemini rate limit or quota exceeded (429)")
	}
	if resp.StatusCode == http.StatusServiceUnavailable {
		retryAfter := parseRetryDelay(resp.Header.Get("Retry-After"), respBody)
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, retryAfter, fmt.Errorf("gemini service unavailable (503)")
	}
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound {
		// Never retry invalid request or auth/model errors
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, fmt.Errorf("gemini non-retryable API error (%d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, fmt.Errorf("gemini API error (%d)", resp.StatusCode)
	}

	var apiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount     int `json:"promptTokenCount"`
			CandidatesTokenCount int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}

	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, tokenUsage{}, models.AIStatusInvalidResponse, false, 0, fmt.Errorf("invalid gemini envelope JSON: %w", err)
	}

	usage := tokenUsage{
		PromptTokens:     apiResp.UsageMetadata.PromptTokenCount,
		CandidatesTokens: apiResp.UsageMetadata.CandidatesTokenCount,
	}

	if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
		return nil, usage, models.AIStatusInvalidResponse, false, 0, fmt.Errorf("gemini returned no candidate content")
	}

	rawJSON := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
	parsed, status, err := ParseAndValidateGeminiJSON(rawJSON)
	return parsed, usage, status, false, 0, err
}

// ParseAndValidateGeminiJSON strictly validates Gemini's compact structured JSON output.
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

func schemaToFields(parsed *GeminiSchemaResponse, sourceDoc string) []models.ExtractedField {
	conf := normalizeConfidence(parsed.ExtractionConfidence)
	evidenceMap := make(map[string]GeminiEvidence)
	for _, ev := range parsed.Evidence {
		evidenceMap[ev.Field] = ev
	}

	var out []models.ExtractedField
	appendField := func(fieldName string, val *string) {
		if val == nil || strings.TrimSpace(*val) == "" {
			return
		}
		ev := evidenceMap[fieldName]
		out = append(out, models.ExtractedField{
			Field:          fieldName,
			Value:          strings.TrimSpace(*val),
			SourceDocument: sourceDoc,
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
	return out
}

func normalizeConfidence(c string) string {
	switch strings.ToUpper(strings.TrimSpace(c)) {
	case "HIGH", "MEDIUM", "LOW":
		return strings.ToUpper(strings.TrimSpace(c))
	default:
		return "MEDIUM"
	}
}

func parseRetryDelay(retryAfterHeader string, body []byte) time.Duration {
	if retryAfterHeader != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(retryAfterHeader)); err == nil && secs > 0 {
			d := time.Duration(secs) * time.Second
			if d > 5*time.Second {
				return 5 * time.Second
			}
			return d
		}
	}
	var errBody struct {
		Error struct {
			Details []struct {
				RetryDelay string `json:"retryDelay"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &errBody) == nil {
		for _, det := range errBody.Error.Details {
			if det.RetryDelay != "" {
				if d, err := time.ParseDuration(det.RetryDelay); err == nil && d > 0 {
					if d > 5*time.Second {
						return 5 * time.Second
					}
					return d
				}
			}
		}
	}
	return 0
}

func computeBackoff(attempt int, serverSuggested time.Duration) time.Duration {
	if serverSuggested > 0 {
		return serverSuggested
	}
	base := 800 * time.Millisecond * time.Duration(1<<attempt)
	jitter := time.Duration(rand.Intn(350)) * time.Millisecond
	d := base + jitter
	if d > 5*time.Second {
		return 5 * time.Second
	}
	return d
}
