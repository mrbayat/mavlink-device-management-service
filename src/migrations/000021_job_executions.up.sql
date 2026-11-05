CREATE TABLE IF NOT EXISTS job_executions (
    id UUID PRIMARY KEY,

    job_id UUID NOT NULL
        REFERENCES jobs(id),

    scheduled_at TIMESTAMPTZ NOT NULL,

    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,

    status VARCHAR(30) NOT NULL,

    attempt_count INTEGER NOT NULL DEFAULT 0,

    error_code VARCHAR(100),
    error_message TEXT,

    result JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_job_executions_job_id
ON job_executions (job_id);

CREATE INDEX IF NOT EXISTS idx_job_executions_status
ON job_executions (status);
