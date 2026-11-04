package postgres

const (
	sqlOutboxInsert = `
INSERT INTO outbox_events (
	id, aggregate_type, aggregate_id, event_type, partition_key,
	payload, status, attempts, last_error, created_at, published_at
) VALUES (
	$1::uuid, $2, $3::uuid, $4, $5,
	$6::jsonb, $7::smallint, $8, $9, $10, $11
)`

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
)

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

const userColumns = `id, username, password_hash, fullname, role, status,
	created_at, updated_at, created_by, updated_by, failed_attempts, locked_until`

const (
	sqlUserInsert = `
INSERT INTO users (
	` + userColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6,
	$7, $8, $9, $10, $11, $12
)`

	sqlUserUpdate = `
UPDATE users
SET password_hash = $2,
	fullname = $3,
	role = $4,
	status = $5,
	updated_by = $6,
	failed_attempts = $7,
	locked_until = $8
WHERE id = $1`

	sqlUserGet = `
SELECT ` + userColumns + `
FROM users
WHERE id = $1`

	sqlUserGetForUpdate = sqlUserGet + `
FOR UPDATE`

	sqlUserGetByUsername = `
SELECT ` + userColumns + `
FROM users
WHERE username = $1`

	sqlUserList = `
SELECT ` + userColumns + `
FROM users`

	sqlRefreshInsert = `
INSERT INTO refresh_tokens (
	token_hash, jti, user_id, session_id, role, expires_at, created_at,
	revoked_at, is_active, replaced_by_jti, successor_token_enc, successor_key_id,
	superseded_at, generation, family_id
) VALUES (
	$1, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7,
	$8, $9, $10, $11, $12,
	$13, $14, $15
)`

	sqlRefreshGetByJTIForUpdate = `
SELECT token_hash, jti, user_id, session_id, role, expires_at, created_at,
	revoked_at, is_active, replaced_by_jti, successor_token_enc, successor_key_id,
	superseded_at, generation, family_id
FROM refresh_tokens
WHERE jti = $1::uuid
FOR UPDATE`

	sqlRefreshHeadGeneration = `
SELECT COALESCE(MAX(generation), 0)
FROM refresh_tokens
WHERE family_id = $1::uuid`

	sqlRefreshSupersede = `
UPDATE refresh_tokens
SET is_active = false,
	revoked_at = $2,
	superseded_at = $2,
	replaced_by_jti = $3::uuid,
	successor_token_enc = $4,
	successor_key_id = $5
WHERE token_hash = $1`

	sqlRefreshRevokeActiveByFamily = `
UPDATE refresh_tokens
SET is_active = false,
	revoked_at = $2
WHERE family_id = $1::uuid
	AND is_active
	AND revoked_at IS NULL`

	sqlFamilyInsert = `
INSERT INTO refresh_token_families (
	family_id, user_id, session_id, created_at, revoked_at, revoked_reason, abuse_count
) VALUES (
	$1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7
)`

	sqlFamilyGet = `
SELECT family_id, user_id, session_id, created_at, revoked_at, revoked_reason, abuse_count
FROM refresh_token_families
WHERE family_id = $1::uuid`

	sqlFamilyIncrementAbuse = `
UPDATE refresh_token_families
SET abuse_count = abuse_count + 1
WHERE family_id = $1::uuid
RETURNING abuse_count`

	sqlFamilyResetAbuse = `
UPDATE refresh_token_families
SET abuse_count = 0
WHERE family_id = $1::uuid AND abuse_count <> 0`

	sqlFamilyExistsByUserSession = `
SELECT EXISTS (
	SELECT 1 FROM refresh_token_families
	WHERE user_id = $1::uuid AND session_id = $2::uuid
)`

	sqlFamilyRevoke = `
UPDATE refresh_token_families
SET revoked_at = $2,
	revoked_reason = $3
WHERE family_id = $1::uuid AND revoked_at IS NULL`

	sqlFamilyIDsByUser = `
SELECT family_id
FROM refresh_token_families
WHERE user_id = $1::uuid`

	sqlFamilyIDsByUserSession = `
SELECT family_id
FROM refresh_token_families
WHERE user_id = $1::uuid AND session_id = $2::uuid`
)

const softwarePackageColumns = `id, name, description, software_type, os_type, version, status, is_latest,
	checksum, binary_data, original_filename, content_type, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

// List omits binary_data and detail-only fields so pages stay small.
const softwarePackageListColumns = `id, name, software_type, os_type, version, status, is_latest,
	content_type, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

// Get omits binary_data but keeps detail metadata for mutate responses.
const softwarePackageGetColumns = `id, name, description, software_type, os_type, version, status, is_latest,
	checksum, original_filename, content_type, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	sqlSoftwarePackageInsert = `
INSERT INTO software_packages (
	` + softwarePackageColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6, $7, $8,
	$9, $10, $11, $12, $13,
	$14, $15, $16, $17, $18, $19
)`

	sqlSoftwarePackageGet = `
SELECT ` + softwarePackageGetColumns + `
FROM software_packages
WHERE id = $1`

	sqlSoftwarePackageGetWithBinary = `
SELECT ` + softwarePackageColumns + `
FROM software_packages
WHERE id = $1`

	sqlSoftwarePackageUpdate = `
UPDATE software_packages
SET status = $2,
	updated_at = $3,
	deactivated_at = $4,
	updated_by = $5,
	deactivated_by = $6
WHERE id = $1`

	sqlSoftwarePackageClearLatest = `
UPDATE software_packages
SET is_latest = false
WHERE software_type = $1
	AND os_type = $2
	AND is_latest`

	sqlSoftwarePackageList = `
SELECT ` + softwarePackageListColumns + `
FROM software_packages`

	sqlSoftwarePackageDelete = `
DELETE FROM software_packages
WHERE id = $1`
)

const (
	sqlSystemSettingsGet = `
SELECT ca_config_enc, server_config_enc, ca_enc_key_id, router_address, agent_cert_config, gcs_connector_cert_config, created_at, updated_at
FROM system_settings
WHERE id = true`
)

const droneTypeColumns = `name, created_at, updated_at`

const (
	sqlDroneTypeList = `
SELECT ` + droneTypeColumns + `
FROM drone_types
ORDER BY name ASC`

	sqlDroneTypeExists = `
SELECT EXISTS (
	SELECT 1
	FROM drone_types
	WHERE name = $1
)`
)

const droneColumns = `id, display_name, drone_type, description, status,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const (
	sqlDroneInsert = `
INSERT INTO drones (
	` + droneColumns + `
) VALUES (
	$1, $2, $3, $4, $5,
	$6, $7, $8, $9, $10, $11, $12, $13
)`

	sqlDroneUpdate = `
UPDATE drones
SET display_name = $2,
	drone_type = $3,
	description = $4,
	status = $5,
	updated_at = $6,
	deactivated_at = $7,
	deleted_at = $8,
	updated_by = $9,
	deactivated_by = $10,
	deleted_by = $11
WHERE id = $1 AND deleted_at IS NULL`

	sqlDroneList = `
SELECT ` + droneColumns + `
FROM drones
WHERE deleted_at IS NULL`

	sqlDroneGet = sqlDroneList + `
AND id = $1`
)

const (
	sqlIdentifierCounterBump = `
UPDATE identifier_counters
SET value = value + 1
WHERE type = $1
RETURNING value`
)

const dmLinkColumns = `id, identifier_id, display_name, description, status,
	material_enc, enc_key_id, fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const dmLinkListColumns = `id, identifier_id, display_name, description, status,
	fingerprint, not_before, not_after,
	created_at, updated_at, deactivated_at, deleted_at, created_by, updated_by, deactivated_by, deleted_by`

const (
	sqlDMLinkInsert = `
INSERT INTO dm_links (
	` + dmLinkColumns + `
) VALUES (
	$1, $2, $3, $4, $5,
	$6, $7, $8, $9, $10,
	$11, $12, $13, $14, $15, $16, $17, $18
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

const connectionPackageColumns = `id, connection_id, name, binary_data, created_at, created_by, expires_at, used, used_at`

const (
	sqlConnectionPackageInsert = `
INSERT INTO connection_packages (
	` + connectionPackageColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6, $7, $8, $9
)`

	sqlConnectionPackageGetWithBinary = `
SELECT ` + connectionPackageColumns + `
FROM connection_packages
WHERE id = $1`

	sqlConnectionPackageMarkUsed = `
UPDATE connection_packages
SET used = TRUE, used_at = $2
WHERE id = $1 AND used = FALSE`
)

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

	sqlPresenceConnectionClose = `
UPDATE presence_connections
SET disconnected_at = $2,
	disconnect_reason = $3,
	disconnected_event_id = $4
WHERE session_id = $1 AND disconnected_at IS NULL`
)
