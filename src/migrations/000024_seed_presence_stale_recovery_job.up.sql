-- Closes open presence_connections whose router_instance Redis key has expired.
-- next_run_at left NULL so the scheduler plans the first run at startup.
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
    'a0000000-0000-4000-8000-000000000002',
    'presence-stale-recovery',
    'Close orphan open presence_connections after router crash (Redis router key missing)',
    'mavlink-device-management-service',
    'presence-stale-recovery',
    'CRON',
    '@every 30s',
    'UTC',
    'ACTIVE',
    60,
    0,
    '{"min_age":"45s","batch_size":200}'::jsonb
) ON CONFLICT (id) DO NOTHING;
