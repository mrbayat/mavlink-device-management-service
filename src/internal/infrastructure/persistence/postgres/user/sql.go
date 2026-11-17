package user

const userColumns = `id, username, password_hash, fullname, role, status,
	created_at, updated_at, created_by, updated_by, failed_attempts, locked_until,
	last_activity_at, last_login, last_logout, online`

const (
	sqlUserInsert = `
INSERT INTO users (
	` + userColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6,
	$7, $8, $9, $10, $11, $12, $13, $14, $15, $16
)`

	sqlUserUpdate = `
UPDATE users
SET password_hash = $2,
	fullname = $3,
	role = $4,
	status = $5,
	updated_by = $6,
	failed_attempts = $7,
	locked_until = $8,
	last_login = $9
WHERE id = $1`

	sqlUserTouchLastActivity = `
UPDATE users
SET last_activity_at = $2
WHERE id = $1`

	sqlUserTouchLastLogout = `
UPDATE users
SET last_logout = $2
WHERE id = $1`

	sqlUserSetPresence = `
UPDATE users
SET online = $2,
	last_activity_at = $3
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
)
