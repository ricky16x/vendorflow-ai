-- 003_storage_security.sql
-- Ensures the vendor-documents bucket is private, PDF-only, max 10 MB, and inaccessible to anon/authenticated clients.
-- All document uploads and reads are proxied through the Go backend using SUPABASE_SERVICE_ROLE_KEY.

insert into storage.buckets (id, name, public, file_size_limit, allowed_mime_types)
values (
    'vendor-documents',
    'vendor-documents',
    false,
    10485760,
    array['application/pdf']
)
on conflict (id) do update
set
    public = false,
    file_size_limit = 10485760,
    allowed_mime_types = array['application/pdf'];
