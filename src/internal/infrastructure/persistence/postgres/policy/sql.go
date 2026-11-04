package policy

const (
	sqlPolicyBumpRevision = `
UPDATE router_policy_counter
SET revision = revision + 1
WHERE id = true
RETURNING revision`

	sqlPolicyInsert = `
INSERT INTO router_policy_publications (
	id, revision, published_by, published_at,
	snapshot, status, created_at, updated_at
) VALUES (
	$1::uuid, $2, $3, $4,
	$5::jsonb, $6, $7, $8
)`

	sqlPolicyMarkStatus = `
UPDATE router_policy_publications
SET status = $2
WHERE id = $1::uuid`

	sqlPolicyList = `
SELECT id, revision, published_by, published_at,
	status, created_at, updated_at
FROM router_policy_publications`

	sqlPolicyGet = `
SELECT id, revision, published_by, published_at,
	snapshot, status, created_at, updated_at
FROM router_policy_publications
WHERE id = $1::uuid`
)
