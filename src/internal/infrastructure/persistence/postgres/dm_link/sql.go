package dmlink

const dmLinkColumns = `id, identifier_id, display_name, description, client_link, status,
	material_enc, enc_key_id, fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const dmLinkListColumns = `id, identifier_id, display_name, description, client_link, status,
	fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const (
	sqlDMLinkInsert = `
INSERT INTO dm_links (
	` + dmLinkColumns + `
) VALUES (
	$1, $2, $3, $4, $5::jsonb, $6,
	$7, $8, $9, $10, $11,
	$12, $13, $14, $15, $16, $17, $18, $19
)`

	sqlDMLinkList = `
SELECT ` + dmLinkListColumns + `
FROM dm_links
WHERE deleted_at IS NULL`

	sqlDMLinkListAll = `
SELECT ` + dmLinkListColumns + `
FROM dm_links
WHERE deleted_at IS NULL
ORDER BY id ASC`

	sqlDMLinkUpdate = `
UPDATE dm_links
SET display_name = $2,
	description = $3,
	status = $4,
	updated_at = $5,
	deactivated_at = $6,
	deleted_at = $7,
	updated_by = $8,
	deactivated_by = $9,
	deleted_by = $10
WHERE id = $1 AND deleted_at IS NULL`

	sqlDMLinkGet = sqlDMLinkList + `
AND id = $1`

	sqlDMLinkGetMaterial = `
SELECT ` + dmLinkListColumns + `, material_enc, enc_key_id
FROM dm_links
WHERE deleted_at IS NULL AND id = $1`
)
