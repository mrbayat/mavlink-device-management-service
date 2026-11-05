CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY,

    name VARCHAR(200) NOT NULL,
    description TEXT,

    target_service VARCHAR(100),
    target_action VARCHAR(200),

    schedule_type VARCHAR(30) NOT NULL,
    cron_expression VARCHAR(100),
    run_at TIMESTAMPTZ,
    timezone VARCHAR(100) NOT NULL DEFAULT 'UTC',

    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',

    next_run_at TIMESTAMPTZ,
    last_run_at TIMESTAMPTZ,

    max_retries INTEGER NOT NULL DEFAULT 3,
    timeout_seconds INTEGER NOT NULL DEFAULT 300,

    payload JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jobs_due
ON jobs (next_run_at)
WHERE status = 'ACTIVE';

DROP TRIGGER IF EXISTS trigger_jobs_updated_at ON jobs;

CREATE TRIGGER trigger_jobs_updated_at
BEFORE UPDATE ON jobs
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
