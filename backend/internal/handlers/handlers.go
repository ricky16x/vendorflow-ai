package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vendorflow-ai/backend/internal/models"
	"github.com/vendorflow-ai/backend/internal/repository"
	"github.com/vendorflow-ai/backend/internal/storage"
	"github.com/vendorflow-ai/backend/internal/validation"
	"github.com/vendorflow-ai/backend/internal/workflow"
)

type Handler struct {
	store          repository.Store
	storage        storage.DocumentStorage
	orchestrator   *workflow.Orchestrator
	maxUploadBytes int64
}

func NewHandler(store repository.Store, docStorage storage.DocumentStorage, orchestrator *workflow.Orchestrator, maxUploadBytes int64) *Handler {
	return &Handler{
		store:          store,
		storage:        docStorage,
		orchestrator:   orchestrator,
		maxUploadBytes: maxUploadBytes,
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) UploadDocument(c *gin.Context) {
	docType := strings.TrimSpace(c.PostForm("document_type"))
	if docType != string(models.DocCompanyRegistration) && docType != string(models.DocTaxCertificate) {
		writeError(c, http.StatusBadRequest, "INVALID_DOCUMENT_TYPE", "document_type must be company_registration or tax_certificate.")
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		writeError(c, http.StatusBadRequest, "MISSING_FILE", "A PDF file upload is required.")
		return
	}

	if fileHeader.Size <= 0 {
		writeError(c, http.StatusBadRequest, "EMPTY_FILE", "Uploaded file is empty.")
		return
	}
	if fileHeader.Size > h.maxUploadBytes {
		writeError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", fmt.Sprintf("File exceeds maximum allowed size of %d MB.", h.maxUploadBytes/(1024*1024)))
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		writeError(c, http.StatusBadRequest, "FILE_READ_ERROR", "Unable to read uploaded file.")
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, h.maxUploadBytes+1))
	if err != nil {
		writeError(c, http.StatusBadRequest, "FILE_READ_ERROR", "Unable to read uploaded file.")
		return
	}
	if int64(len(data)) > h.maxUploadBytes {
		writeError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", fmt.Sprintf("File exceeds maximum allowed size of %d MB.", h.maxUploadBytes/(1024*1024)))
		return
	}

	// Validate PDF magic bytes and extension
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".pdf" || !bytes.HasPrefix(data, []byte("%PDF")) {
		writeError(c, http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "Only valid PDF files are accepted.")
		return
	}

	safeName := filepath.Base(fileHeader.Filename)
	storagePath := fmt.Sprintf("vendor-docs/%s/%s-%s", docType, uuid.NewString(), safeName)

	if err := h.storage.Save(c.Request.Context(), storagePath, data, "application/pdf"); err != nil {
		writeError(c, http.StatusBadGateway, "STORAGE_ERROR", "Failed to store uploaded document.")
		return
	}

	c.JSON(http.StatusCreated, models.DocumentInput{
		DocumentType: docType,
		StoragePath:  storagePath,
		FileName:     safeName,
		MimeType:     "application/pdf",
		SizeBytes:    int64(len(data)),
	})
}

func (h *Handler) CreateVendor(c *gin.Context) {
	var req models.VendorSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_JSON", "Request body must be valid JSON.")
		return
	}

	if err := validation.ValidateRequestShape(req); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.orchestrator.ProcessSubmission(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, repository.ErrDatabaseUnavailable) {
			writeError(c, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is currently unavailable. Please configure DATABASE_URL and try again.")
			return
		}
		writeError(c, http.StatusInternalServerError, "PROCESSING_ERROR", "Failed to process vendor submission.")
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) ListVendors(c *gin.Context) {
	status := c.Query("status")
	search := c.Query("search")

	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	pageSize := 20
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil && ps > 0 {
		if ps > 100 {
			ps = 100
		}
		pageSize = ps
	}

	res, err := h.store.ListVendors(c.Request.Context(), status, search, page, pageSize)
	if err != nil {
		if errors.Is(err, repository.ErrDatabaseUnavailable) {
			writeError(c, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is currently unavailable.")
			return
		}
		writeError(c, http.StatusInternalServerError, "QUERY_ERROR", "Failed to list vendors.")
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *Handler) GetDashboardMetrics(c *gin.Context) {
	metrics, err := h.store.GetDashboardMetrics(c.Request.Context())
	if err != nil {
		if errors.Is(err, repository.ErrDatabaseUnavailable) {
			writeError(c, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is currently unavailable.")
			return
		}
		writeError(c, http.StatusInternalServerError, "QUERY_ERROR", "Failed to fetch dashboard metrics.")
		return
	}

	c.JSON(http.StatusOK, metrics)
}

func (h *Handler) GetRunDetail(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(runID); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_RUN_ID", "Run ID must be a valid UUID.")
		return
	}

	detail, err := h.store.GetRunDetail(c.Request.Context(), runID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(c, http.StatusNotFound, "NOT_FOUND", "Processing run not found.")
			return
		}
		if errors.Is(err, repository.ErrDatabaseUnavailable) {
			writeError(c, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is currently unavailable.")
			return
		}
		writeError(c, http.StatusInternalServerError, "QUERY_ERROR", "Failed to fetch run details.")
		return
	}

	c.JSON(http.StatusOK, detail)
}
