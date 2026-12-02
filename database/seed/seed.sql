-- seed.sql
-- Optional fictional seed records for local/demo verification

with inserted_vendor as (
    insert into vendors (
        id, company_name, contact_person, email, country, tax_id,
        registration_number, bank_account_holder, bank_account_last4, status
    ) values (
        '11111111-1111-1111-1111-111111111111',
        'Northstar Office Supplies Pvt Ltd',
        'Asha Mehta',
        'asha@northstar-demo.test',
        'IN',
        '27ABCDE1234F1Z5',
        'U74999MH2020PTC123456',
        'Northstar Office Supplies Pvt Ltd',
        '0001',
        'APPROVED'
    )
    on conflict (id) do nothing
    returning id
),
inserted_run as (
    insert into processing_runs (
        id, vendor_id, status, summary, next_action, reason_codes, completed_at
    ) values (
        '22222222-2222-2222-2222-222222222222',
        '11111111-1111-1111-1111-111111111111',
        'APPROVED',
        'All deterministic checks passed. Required documents and consistent vendor details verified.',
        'No further action required for this preliminary review.',
        '["ALL_CHECKS_PASSED"]'::jsonb,
        now()
    )
    on conflict (id) do nothing
    returning id
)
insert into audit_events (run_id, event_type, message)
select id, 'SEED_CREATED', 'Fictional seed vendor record initialized.'
from inserted_run;
