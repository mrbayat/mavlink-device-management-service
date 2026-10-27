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
FROM identities
ORDER BY created_at ASC, id ASC
LIMIT $1 OFFSET $2`
)
