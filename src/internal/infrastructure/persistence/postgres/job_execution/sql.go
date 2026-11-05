package job_execution

const (
	sqlExecutionInsert = `INSERT INTO job_executions (
	id, job_id, scheduled_at, status, attempt_count
) VALUES ($1, $2, $3, $4, $5)`

	sqlExecutionMarkRunning = `UPDATE job_executions
SET status        = $2,
    started_at    = $3,
    attempt_count = $4
WHERE id = $1`

	sqlExecutionComplete = `UPDATE job_executions
SET status        = $2,
    finished_at   = $3,
    error_code    = NULLIF($4, ''),
    error_message = NULLIF($5, ''),
    result        = COALESCE($6, result)
WHERE id = $1`
)
