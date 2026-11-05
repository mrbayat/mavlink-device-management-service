-- Smoke-target job kept PAUSED so the registry path is testable without
-- firing on every Management instance. Activate and set next_run_at to run.
INSERT INTO jobs (
    id,
    name,
    description,
    target_service,
    target_action,
    schedule_type,
    cron_expression,
    timezone,
    status,
    timeout_seconds,
    max_retries,
    payload
) VALUES (
    'a0000000-0000-4000-8000-000000000001',
    'smoke-log',
    'Local log runner smoke job (PAUSED by default)',
    'mavlink-device-management-service',
    'log',
    'CRON',
    '@every 1m',
    'UTC',
    'PAUSED',
    30,
    0,
    '{"message":"scheduler smoke"}'::jsonb
) ON CONFLICT (id) DO NOTHING;
