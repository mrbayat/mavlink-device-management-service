-- Seeded operator. password_hash is replaced by cmd/migrate from
-- SUPERADMIN_PASSWORD before this file is applied. The committed file keeps
-- only the placeholder.
INSERT INTO users (
    id, username, password_hash, fullname, role, status,
    created_at, updated_at, created_by, updated_by,
    failed_attempts, locked_until
) VALUES (
    '01900000-0000-7000-8000-000000000002',
    'superadmin',
    '{{SUPERADMIN_PASSWORD_HASH}}',
    'Super Admin',
    'SUPERADMIN',
    'ACTIVE',
    NOW(),
    NOW(),
    '01900000-0000-7000-8000-000000000002',
    '01900000-0000-7000-8000-000000000002',
    0,
    NULL
);
