package postgres

const identityColumns = `id, role, fingerprint, status, display_name, description,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	sqlIdentityInsert = `
INSERT INTO identities (
	` + identityColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6,
	$7, $8, $9, $10, $11, $12
)`

	sqlIdentityUpdate = `
UPDATE identities
SET status = $2,
	updated_at = $3,
	deactivated_at = $4,
	updated_by = $5,
	deactivated_by = $6
WHERE id = $1`

	sqlIdentityGet = `
SELECT ` + identityColumns + `
FROM identities
WHERE id = $1`

	sqlIdentityList = `
SELECT ` + identityColumns + `
FROM identities`
)

const grantColumns = `id, device_id, gcs_id, mode, status,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	sqlGrantInsert = `
INSERT INTO grants (
	` + grantColumns + `
) VALUES (
	$1, $2, $3, $4, $5,
	$6, $7, $8, $9, $10, $11
)`

	sqlGrantUpdate = `
UPDATE grants
SET status = $2,
	updated_at = $3,
	deactivated_at = $4,
	updated_by = $5,
	deactivated_by = $6
WHERE id = $1`

	sqlGrantSelect = `
SELECT g.id, g.device_id, g.gcs_id, g.mode, g.status,
	g.created_at, g.updated_at, g.deactivated_at, g.created_by, g.updated_by, g.deactivated_by,
	d.display_name, c.display_name
FROM grants g
INNER JOIN identities d ON d.id = g.device_id
INNER JOIN identities c ON c.id = g.gcs_id`

	sqlGrantGet = sqlGrantSelect + `
WHERE g.id = $1`

	sqlGrantList = sqlGrantSelect
)

const (
	sqlOutboxInsert = `
INSERT INTO outbox_events (
	id, aggregate_type, aggregate_id, event_type, partition_key,
	payload, status, attempts, last_error, created_at, published_at
) VALUES (
	$1::uuid, $2, $3::uuid, $4, $5,
	$6::jsonb, $7::smallint, $8, $9, $10, $11
)`

	sqlOutboxClaimPending = `
SELECT id, aggregate_type, aggregate_id, event_type, partition_key,
	payload, status, attempts, last_error, created_at, published_at
FROM outbox_events
WHERE status = 1
	AND event_type <> 'router.policy.published'
ORDER BY created_at ASC, id ASC
LIMIT $1
FOR UPDATE SKIP LOCKED`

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

	sqlOutboxMarkFailed = `
UPDATE outbox_events
SET attempts = attempts + 1,
	last_error = $2,
	status = CASE WHEN attempts + 1 >= $3 THEN 3 ELSE status END
WHERE id = $1::uuid AND status = 1`
)

const (
	sqlIdentityListAll = `
SELECT ` + identityColumns + `
FROM identities
ORDER BY id ASC`

	sqlGrantListAll = sqlGrantSelect + `
ORDER BY g.device_id ASC, g.gcs_id ASC`

	sqlPolicyBumpRevision = `
UPDATE router_policy_counter
SET revision = revision + 1
WHERE id = true
RETURNING revision`

	sqlPolicyInsert = `
INSERT INTO router_policy_publications (
	id, revision, description, published_by, published_at,
	snapshot, status, created_at, updated_at
) VALUES (
	$1::uuid, $2, $3, NULL, $4,
	$5::jsonb, $6, $7, $8
)`

	sqlPolicyMarkStatus = `
UPDATE router_policy_publications
SET status = $2
WHERE id = $1::uuid`

	sqlPolicyList = `
SELECT id, revision, description, published_by, published_at,
	status, created_at, updated_at
FROM router_policy_publications`

	sqlPolicyGet = `
SELECT id, revision, description, published_by, published_at,
	snapshot, status, created_at, updated_at
FROM router_policy_publications
WHERE id = $1::uuid`
)
