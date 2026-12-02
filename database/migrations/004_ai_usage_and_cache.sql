-- 004_ai_usage_and_cache.sql
-- Adds document-hash extraction caching (idempotency) and token/cost usage tracking

create table if not exists document_extractions (
    id uuid primary key default gen_random_uuid(),
    document_hash text not null,
    model text not null,
    status text not null check (status in ('COMPLETED', 'UNAVAILABLE', 'INVALID_RESPONSE', 'SKIPPED')),
    extracted_fields jsonb not null default '[]'::jsonb,
    extraction_confidence text not null default 'MEDIUM',
    input_tokens integer not null default 0,
    output_tokens integer not null default 0,
    duration_ms integer not null default 0,
    attempts integer not null default 1,
    error_message text,
    created_at timestamptz not null default now(),
    unique (document_hash, model)
);

create index if not exists idx_document_extractions_hash_model on document_extractions(document_hash, model);

alter table document_extractions enable row level security;
revoke all on table document_extractions from anon, authenticated;

alter table ai_extractions
    add column if not exists input_tokens integer not null default 0,
    add column if not exists output_tokens integer not null default 0,
    add column if not exists duration_ms integer not null default 0,
    add column if not exists attempts integer not null default 1,
    add column if not exists cache_hits integer not null default 0,
    add column if not exists document_hashes jsonb not null default '[]'::jsonb;
