package job

const jobColumns = `id, name, COALESCE(description, ''),
	COALESCE(target_service, ''), COALESCE(target_action, ''),
	schedule_type, COALESCE(cron_expression, ''), run_at, timezone,
	status, next_run_at, last_run_at,
	max_retries, timeout_seconds, payload,
	created_at, updated_at`

const (
	sqlJobClaimDue = `SELECT ` + jobColumns + `
FROM jobs
WHERE status = 'ACTIVE'
  AND next_run_at IS NOT NULL
  AND next_run_at <= $1
ORDER BY next_run_at
LIMIT $2
FOR UPDATE SKIP LOCKED`

	sqlJobListUnscheduled = `SELECT ` + jobColumns + `
FROM jobs
WHERE status = 'ACTIVE'
  AND next_run_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED`

	sqlJobReschedule = `UPDATE jobs
SET next_run_at = $2,
    last_run_at = COALESCE($3, last_run_at),
    status      = $4
WHERE id = $1`
)
