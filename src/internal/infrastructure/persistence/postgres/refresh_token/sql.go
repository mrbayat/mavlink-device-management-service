package refreshtoken

const (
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
)
