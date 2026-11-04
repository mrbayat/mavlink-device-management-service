package gcscontroller

const gcsControllerColumns = `id, identifier_id, display_name, description, ip, port, status,
	material_enc, enc_key_id, fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const gcsControllerListColumns = `id, identifier_id, display_name, description, ip, port, status,
	fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const (
	sqlGCSControllerInsert = `
INSERT INTO gcs_controllers (
	` + gcsControllerColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6, $7,
	$8, $9, $10, $11, $12,
	$13, $14, $15, $16, $17, $18, $19, $20
)`

	sqlGCSControllerList = `
SELECT ` + gcsControllerListColumns + `
FROM gcs_controllers
WHERE deleted_at IS NULL`

	sqlGCSControllerListAll = `
SELECT ` + gcsControllerListColumns + `
FROM gcs_controllers
WHERE deleted_at IS NULL
ORDER BY id ASC`

	sqlGCSControllerUpdate = `
UPDATE gcs_controllers
SET display_name = $2,
	description = $3,
	ip = $4,
	port = $5,
	status = $6,
	updated_at = $7,
	deactivated_at = $8,
	deleted_at = $9,
	updated_by = $10,
	deactivated_by = $11,
	deleted_by = $12
WHERE id = $1 AND deleted_at IS NULL`

	sqlGCSControllerGet = sqlGCSControllerList + `
AND id = $1`

	sqlGCSControllerGetMaterial = `
SELECT ` + gcsControllerListColumns + `, material_enc, enc_key_id
FROM gcs_controllers
WHERE deleted_at IS NULL AND id = $1`
)
