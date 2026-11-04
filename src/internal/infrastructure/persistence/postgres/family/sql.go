package family

const (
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
