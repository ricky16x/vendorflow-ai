package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vendorflow-ai/backend/internal/models"
)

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

	// 3. Rate limit 429 -> UNAVAILABLE
	srv429 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv429.Close()
	ext = NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srv429.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusUnavailable {
		t.Fatalf("expected UNAVAILABLE on 429, got %s", res.Status)
	}

	// 4. Malformed JSON -> INVALID_RESPONSE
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

	// 5. Valid structured JSON -> COMPLETED
	validPayload := `{
		"document_type": "tax_certificate",
		"legal_company_name": "Northstar Office Supplies Pvt Ltd",
		"tax_id": "27ABCDE1234F1Z5",
		"registration_number": null,
		"registration_date": null,
		"issuing_authority": "Example Tax Authority",
		"evidence": [{"field": "tax_id", "text": "27ABCDE1234F1Z5", "page": 1}],
		"uncertain_fields": []
	}`
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]any{{"text": validPayload}}}},
			},
		})
	}))
	defer srvOK.Close()
	ext = NewGeminiExtractorWithEndpoint("test-key", "gemini-2.5-flash", srvOK.URL)
	res = ext.Extract(ctx, sampleDocs)
	if res.Status != models.AIStatusCompleted || len(res.FieldsExtracted) == 0 {
		t.Fatalf("expected COMPLETED with extracted fields, got %s (%+v)", res.Status, res)
	}
}
