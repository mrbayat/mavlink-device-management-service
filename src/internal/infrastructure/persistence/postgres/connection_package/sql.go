package connectionpackage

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
