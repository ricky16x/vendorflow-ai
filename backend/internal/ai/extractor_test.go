package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

// buildTestPDF constructs a minimal valid PDF 1.4 with readable text (or empty text if textLine == "").
func buildTestPDF(textLine string) []byte {
	stream := "BT /F1 12 Tf 50 750 Td (" + textLine + ") Tj ET"
	if textLine == "" {
		stream = ""
	}
	objs := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>\nendobj\n",
		fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(stream), stream),
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n",
	}
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = out.Len()
		out.WriteString(o)
	}
	xrefPos := out.Len()
	out.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objs)+1))
	for _, off := range offsets {
		out.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	out.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xrefPos))
	return []byte(out.String())
}

func TestGroqExtractorFallbacksAndParsing(t *testing.T) {
	ctx := context.Background()
	validPDF := buildTestPDF("Legal Company Name: Northstar Office Supplies Pvt Ltd GSTIN: 27ABCDE1234F1Z5")
	sampleDocs := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: validPDF}}

	// 1. No documents -> SKIPPED
	ext := NewGroqExtractor("key", "test-model")
	res := ext.Extract(ctx, nil)
	if res.Status != models.AIStatusSkipped {
		t.Fatalf("expected SKIPPED, got %s", res.Status)
	}

	// 2. Missing API key -> UNAVAILABLE
	ext = NewGroqExtractor("", "test-model")
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable {
		t.Fatalf("expected UNAVAILABLE, got %s", res.Status)
	}

	// 3. Scanned / image-only PDF (no extractable text) -> UNAVAILABLE with OCR unsupported message, 0 API calls
	var scannedCalls atomic.Int32
	srvScanned := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scannedCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srvScanned.Close()
	ext = NewGroqExtractorWithEndpoint("test-key", "test-model", srvScanned.URL)
	scannedPDF := buildTestPDF("")
	res = ext.Extract(ctx, []DocumentPayload{{DocumentType: "tax_certificate", FileName: "scan.pdf", Data: scannedPDF}})
	if res.Status != models.AIStatusUnavailable || scannedCalls.Load() != 0 || !strings.Contains(strings.ToLower(res.ErrorMessage), "ocr") {
		t.Fatalf("expected UNAVAILABLE with OCR unsupported message and 0 API calls, got status=%s calls=%d msg=%q", res.Status, scannedCalls.Load(), res.ErrorMessage)
	}

	// 4. Rate limit 429 -> retries at most once (2 attempts total), then UNAVAILABLE
	var calls429 atomic.Int32
	srv429 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls429.Add(1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv429.Close()
	ext = NewGroqExtractorWithEndpoint("test-key", "test-model", srv429.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable || calls429.Load() != 2 || res.Attempts != 2 {
		t.Fatalf("expected UNAVAILABLE with 2 attempts on 429, got status=%s calls=%d attempts=%d", res.Status, calls429.Load(), res.Attempts)
	}

	// 5. Service error 503 -> retries at most once (2 attempts total), then UNAVAILABLE
	var calls503 atomic.Int32
	srv503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls503.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv503.Close()
	ext = NewGroqExtractorWithEndpoint("test-key", "test-model", srv503.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable || calls503.Load() != 2 {
		t.Fatalf("expected UNAVAILABLE with 2 attempts on 503, got status=%s calls=%d", res.Status, calls503.Load())
	}

	// 6. Non-retryable 401 -> 1 attempt only
	var calls401 atomic.Int32
	srv401 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls401.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv401.Close()
	ext = NewGroqExtractorWithEndpoint("bad-key", "test-model", srv401.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable || calls401.Load() != 1 {
		t.Fatalf("expected UNAVAILABLE with 1 attempt on 401, got status=%s calls=%d", res.Status, calls401.Load())
	}

	// 7. Malformed JSON -> INVALID_RESPONSE
	srvBadJSON := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": "{not valid json"}},
			},
		})
	}))
	defer srvBadJSON.Close()
	ext = NewGroqExtractorWithEndpoint("test-key", "test-model", srvBadJSON.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusInvalidResponse {
		t.Fatalf("expected INVALID_RESPONSE on malformed JSON, got %s", res.Status)
	}

	// 8. Valid structured JSON -> COMPLETED + token usage recorded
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
			"choices": []map[string]any{
				{"message": map[string]any{"content": validPayload}},
			},
			"usage": map[string]any{
				"prompt_tokens":     105,
				"completion_tokens": 38,
			},
		})
	}))
	defer srvOK.Close()
	ext = NewGroqExtractorWithEndpoint("test-key", "test-model", srvOK.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusCompleted || res.Provider != "groq" || len(res.FieldsExtracted) == 0 {
		t.Fatalf("expected COMPLETED with provider=groq and extracted fields, got %s (%+v)", res.Status, res)
	}
	if res.InputTokens != 105 || res.OutputTokens != 38 {
		t.Fatalf("expected usage tokens 105/38, got %d/%d", res.InputTokens, res.OutputTokens)
	}
}

func TestGroqCachingAndChangedDocumentAndConcurrencyDeduplication(t *testing.T) {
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
			"choices": []map[string]any{
				{"message": map[string]any{"content": validPayload}},
			},
			"usage": map[string]any{
				"prompt_tokens":     98,
				"completion_tokens": 34,
			},
		})
	}))
	defer srv.Close()

	ext := NewGroqExtractorWithEndpoint("test-key", "test-model", srv.URL, cache)
	docV1 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: buildTestPDF("Northstar Office Supplies Pvt Ltd 27ABCDE1234F1Z5 v1")}}

	// First call: hits Groq once
	r1 := ext.Extract(ctx, docV1)
	if r1.Status != models.AIStatusCompleted || r1.CacheHits != 0 || apiCalls.Load() != 1 {
		t.Fatalf("first call expected 1 API call & 0 cache hits, got calls=%d hits=%d err=%s", apiCalls.Load(), r1.CacheHits, r1.ErrorMessage)
	}

	// Second call with identical PDF: reuses cache, 0 new Groq calls
	r2 := ext.Extract(ctx, docV1)
	if r2.Status != models.AIStatusCompleted || r2.CacheHits != 1 || apiCalls.Load() != 1 {
		t.Fatalf("second call expected cache hit & still 1 API call, got calls=%d hits=%d", apiCalls.Load(), r2.CacheHits)
	}

	// Changed document bytes: different hash -> triggers fresh Groq call
	docV2 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: buildTestPDF("Northstar Office Supplies Pvt Ltd 27ABCDE1234F1Z5 v2")}}
	r3 := ext.Extract(ctx, docV2)
	if r3.Status != models.AIStatusCompleted || r3.CacheHits != 0 || apiCalls.Load() != 2 {
		t.Fatalf("changed document expected fresh API call (total 2), got calls=%d hits=%d", apiCalls.Load(), r3.CacheHits)
	}

	// Concurrent requests for the same uncached docV3 -> deduplicated into 1 API call
	docV3 := []DocumentPayload{{DocumentType: "tax_certificate", FileName: "tax.pdf", Data: buildTestPDF("Northstar Office Supplies Pvt Ltd 27ABCDE1234F1Z5 v3")}}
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
