package repository

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/vendorflow-ai/backend/internal/models"
)

// MemoryStore is an in-memory Store implementation used strictly for automated unit and API tests.
type MemoryStore struct {
	mu      sync.RWMutex
	vendors map[string]models.Vendor
	runs    map[string]SubmissionBundle
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		vendors: make(map[string]models.Vendor),
		runs:    make(map[string]SubmissionBundle),
	}
}

func (m *MemoryStore) Ping(_ context.Context) error {
	return nil
}

func (m *MemoryStore) FindDuplicateVendor(_ context.Context, email, taxID, companyName string) (DuplicateMatch, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, v := range m.vendors {
		if strings.EqualFold(v.Email, strings.TrimSpace(email)) ||
			strings.EqualFold(v.TaxID, strings.TrimSpace(taxID)) ||
			strings.EqualFold(v.CompanyName, strings.TrimSpace(companyName)) {
			vCopy := v
			return DuplicateMatch{
				Found:  true,
				Reason: fmt.Sprintf("Potential duplicate of existing vendor %q (%s)", v.CompanyName, v.ID),
				Match:  &vCopy,
			}, nil
		}
	}
	return DuplicateMatch{Found: false}, nil
}

func (m *MemoryStore) SaveSubmissionResult(_ context.Context, bundle SubmissionBundle) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.vendors[bundle.Vendor.ID] = bundle.Vendor
	m.runs[bundle.Run.ID] = bundle
	return nil
}

func (m *MemoryStore) ListVendors(_ context.Context, status, search string, page, pageSize int) (models.VendorListResponse, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statusFilter := strings.ToUpper(strings.TrimSpace(status))
	searchFilter := strings.ToLower(strings.TrimSpace(search))

	var all []models.VendorListItem
	for _, b := range m.runs {
		v := b.Vendor
		if statusFilter != "" && string(v.Status) != statusFilter {
			continue
		}
		if searchFilter != "" && !strings.Contains(strings.ToLower(v.CompanyName), searchFilter) && !strings.Contains(strings.ToLower(v.Email), searchFilter) {
			continue
		}
		all = append(all, models.VendorListItem{
			ID:                v.ID,
			LatestRunID:       b.Run.ID,
			CompanyName:       v.CompanyName,
			Email:             v.Email,
			Country:           v.Country,
			Status:            v.Status,
			Summary:           b.Run.Summary,
			BankAccountMasked: v.BankAccountMasked,
			CreatedAt:         v.CreatedAt,
		})
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})

	total := len(all)
	start := (page - 1) * pageSize
	if start >= total {
		return models.VendorListResponse{Items: []models.VendorListItem{}, Page: page, PageSize: pageSize, Total: total}, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return models.VendorListResponse{
		Items:    all[start:end],
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (m *MemoryStore) GetDashboardMetrics(_ context.Context) (models.DashboardMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out models.DashboardMetrics
	for _, v := range m.vendors {
		out.Total++
		switch v.Status {
		case models.DecisionApproved:
			out.Approved++
		case models.DecisionPending:
			out.Pending++
		case models.DecisionRejected:
			out.Rejected++
		}
	}
	return out, nil
}

func (m *MemoryStore) GetRunDetail(_ context.Context, runID string) (*models.RunDetailResponse, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.runs[runID]
	if !ok {
		return nil, ErrNotFound
	}
	return &models.RunDetailResponse{
		Run:          b.Run,
		Vendor:       b.Vendor,
		Documents:    b.Documents,
		Stages:       b.Stages,
		AIExtraction: b.AIExtraction,
		AuditEvents:  b.AuditEvents,
	}, nil
}
