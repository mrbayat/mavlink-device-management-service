package connection

const connectionColumns = `id, description, drone_id, dm_link_id, gcs_controller_id, status,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	dmOnlineExpr  = `COALESCE(dm_pes.online, FALSE)`
	gcsOnlineExpr = `COALESCE(gcs_pes.online, FALSE)`
)

const dmPresenceSelect = dmOnlineExpr + `,
	dm_pes.current_session_id,
	dm_pes.router_instance_id,
	dm_pes.last_connected_at,
	dm_pes.last_disconnected_at,
	dm_pes.last_disconnect_reason,
	dm_pes.updated_at`

const gcsPresenceSelect = gcsOnlineExpr + `,
	gcs_pes.current_session_id,
	gcs_pes.router_instance_id,
	gcs_pes.last_connected_at,
	gcs_pes.last_disconnected_at,
	gcs_pes.last_disconnect_reason,
	gcs_pes.updated_at`

const connectionPresenceStatusExpr = `CASE
	WHEN ` + dmOnlineExpr + ` AND ` + gcsOnlineExpr + ` THEN 'online'
	WHEN NOT ` + dmOnlineExpr + ` AND NOT ` + gcsOnlineExpr + ` THEN 'offline'
	ELSE 'partial'
END`

const connectionPresenceSortExpr = `CASE
	WHEN ` + dmOnlineExpr + ` AND ` + gcsOnlineExpr + ` THEN 0
	WHEN ` + dmOnlineExpr + ` <> ` + gcsOnlineExpr + ` THEN 1
	ELSE 2
END`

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

	sqlConnectionListFrom = `
FROM connections c
LEFT JOIN drones d ON d.id = c.drone_id AND d.deleted_at IS NULL
LEFT JOIN dm_links l ON l.id = c.dm_link_id AND l.deleted_at IS NULL
LEFT JOIN gcs_controllers g ON g.id = c.gcs_controller_id AND g.deleted_at IS NULL
LEFT JOIN presence_endpoint_status dm_pes
  ON dm_pes.endpoint_id = c.dm_link_id
 AND dm_pes.endpoint_type = 'dm_link'
LEFT JOIN presence_endpoint_status gcs_pes
  ON gcs_pes.endpoint_id = c.gcs_controller_id
 AND gcs_pes.endpoint_type = 'gcs_controller'`

	sqlConnectionListBase = `
SELECT
	c.id, c.drone_id, c.dm_link_id, c.gcs_controller_id, c.status, c.created_at, c.updated_at,
	COALESCE(d.display_name, ''), COALESCE(d.drone_type, ''),
	COALESCE(l.display_name, ''), COALESCE(l.identifier_id, 0),
	COALESCE(g.display_name, ''), COALESCE(g.identifier_id, 0),
	` + dmPresenceSelect + `,
	` + gcsPresenceSelect + `
` + sqlConnectionListFrom

	sqlConnectionListAll = `
SELECT ` + connectionColumns + `
FROM connections
ORDER BY dm_link_id ASC, gcs_controller_id ASC, id ASC`
)
