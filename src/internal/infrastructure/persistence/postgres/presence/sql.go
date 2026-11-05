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

	// MarkOnline always promotes; preserves last_disconnected_* on conflict.
	sqlPresenceEndpointStatusMarkOnline = `
INSERT INTO presence_endpoint_status (
	endpoint_type, endpoint_id, online, current_session_id, router_instance_id,
	last_connected_at, last_disconnected_at, last_disconnect_reason, created_at, updated_at
) VALUES (
	$1, $2, TRUE, $3, $4, $5, NULL, NULL, $6, $6
)
ON CONFLICT (endpoint_type, endpoint_id) DO UPDATE SET
	online = TRUE,
	current_session_id = EXCLUDED.current_session_id,
	router_instance_id = EXCLUDED.router_instance_id,
	last_connected_at = EXCLUDED.last_connected_at`

	// MarkOffline inserts when missing; on conflict updates only if still on the same session.
	sqlPresenceEndpointStatusMarkOfflineIfSession = `
INSERT INTO presence_endpoint_status (
	endpoint_type, endpoint_id, online, current_session_id, router_instance_id,
	last_connected_at, last_disconnected_at, last_disconnect_reason, created_at, updated_at
) VALUES (
	$1, $2, FALSE, NULL, $3, NULL, $4, $5, $6, $6
)
ON CONFLICT (endpoint_type, endpoint_id) DO UPDATE SET
	online = FALSE,
	current_session_id = NULL,
	last_disconnected_at = EXCLUDED.last_disconnected_at,
	last_disconnect_reason = EXCLUDED.last_disconnect_reason
WHERE presence_endpoint_status.online = TRUE
  AND presence_endpoint_status.current_session_id = $7`
)
