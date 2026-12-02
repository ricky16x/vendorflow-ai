package repository

import (
	"context"
	"errors"

	"github.com/vendorflow-ai/backend/internal/models"
)

var (
	ErrNotFound            = errors.New("record not found")
	ErrDatabaseUnavailable = errors.New("database is unavailable")
)

// SubmissionBundle contains all records produced during a single onboarding run.
type SubmissionBundle struct {
	Vendor       models.Vendor
	Documents    []models.VendorDocument
	Run          models.ProcessingRun
	Stages       []models.StageResult
	AIExtraction *models.AIExtractionResult
	AuditEvents  []models.AuditEvent
}

// DuplicateMatch describes an existing vendor matching email, tax ID, or company name.
type DuplicateMatch struct {
	Found  bool
	Reason string
	Match  *models.Vendor
}

// Store defines persistence operations for VendorFlow AI.
type Store interface {
	Ping(ctx context.Context) error
	FindDuplicateVendor(ctx context.Context, email, taxID, companyName string) (DuplicateMatch, error)
	SaveSubmissionResult(ctx context.Context, bundle SubmissionBundle) error
	ListVendors(ctx context.Context, status, search string, page, pageSize int) (models.VendorListResponse, error)
	GetDashboardMetrics(ctx context.Context) (models.DashboardMetrics, error)
	GetRunDetail(ctx context.Context, runID string) (*models.RunDetailResponse, error)
	GetCachedDocumentExtraction(ctx context.Context, docHash, model string) (*models.DocumentExtractionCache, error)
	SaveDocumentExtraction(ctx context.Context, entry models.DocumentExtractionCache) error
}
