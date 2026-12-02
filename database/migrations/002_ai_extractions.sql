-- 002_ai_extractions.sql
-- Stores structured AI document extraction metadata and discrepancies

create table if not exists ai_extractions (
    id uuid primary key default gen_random_uuid(),
    run_id uuid not null references processing_runs(id) on delete cascade,
    status text not null check (status in ('COMPLETED', 'UNAVAILABLE', 'INVALID_RESPONSE', 'SKIPPED')),
    provider text not null default 'google_gemini',
    model text not null default '',
    documents_processed integer not null default 0,
    fields_extracted jsonb not null default '[]'::jsonb,
    discrepancies jsonb not null default '[]'::jsonb,
    error_message text,
    created_at timestamptz not null default now()
);

create index if not exists idx_ai_extractions_run_id on ai_extractions(run_id);

-- Security: Enable Row Level Security and deny anon/authenticated access.
alter table ai_extractions enable row level security;
revoke all on table ai_extractions from anon, authenticated;
