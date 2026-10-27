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
