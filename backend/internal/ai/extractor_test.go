package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/vendorflow-ai/backend/internal/models"
)

type memCache struct {
	mu    sync.RWMutex
	items map[string]models.DocumentExtractionCache
}

func newMemCache() *memCache {
	return &memCache{items: make(map[string]models.DocumentExtractionCache)}
}

func (m *memCache) GetCachedDocumentExtraction(_ context.Context, docHash, model string) (*models.DocumentExtractionCache, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if v, ok := m.items[docHash+":"+model]; ok {
		c := v
		return &c, nil
	}
	return nil, nil
}

func (m *memCache) SaveDocumentExtraction(_ context.Context, entry models.DocumentExtractionCache) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[entry.DocumentHash+":"+entry.Model] = entry
	return nil
}

func TestGeminiExtractorFallbacksAndParsing(t *testing.T) {
	ctx := context.Background()
	sampleDocs := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: []byte("%PDF-1.4 demo")}}

	// 1. No documents -> SKIPPED
	ext := NewGeminiExtractor("key", "gemini-2.5-flash")
	res := ext.Extract(ctx, nil)
	if res.Status != models.AIStatusSkipped {
		t.Fatalf("expected SKIPPED, got %s", res.Status)
	}

	// 2. Missing API key -> UNAVAILABLE
	ext = NewGeminiExtractor("", "gemini-2.5-flash")
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable {
		t.Fatalf("expected UNAVAILABLE, got %s", res.Status)
	}

	// 3. Rate limit 429 -> retries at most once (2 attempts total), then UNAVAILABLE
	var calls429 atomic.Int32
	srv429 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls429.Add(1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv429.Close()
	ext = NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srv429.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable {
		t.Fatalf("expected UNAVAILABLE on 429, got %s", res.Status)
	}
	if calls429.Load() != 2 || res.Attempts != 2 {
		t.Fatalf("expected exactly 2 attempts on 429, got calls=%d attempts=%d", calls429.Load(), res.Attempts)
	}

	// 4. Non-retryable 401 -> 1 attempt only (never retries auth errors)
	var calls401 atomic.Int32
	srv401 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls401.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv401.Close()
	ext = NewGeminiExtractorWithEndpoint("bad-key", "gemini-2.5-flash", srv401.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable || calls401.Load() != 1 {
		t.Fatalf("expected UNAVAILABLE with 1 attempt on 401, got status=%s calls=%d", res.Status, calls401.Load())
	}

	// 5. Malformed JSON -> INVALID_RESPONSE (no retry)
	srvBadJSON := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]any{{"text": "{not valid json"}}}},
			},
		})
	}))
	defer srvBadJSON.Close()
	ext = NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srvBadJSON.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusInvalidResponse {
		t.Fatalf("expected INVALID_RESPONSE on malformed JSON, got %s", res.Status)
	}

	// 6. Valid structured JSON -> COMPLETED + token usage recorded
	validPayload := `{
		"document_type": "tax_certificate",
		"legal_company_name": "Northstar Office Supplies Pvt Ltd",
		"tax_id": "27ABCDE1234F1Z5",
		"registration_number": null,
		"registration_date": null,
		"issuing_authority": "Example Tax Authority",
		"evidence": [{"field": "tax_id", "text": "27ABCDE1234F1Z5", "page": 1}],
		"extraction_confidence": "HIGH"
	}`
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]any{{"text": validPayload}}}},
			},
			"usageMetadata": map[string]any{
				"promptTokenCount":     120,
				"candidatesTokenCount": 42,
			},
		})
	}))
	defer srvOK.Close()
	ext = NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srvOK.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusCompleted || len(res.FieldsExtracted) == 0 {
		t.Fatalf("expected COMPLETED with extracted fields, got %s (%+v)", res.Status, res)
	}
	if res.InputTokens != 120 || res.OutputTokens != 42 {
		t.Fatalf("expected usage tokens 120/42, got %d/%d", res.InputTokens, res.OutputTokens)
	}
}

func TestCachingAndChangedDocumentAndConcurrencyDeduplication(t *testing.T) {
	ctx := context.Background()
	cache := newMemCache()

	var apiCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls.Add(1)
		validPayload := `{
			"document_type": "tax_certificate",
			"legal_company_name": "Northstar Office Supplies Pvt Ltd",
			"tax_id": "27ABCDE1234F1Z5",
			"registration_number": null,
			"registration_date": null,
			"issuing_authority": "Example Tax Authority",
			"evidence": [],
			"extraction_confidence": "HIGH"
		}`
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]any{{"text": validPayload}}}},
			},
			"usageMetadata": map[string]any{
				"promptTokenCount":     110,
				"candidatesTokenCount": 35,
			},
		})
	}))
	defer srv.Close()

	ext := NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srv.URL, cache)
	docV1 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: []byte("%PDF-1.4 v1")}}

	// First call: hits Gemini once
	r1 := ext.Extract(ctx, docV1)
	if r1.Status != models.AIStatusCompleted || r1.CacheHits != 0 || apiCalls.Load() != 1 {
		t.Fatalf("first call expected 1 API call & 0 cache hits, got calls=%d hits=%d", apiCalls.Load(), r1.CacheHits)
	}

	// Second call with identical PDF: reuses cache, 0 new Gemini calls
	r2 := ext.Extract(ctx, docV1)
	if r2.Status != models.AIStatusCompleted || r2.CacheHits != 1 || apiCalls.Load() != 1 {
		t.Fatalf("second call expected cache hit & still 1 API call, got calls=%d hits=%d", apiCalls.Load(), r2.CacheHits)
	}

	// Changed document bytes: different hash -> triggers fresh Gemini call
	docV2 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: []byte("%PDF-1.4 v2-modified")}}
	r3 := ext.Extract(ctx, docV2)
	if r3.Status != models.AIStatusCompleted || r3.CacheHits != 0 || apiCalls.Load() != 2 {
		t.Fatalf("changed document expected fresh API call (total 2), got calls=%d hits=%d", apiCalls.Load(), r3.CacheHits)
	}

	// Concurrent requests for the same uncached docV3 -> deduplicated into 1 API call
	docV3 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: []byte("%PDF-1.4 v3-concurrent")}}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := ext.Extract(ctx, docV3)
			if res.Status != models.AIStatusCompleted {
				t.Errorf("concurrent extract failed: %s", res.ErrorMessage)
			}
		}()
	}
	wg.Wait()
	if apiCalls.Load() != 3 {
		t.Fatalf("expected concurrent requests to deduplicate to 1 new call (total 3), got %d", apiCalls.Load())
	}
}
