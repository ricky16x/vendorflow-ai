package ai

import (
	"bytes"
	"context"
	"crypto/sha256"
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

// DocumentPayload represents an uploaded PDF ready for local text extraction and Groq AI extraction.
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

// ExtractionSchemaResponse is the compact JSON schema expected from Groq.
type ExtractionSchemaResponse struct {
	DocumentType         string               `json:"document_type"`
	LegalCompanyName     *string              `json:"legal_company_name"`
	TaxID                *string              `json:"tax_id"`
	RegistrationNumber   *string              `json:"registration_number"`
	RegistrationDate     *string              `json:"registration_date"`
	IssuingAuthority     *string              `json:"issuing_authority"`
	Evidence             []ExtractionEvidence `json:"evidence"`
	ExtractionConfidence string               `json:"extraction_confidence"`
}

// ExtractionEvidence holds a brief evidence snippet and page reference.
type ExtractionEvidence struct {
	Field string `json:"field"`
	Text  string `json:"text"`
	Page  int    `json:"page"`
}

type inFlightCall struct {
	wg  sync.WaitGroup
	res *models.DocumentExtractionCache
	err error
}

// GroqExtractor calls Groq's OpenAI-compatible chat completions API from the Go backend only.
type GroqExtractor struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
	cache      ExtractionCache
	sem        chan struct{}

	mu       sync.Mutex
	inFlight map[string]*inFlightCall
}

// NewGroqExtractor creates a GroqExtractor with concurrency limiting and in-flight deduplication.
func NewGroqExtractor(apiKey, model string, cache ...ExtractionCache) *GroqExtractor {
	var c ExtractionCache
	if len(cache) > 0 {
		c = cache[0]
	}
	return &GroqExtractor{
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		baseURL:    "https://api.groq.com/openai/v1",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		cache:      c,
		sem:        make(chan struct{}, 2), // limit to 2 concurrent Groq requests
		inFlight:   make(map[string]*inFlightCall),
	}
}

// NewGroqExtractorWithEndpoint allows overriding baseURL for unit tests.
func NewGroqExtractorWithEndpoint(apiKey, model, baseURL string, cache ...ExtractionCache) *GroqExtractor {
	g := NewGroqExtractor(apiKey, model, cache...)
	g.baseURL = strings.TrimRight(baseURL, "/")
	return g
}

// ComputeDocumentHash returns the lowercase hex SHA-256 hash of a PDF's bytes.
func ComputeDocumentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (g *GroqExtractor) Extract(ctx context.Context, docs []DocumentPayload) *models.AIExtractionResult {
	start := time.Now()
	res := &models.AIExtractionResult{
		Provider:        "groq",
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
		res.ErrorMessage = "GROQ_API_KEY is not configured; continuing with deterministic validation."
		return res
	}

	if g.model == "" {
		res.Status = models.AIStatusUnavailable
		res.ErrorMessage = "GROQ_MODEL is not configured; continuing with deterministic validation."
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

		// 2. Extract PDF text locally before calling Groq (Groq chat completions does not accept raw PDFs)
		pdfText, err := ExtractPDFText(doc.Data)
		if err != nil {
			lastErr = err.Error()
			continue
		}

		// 3. Deduplicate concurrent in-flight requests for the exact same document hash + model
		entry, err := g.extractDeduplicated(ctx, docHash, doc, pdfText)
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

func (g *GroqExtractor) extractDeduplicated(ctx context.Context, docHash string, doc DocumentPayload, pdfText string) (*models.DocumentExtractionCache, error) {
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

	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	case <-ctx.Done():
		call.err = ctx.Err()
		return nil, call.err
	}

	entry, err := g.extractSingleWithRetry(ctx, docHash, doc, pdfText)
	call.res = entry
	call.err = err

	if g.cache != nil && entry != nil && entry.Status == models.AIStatusCompleted {
		_ = g.cache.SaveDocumentExtraction(ctx, *entry)
	}
	return entry, err
}

func (g *GroqExtractor) extractSingleWithRetry(ctx context.Context, docHash string, doc DocumentPayload, pdfText string) (*models.DocumentExtractionCache, error) {
	const maxAttempts = 2 // 1 initial + at most 1 retry per document
	start := time.Now()
	var totalIn, totalOut int
	var lastStatus models.AIExtractionStatus
	var lastErr error
	attempts := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		attempts++
		parsed, usage, status, retryable, retryAfter, err := g.callGroq(ctx, pdfText)
		totalIn += usage.PromptTokens
		totalOut += usage.CompletionTokens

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
	CompletionTokens int
}

func (g *GroqExtractor) callGroq(ctx context.Context, pdfText string) (*ExtractionSchemaResponse, tokenUsage, models.AIExtractionStatus, bool, time.Duration, error) {
	systemPrompt := `Extract vendor fields as compact JSON:
{"document_type":"company_registration|tax_certificate|unknown","legal_company_name":string|null,"tax_id":string|null,"registration_number":string|null,"registration_date":string|null,"issuing_authority":string|null,"evidence":[{"field":string,"text":string,"page":number}],"extraction_confidence":"HIGH|MEDIUM|LOW"}
Use null if absent. Do not guess.`

	payload := map[string]any{
		"model": g.model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": pdfText},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.0,
		"max_tokens":      600,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, err
	}

	url := fmt.Sprintf("%s/chat/completions", g.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, 0, fmt.Errorf("groq request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, 0, fmt.Errorf("failed reading groq response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := parseRetryDelay(resp.Header.Get("Retry-After"), respBody)
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, retryAfter, fmt.Errorf("groq rate limit or quota exceeded (429)")
	}
	if resp.StatusCode >= 500 && resp.StatusCode <= 599 {
		retryAfter := parseRetryDelay(resp.Header.Get("Retry-After"), respBody)
		return nil, tokenUsage{}, models.AIStatusUnavailable, true, retryAfter, fmt.Errorf("groq service error (%d)", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, fmt.Errorf("groq non-retryable API error (%d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, tokenUsage{}, models.AIStatusUnavailable, false, 0, fmt.Errorf("groq API error (%d)", resp.StatusCode)
	}

	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, tokenUsage{}, models.AIStatusInvalidResponse, false, 0, fmt.Errorf("invalid groq envelope JSON: %w", err)
	}

	usage := tokenUsage{
		PromptTokens:     apiResp.Usage.PromptTokens,
		CompletionTokens: apiResp.Usage.CompletionTokens,
	}

	if len(apiResp.Choices) == 0 || strings.TrimSpace(apiResp.Choices[0].Message.Content) == "" {
		return nil, usage, models.AIStatusInvalidResponse, false, 0, fmt.Errorf("groq returned no choice content")
	}

	rawJSON := strings.TrimSpace(apiResp.Choices[0].Message.Content)
	parsed, status, err := ParseAndValidateExtractionJSON(rawJSON)
	return parsed, usage, status, false, 0, err
}

// ParseAndValidateExtractionJSON strictly validates the compact structured JSON output.
func ParseAndValidateExtractionJSON(raw string) (*ExtractionSchemaResponse, models.AIExtractionStatus, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed ExtractionSchemaResponse
	dec := json.NewDecoder(strings.NewReader(cleaned))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&parsed); err != nil {
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("AI output failed schema validation: %w", err)
	}

	switch parsed.DocumentType {
	case "company_registration", "tax_certificate", "unknown":
	default:
		return nil, models.AIStatusInvalidResponse, fmt.Errorf("AI output returned invalid document_type %q", parsed.DocumentType)
	}

	return &parsed, models.AIStatusCompleted, nil
}

func schemaToFields(parsed *ExtractionSchemaResponse, sourceDoc string) []models.ExtractedField {
	conf := normalizeConfidence(parsed.ExtractionConfidence)
	evidenceMap := make(map[string]ExtractionEvidence)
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
