package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/vendorflow-ai/backend/internal/ai"
	"github.com/vendorflow-ai/backend/internal/models"
	"github.com/vendorflow-ai/backend/internal/repository"
	"github.com/vendorflow-ai/backend/internal/storage"
	"github.com/vendorflow-ai/backend/internal/workflow"
)

func setupTestRouter(store repository.Store, tmpDir string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	docStore := storage.NewLocalStorage(tmpDir)
	extractor := ai.NewGeminiExtractor("", "gemini-2.5-flash")
	orch := workflow.NewOrchestrator(store, docStore, extractor)
	h := NewHandler(store, docStore, orch, 10*1024*1024)

	r := gin.New()
	r.GET("/health", h.Health)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/vendors", h.CreateVendor)
		v1.GET("/vendors", h.ListVendors)
		v1.GET("/dashboard/metrics", h.GetDashboardMetrics)
		v1.GET("/runs/:id", h.GetRunDetail)
	}
	return r
}

func TestHandlersEndToEndAndErrors(t *testing.T) {
	store := repository.NewMemoryStore()
	r := setupTestRouter(store, t.TempDir())

	// 1. Health check
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", w.Code)
	}

	// 2. Invalid email -> 400
	badBody := `{"company_name":"Test Co","email":"not-an-email"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/vendors", bytes.NewBufferString(badBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid email, got %d", w.Code)
	}

	// 3. Valid submission -> 201 + masked bank account + metrics updated
	validBody := `{
		"company_name":"Northstar Office Supplies Pvt Ltd",
		"contact_person":"Asha Mehta",
		"email":"asha@northstar.test",
		"country":"IN",
		"tax_id":"27ABCDE1234F1Z5",
		"bank_account_holder":"Northstar Office Supplies Pvt Ltd",
		"bank_account_number":"DEMO-9999-1234",
		"documents":[]
	}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/vendors", bytes.NewBufferString(validBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var subResp models.VendorSubmissionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &subResp); err != nil {
		t.Fatal(err)
	}

	// 4. Run detail masks bank account number
	req = httptest.NewRequest(http.MethodGet, "/api/v1/runs/"+subResp.RunID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on run detail, got %d", w.Code)
	}
	var detail models.RunDetailResponse
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Vendor.BankAccountMasked != "****1234" {
		t.Fatalf("expected masked bank account ****1234, got %q", detail.Vendor.BankAccountMasked)
	}

	// 5. Database unavailable -> 503
	nilPoolStore := repository.NewPostgresStore(nil)
	r503 := setupTestRouter(nilPoolStore, t.TempDir())
	req = httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/metrics", nil)
	w = httptest.NewRecorder()
	r503.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is unavailable, got %d", w.Code)
	}
}
