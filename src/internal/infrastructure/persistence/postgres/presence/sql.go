package presence

const presenceConnectionColumns = `session_id, endpoint_type, endpoint_id, router_instance_id,
	connected_at, disconnected_at, disconnect_reason, connected_event_id, disconnected_event_id,
	created_at, updated_at`

const (
	sqlPresenceInboxInsert = `
INSERT INTO presence_event_inbox (event_id, received_at)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING`

	sqlPresenceConnectionInsert = `
INSERT INTO presence_connections (
	` + presenceConnectionColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)`

	sqlPresenceConnectionGetBySession = `
SELECT ` + presenceConnectionColumns + `
FROM presence_connections
WHERE session_id = $1`

	sqlPresenceConnectionGetOpenByEndpoint = `
SELECT ` + presenceConnectionColumns + `
FROM presence_connections
WHERE endpoint_type = $1 AND endpoint_id = $2 AND disconnected_at IS NULL
FOR UPDATE`

	sqlPresenceConnectionListOpenOlderThan = `
SELECT ` + presenceConnectionColumns + `
FROM presence_connections
WHERE disconnected_at IS NULL
  AND connected_at <= $1
ORDER BY connected_at
LIMIT $2`

	sqlPresenceConnectionClose = `
UPDATE presence_connections
SET disconnected_at = $2,
	disconnect_reason = $3,
	disconnected_event_id = $4
WHERE session_id = $1 AND disconnected_at IS NULL`
)
