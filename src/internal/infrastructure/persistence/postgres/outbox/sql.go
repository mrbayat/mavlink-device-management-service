package outbox

const (
	sqlOutboxInsert = `
INSERT INTO outbox_events (
	id, aggregate_type, aggregate_id, event_type, partition_key,
	payload, status, attempts, last_error, created_at, published_at
) VALUES (
	$1::uuid, $2, $3::uuid, $4, $5,
	$6::jsonb, $7::smallint, $8, $9, $10, $11
)`

	sqlOutboxClaimOldestPolicy = `
SELECT id, aggregate_type, aggregate_id, event_type, partition_key,
	payload, status, attempts, last_error, created_at, published_at
FROM outbox_events
WHERE status = 1
	AND event_type = 'router.policy.published'
ORDER BY created_at ASC, id ASC
LIMIT 1
FOR UPDATE SKIP LOCKED`

	sqlOutboxMarkRetry = `
UPDATE outbox_events
SET attempts = attempts + 1,
	last_error = $2
WHERE id = $1::uuid AND status = 1`

	sqlOutboxMarkPublished = `
UPDATE outbox_events
SET status = 2,
	published_at = now()
WHERE id = ANY($1::uuid[])`
)
