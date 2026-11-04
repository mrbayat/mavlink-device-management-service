package connection

const connectionColumns = `id, description, drone_id, dm_link_id, gcs_controller_id, status,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	sqlConnectionInsert = `
INSERT INTO connections (
	` + connectionColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6,
	$7, $8, $9, $10, $11, $12
)`

	sqlConnectionGet = `
SELECT ` + connectionColumns + `
FROM connections
WHERE id = $1`

	sqlConnectionUpdate = `
UPDATE connections
SET description = $2,
	drone_id = $3,
	dm_link_id = $4,
	gcs_controller_id = $5,
	status = $6,
	updated_at = $7,
	deactivated_at = $8,
	updated_by = $9,
	deactivated_by = $10
WHERE id = $1`

	sqlConnectionList = `
SELECT
	c.id, c.drone_id, c.dm_link_id, c.gcs_controller_id, c.status, c.created_at, c.updated_at,
	COALESCE(d.display_name, ''), COALESCE(d.drone_type, ''),
	COALESCE(l.display_name, ''), COALESCE(l.identifier_id, 0),
	COALESCE(g.display_name, ''), COALESCE(g.identifier_id, 0)
FROM connections c
LEFT JOIN drones d ON d.id = c.drone_id AND d.deleted_at IS NULL
LEFT JOIN dm_links l ON l.id = c.dm_link_id AND l.deleted_at IS NULL
LEFT JOIN gcs_controllers g ON g.id = c.gcs_controller_id AND g.deleted_at IS NULL
ORDER BY c.created_at ASC, c.id ASC
LIMIT $1 OFFSET $2`

	sqlConnectionListAll = `
SELECT ` + connectionColumns + `
FROM connections
ORDER BY dm_link_id ASC, gcs_controller_id ASC, id ASC`
)
