package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vendorflow-ai/backend/internal/models"
)

// PostgresStore implements Store using Supabase PostgreSQL via pgxpool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (p *PostgresStore) Ping(ctx context.Context) error {
	if p.pool == nil {
		return ErrDatabaseUnavailable
	}
	return p.pool.Ping(ctx)
}

func (p *PostgresStore) FindDuplicateVendor(ctx context.Context, email, taxID, companyName string) (DuplicateMatch, error) {
	if p.pool == nil {
		return DuplicateMatch{}, ErrDatabaseUnavailable
	}

	var id, existingName, existingEmail, existingTax string
	err := p.pool.QueryRow(ctx, `
		select id, company_name, email, tax_id
		from vendors
		where lower(email) = lower($1)
		   or lower(tax_id) = lower($2)
		   or lower(company_name) = lower($3)
		order by created_at desc
		limit 1
	`, strings.TrimSpace(email), strings.TrimSpace(taxID), strings.TrimSpace(companyName)).
		Scan(&id, &existingName, &existingEmail, &existingTax)

	if errors.Is(err, pgx.ErrNoRows) {
		return DuplicateMatch{Found: false}, nil
	}
	if err != nil {
		return DuplicateMatch{}, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}

	reason := fmt.Sprintf("Potential duplicate of existing vendor %q (%s)", existingName, id)
	return DuplicateMatch{
		Found:  true,
		Reason: reason,
		Match: &models.Vendor{
			ID:          id,
			CompanyName: existingName,
			Email:       existingEmail,
			TaxID:       existingTax,
		},
	}, nil
}

func (p *PostgresStore) SaveSubmissionResult(ctx context.Context, bundle SubmissionBundle) error {
	if p.pool == nil {
		return ErrDatabaseUnavailable
	}

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	last4 := strings.TrimPrefix(bundle.Vendor.BankAccountMasked, "****")
	_, err = tx.Exec(ctx, `
		insert into vendors (
			id, company_name, contact_person, email, country, tax_id,
			registration_number, bank_account_holder, bank_account_last4, status, created_at, updated_at
		) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`,
		bundle.Vendor.ID,
		bundle.Vendor.CompanyName,
		bundle.Vendor.ContactPerson,
		bundle.Vendor.Email,
		bundle.Vendor.Country,
		bundle.Vendor.TaxID,
		bundle.Vendor.RegistrationNumber,
		bundle.Vendor.BankAccountHolder,
		last4,
		string(bundle.Vendor.Status),
		bundle.Vendor.CreatedAt,
		bundle.Vendor.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("%w: insert vendor: %v", ErrDatabaseUnavailable, err)
	}

	for _, doc := range bundle.Documents {
		_, err = tx.Exec(ctx, `
			insert into vendor_documents (
				id, vendor_id, document_type, storage_path, file_name, mime_type, size_bytes, uploaded_at
			) values ($1,$2,$3,$4,$5,$6,$7,$8)
		`, doc.ID, doc.VendorID, doc.DocumentType, doc.StoragePath, doc.FileName, doc.MimeType, doc.SizeBytes, doc.UploadedAt)
		if err != nil {
			return fmt.Errorf("%w: insert document: %v", ErrDatabaseUnavailable, err)
		}
	}

	reasonJSON, _ := json.Marshal(bundle.Run.ReasonCodes)
	_, err = tx.Exec(ctx, `
		insert into processing_runs (
			id, vendor_id, status, summary, next_action, follow_up_message, reason_codes, started_at, completed_at
		) values ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`,
		bundle.Run.ID,
		bundle.Run.VendorID,
		string(bundle.Run.Status),
		bundle.Run.Summary,
		bundle.Run.NextAction,
		bundle.Run.FollowUpMessage,
		reasonJSON,
		bundle.Run.StartedAt,
		bundle.Run.CompletedAt,
	)
	if err != nil {
		return fmt.Errorf("%w: insert run: %v", ErrDatabaseUnavailable, err)
	}

	for _, st := range bundle.Stages {
		detailsJSON, _ := json.Marshal(st.Details)
		if st.Details == nil {
			detailsJSON = []byte("{}")
		}
		_, err = tx.Exec(ctx, `
			insert into processing_stages (
				run_id, stage_order, stage_name, status, message, details
			) values ($1,$2,$3,$4,$5,$6)
		`, bundle.Run.ID, st.Order, st.Name, string(st.Status), st.Message, detailsJSON)
		if err != nil {
			return fmt.Errorf("%w: insert stage: %v", ErrDatabaseUnavailable, err)
		}
	}

	if bundle.AIExtraction != nil {
		fieldsJSON, _ := json.Marshal(bundle.AIExtraction.FieldsExtracted)
		discJSON, _ := json.Marshal(bundle.AIExtraction.Discrepancies)
		hashesJSON, _ := json.Marshal(bundle.AIExtraction.DocumentHashes)
		if bundle.AIExtraction.DocumentHashes == nil {
			hashesJSON = []byte("[]")
		}
		_, err = tx.Exec(ctx, `
			insert into ai_extractions (
				run_id, status, provider, model, documents_processed, fields_extracted, discrepancies,
				error_message, input_tokens, output_tokens, duration_ms, attempts, cache_hits, document_hashes, created_at
			) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		`,
			bundle.Run.ID,
			string(bundle.AIExtraction.Status),
			bundle.AIExtraction.Provider,
			bundle.AIExtraction.Model,
			bundle.AIExtraction.DocumentsProcessed,
			fieldsJSON,
			discJSON,
			bundle.AIExtraction.ErrorMessage,
			bundle.AIExtraction.InputTokens,
			bundle.AIExtraction.OutputTokens,
			bundle.AIExtraction.DurationMs,
			bundle.AIExtraction.Attempts,
			bundle.AIExtraction.CacheHits,
			hashesJSON,
			bundle.AIExtraction.ExtractedAt,
		)
		if err != nil {
			return fmt.Errorf("%w: insert ai_extraction: %v", ErrDatabaseUnavailable, err)
		}
	}

	for _, ev := range bundle.AuditEvents {
		metaJSON, _ := json.Marshal(ev.Metadata)
		if ev.Metadata == nil {
			metaJSON = []byte("{}")
		}
		_, err = tx.Exec(ctx, `
			insert into audit_events (
				id, run_id, event_type, message, metadata, created_at
			) values ($1,$2,$3,$4,$5,$6)
		`, ev.ID, bundle.Run.ID, ev.EventType, ev.Message, metaJSON, ev.CreatedAt)
		if err != nil {
			return fmt.Errorf("%w: insert audit_event: %v", ErrDatabaseUnavailable, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: commit: %v", ErrDatabaseUnavailable, err)
	}
	return nil
}

func (p *PostgresStore) ListVendors(ctx context.Context, status, search string, page, pageSize int) (models.VendorListResponse, error) {
	if p.pool == nil {
		return models.VendorListResponse{}, ErrDatabaseUnavailable
	}

	statusFilter := strings.ToUpper(strings.TrimSpace(status))
	searchFilter := strings.TrimSpace(search)
	offset := (page - 1) * pageSize

	var total int
	err := p.pool.QueryRow(ctx, `
		select count(*)
		from vendors
		where ($1 = '' or status = $1)
		  and ($2 = '' or lower(company_name) like '%' || lower($2) || '%' or lower(email) like '%' || lower($2) || '%')
	`, statusFilter, searchFilter).Scan(&total)
	if err != nil {
		return models.VendorListResponse{}, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}

	rows, err := p.pool.Query(ctx, `
		select
			v.id,
			coalesce(r.id::text, '') as latest_run_id,
			v.company_name,
			v.email,
			v.country,
			v.status,
			coalesce(ae.status, ''),
			coalesce(r.summary, ''),
			coalesce(v.bank_account_last4, ''),
			v.created_at
		from vendors v
		left join lateral (
			select id, summary
			from processing_runs
			where vendor_id = v.id
			order by started_at desc
			limit 1
		) r on true
		left join lateral (
			select status
			from ai_extractions
			where run_id = r.id
			order by created_at desc
			limit 1
		) ae on true
		where ($1 = '' or v.status = $1)
		  and ($2 = '' or lower(v.company_name) like '%' || lower($2) || '%' or lower(v.email) like '%' || lower($2) || '%')
		order by v.created_at desc
		limit $3 offset $4
	`, statusFilter, searchFilter, pageSize, offset)
	if err != nil {
		return models.VendorListResponse{}, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	defer rows.Close()

	items := make([]models.VendorListItem, 0)
	for rows.Next() {
		var item models.VendorListItem
		var st, aiSt string
		var last4 string
		if err := rows.Scan(
			&item.ID,
			&item.LatestRunID,
			&item.CompanyName,
			&item.Email,
			&item.Country,
			&st,
			&aiSt,
			&item.Summary,
			&last4,
			&item.CreatedAt,
		); err != nil {
			return models.VendorListResponse{}, err
		}
		item.Status = models.DecisionStatus(st)
		if aiSt != "" {
			item.AIStatus = models.AIExtractionStatus(aiSt)
		}
		if last4 != "" {
			item.BankAccountMasked = "****" + last4
		}
		items = append(items, item)
	}

	return models.VendorListResponse{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (p *PostgresStore) GetDashboardMetrics(ctx context.Context) (models.DashboardMetrics, error) {
	if p.pool == nil {
		return models.DashboardMetrics{}, ErrDatabaseUnavailable
	}

	var m models.DashboardMetrics
	err := p.pool.QueryRow(ctx, `
		select
			count(*)::int as total,
			count(*) filter (where status = 'APPROVED')::int as approved,
			count(*) filter (where status = 'PENDING')::int as pending,
			count(*) filter (where status = 'REJECTED')::int as rejected
		from vendors
	`).Scan(&m.Total, &m.Approved, &m.Pending, &m.Rejected)
	if err != nil {
		return models.DashboardMetrics{}, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}

	var aiUsage models.AIUsageSummary
	err = p.pool.QueryRow(ctx, `
		select
			count(*)::int,
			coalesce(sum(cache_hits), 0)::int,
			coalesce(sum(input_tokens), 0)::int,
			coalesce(sum(output_tokens), 0)::int
		from ai_extractions
	`).Scan(&aiUsage.TotalExtractions, &aiUsage.CacheHits, &aiUsage.TotalInputTokens, &aiUsage.TotalOutputTokens)
	if err == nil {
		m.AIUsage = &aiUsage
	}

	return m, nil
}

func (p *PostgresStore) GetRunDetail(ctx context.Context, runID string) (*models.RunDetailResponse, error) {
	if p.pool == nil {
		return nil, ErrDatabaseUnavailable
	}

	var run models.ProcessingRun
	var runStatus string
	var reasonJSON []byte
	var followUp, nextAction *string

	err := p.pool.QueryRow(ctx, `
		select id, vendor_id, status, summary, next_action, follow_up_message, reason_codes, started_at, completed_at
		from processing_runs
		where id = $1
	`, runID).Scan(
		&run.ID, &run.VendorID, &runStatus, &run.Summary,
		&nextAction, &followUp, &reasonJSON, &run.StartedAt, &run.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	run.Status = models.DecisionStatus(runStatus)
	if nextAction != nil {
		run.NextAction = *nextAction
	}
	if followUp != nil {
		run.FollowUpMessage = *followUp
	}
	_ = json.Unmarshal(reasonJSON, &run.ReasonCodes)

	var vendor models.Vendor
	var vStatus string
	var regNum, last4 *string
	err = p.pool.QueryRow(ctx, `
		select id, company_name, contact_person, email, country, tax_id, registration_number,
		       bank_account_holder, bank_account_last4, status, created_at, updated_at
		from vendors
		where id = $1
	`, run.VendorID).Scan(
		&vendor.ID, &vendor.CompanyName, &vendor.ContactPerson, &vendor.Email,
		&vendor.Country, &vendor.TaxID, &regNum, &vendor.BankAccountHolder,
		&last4, &vStatus, &vendor.CreatedAt, &vendor.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	vendor.Status = models.DecisionStatus(vStatus)
	if regNum != nil {
		vendor.RegistrationNumber = *regNum
	}
	if last4 != nil && *last4 != "" {
		vendor.BankAccountMasked = "****" + *last4
	}

	// Documents
	docRows, err := p.pool.Query(ctx, `
		select id, vendor_id, document_type, storage_path, file_name, mime_type, size_bytes, uploaded_at
		from vendor_documents
		where vendor_id = $1
		order by uploaded_at asc
	`, vendor.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	defer docRows.Close()
	docs := make([]models.VendorDocument, 0)
	for docRows.Next() {
		var d models.VendorDocument
		if err := docRows.Scan(&d.ID, &d.VendorID, &d.DocumentType, &d.StoragePath, &d.FileName, &d.MimeType, &d.SizeBytes, &d.UploadedAt); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}

	// Stages
	stageRows, err := p.pool.Query(ctx, `
		select stage_order, stage_name, status, message, details
		from processing_stages
		where run_id = $1
		order by stage_order asc
	`, run.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	defer stageRows.Close()
	stages := make([]models.StageResult, 0)
	for stageRows.Next() {
		var s models.StageResult
		var st string
		var detJSON []byte
		if err := stageRows.Scan(&s.Order, &s.Name, &st, &s.Message, &detJSON); err != nil {
			return nil, err
		}
		s.Status = models.StageStatus(st)
		_ = json.Unmarshal(detJSON, &s.Details)
		stages = append(stages, s)
	}

	// AI Extraction
	var aiRes *models.AIExtractionResult
	var aiStatus, aiErr *string
	var fieldsJSON, discJSON, hashesJSON []byte
	var tmpAI models.AIExtractionResult
	err = p.pool.QueryRow(ctx, `
		select status, provider, model, documents_processed, fields_extracted, discrepancies,
		       error_message, input_tokens, output_tokens, duration_ms, attempts, cache_hits, document_hashes, created_at
		from ai_extractions
		where run_id = $1
		order by created_at desc
		limit 1
	`, run.ID).Scan(
		&aiStatus, &tmpAI.Provider, &tmpAI.Model, &tmpAI.DocumentsProcessed,
		&fieldsJSON, &discJSON, &aiErr,
		&tmpAI.InputTokens, &tmpAI.OutputTokens, &tmpAI.DurationMs, &tmpAI.Attempts, &tmpAI.CacheHits, &hashesJSON,
		&tmpAI.ExtractedAt,
	)
	if err == nil && aiStatus != nil {
		tmpAI.Status = models.AIExtractionStatus(*aiStatus)
		if aiErr != nil {
			tmpAI.ErrorMessage = *aiErr
		}
		_ = json.Unmarshal(fieldsJSON, &tmpAI.FieldsExtracted)
		_ = json.Unmarshal(discJSON, &tmpAI.Discrepancies)
		_ = json.Unmarshal(hashesJSON, &tmpAI.DocumentHashes)
		aiRes = &tmpAI
	}

	// Audit events
	evRows, err := p.pool.Query(ctx, `
		select id, run_id, event_type, message, metadata, created_at
		from audit_events
		where run_id = $1
		order by created_at asc
	`, run.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
	}
	defer evRows.Close()
	events := make([]models.AuditEvent, 0)
	for evRows.Next() {
		var e models.AuditEvent
		var metaJSON []byte
		if err := evRows.Scan(&e.ID, &e.RunID, &e.EventType, &e.Message, &metaJSON, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaJSON, &e.Metadata)
		events = append(events, e)
	}

	return &models.RunDetailResponse{
		Run:          run,
		Vendor:       vendor,
		Documents:    docs,
		Stages:       stages,
		AIExtraction: aiRes,
		AuditEvents:  events,
	}, nil
}

func (p *PostgresStore) GetCachedDocumentExtraction(ctx context.Context, docHash, model string) (*models.DocumentExtractionCache, error) {
	if p.pool == nil {
		return nil, ErrDatabaseUnavailable
	}
	var entry models.DocumentExtractionCache
	var status string
	var fieldsJSON []byte
	var errMsg *string
	err := p.pool.QueryRow(ctx, `
		select document_hash, model, status, extracted_fields, extraction_confidence,
		       input_tokens, output_tokens, duration_ms, attempts, error_message, created_at
		from document_extractions
		where document_hash = $1 and model = $2
	`, docHash, model).Scan(
		&entry.DocumentHash, &entry.Model, &status, &fieldsJSON, &entry.ExtractionConfidence,
		&entry.InputTokens, &entry.OutputTokens, &entry.DurationMs, &entry.Attempts, &errMsg, &entry.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	entry.Status = models.AIExtractionStatus(status)
	if errMsg != nil {
		entry.ErrorMessage = *errMsg
	}
	_ = json.Unmarshal(fieldsJSON, &entry.FieldsExtracted)
	return &entry, nil
}

func (p *PostgresStore) SaveDocumentExtraction(ctx context.Context, entry models.DocumentExtractionCache) error {
	if p.pool == nil {
		return ErrDatabaseUnavailable
	}
	fieldsJSON, _ := json.Marshal(entry.FieldsExtracted)
	_, err := p.pool.Exec(ctx, `
		insert into document_extractions (
			document_hash, model, status, extracted_fields, extraction_confidence,
			input_tokens, output_tokens, duration_ms, attempts, error_message, created_at
		) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		on conflict (document_hash, model) do update set
			status = excluded.status,
			extracted_fields = excluded.extracted_fields,
			extraction_confidence = excluded.extraction_confidence,
			input_tokens = excluded.input_tokens,
			output_tokens = excluded.output_tokens,
			duration_ms = excluded.duration_ms,
			attempts = excluded.attempts,
			error_message = excluded.error_message,
			created_at = excluded.created_at
	`,
		entry.DocumentHash, entry.Model, string(entry.Status), fieldsJSON, entry.ExtractionConfidence,
		entry.InputTokens, entry.OutputTokens, entry.DurationMs, entry.Attempts, entry.ErrorMessage, entry.CreatedAt,
	)
	return err
}
