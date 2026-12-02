-- 001_initial_schema.sql
-- VendorFlow AI initial PostgreSQL schema (Supabase compatible)

create extension if not exists "pgcrypto";

create table if not exists vendors (
    id uuid primary key default gen_random_uuid(),
    company_name text not null,
    contact_person text not null,
    email text not null,
    country char(2) not null,
    tax_id text not null,
    registration_number text,
    bank_account_holder text not null,
    bank_account_last4 text check (bank_account_last4 is null or char_length(bank_account_last4) <= 4),
    status text not null check (status in ('APPROVED', 'PENDING', 'REJECTED')),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table if not exists vendor_documents (
    id uuid primary key default gen_random_uuid(),
    vendor_id uuid not null references vendors(id) on delete cascade,
    document_type text not null check (document_type in ('company_registration', 'tax_certificate')),
    storage_path text not null,
    file_name text not null,
    mime_type text not null,
    size_bytes bigint not null default 0 check (size_bytes >= 0 and size_bytes <= 10485760),
    uploaded_at timestamptz not null default now()
);

create table if not exists processing_runs (
    id uuid primary key default gen_random_uuid(),
    vendor_id uuid not null references vendors(id) on delete cascade,
    status text not null check (status in ('APPROVED', 'PENDING', 'REJECTED')),
    summary text not null,
    next_action text,
    follow_up_message text,
    reason_codes jsonb not null default '[]'::jsonb,
    started_at timestamptz not null default now(),
    completed_at timestamptz
);

create table if not exists processing_stages (
    id uuid primary key default gen_random_uuid(),
    run_id uuid not null references processing_runs(id) on delete cascade,
    stage_order integer not null,
    stage_name text not null,
    status text not null check (status in ('PASS', 'FAIL', 'WARNING', 'SKIPPED')),
    message text not null,
    details jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),
    unique (run_id, stage_order)
);

create table if not exists audit_events (
    id uuid primary key default gen_random_uuid(),
    run_id uuid not null references processing_runs(id) on delete cascade,
    event_type text not null,
    message text not null,
    metadata jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now()
);

-- Indexes per DATABASE.md
create index if not exists idx_vendors_status on vendors(status);
create index if not exists idx_vendors_created_at on vendors(created_at desc);
create index if not exists idx_vendors_lower_company_name on vendors(lower(company_name));
create index if not exists idx_vendors_lower_email on vendors(lower(email));
create index if not exists idx_vendors_tax_id on vendors(lower(tax_id));
create index if not exists idx_processing_runs_vendor_started on processing_runs(vendor_id, started_at desc);
create index if not exists idx_processing_stages_run_order on processing_stages(run_id, stage_order);
create index if not exists idx_audit_events_run_created on audit_events(run_id, created_at asc);

-- Security: Enable Row Level Security on all tables.
-- No anon/authenticated policies are created, so Supabase Data API public/anon access is denied by default.
-- The Go backend connects directly via PostgreSQL (DATABASE_URL) / service_role and retains full CRUD access.
alter table vendors enable row level security;
alter table vendor_documents enable row level security;
alter table processing_runs enable row level security;
alter table processing_stages enable row level security;
alter table audit_events enable row level security;

revoke all on table vendors from anon, authenticated;
revoke all on table vendor_documents from anon, authenticated;
revoke all on table processing_runs from anon, authenticated;
revoke all on table processing_stages from anon, authenticated;
revoke all on table audit_events from anon, authenticated;
