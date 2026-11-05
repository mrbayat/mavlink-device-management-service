package softwarepackage

const softwarePackageColumns = `id, name, description, software_type, os_type, version, status, is_latest,
	checksum, binary_data, original_filename, content_type, file_format, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

// List omits binary_data and detail-only fields so pages stay small.
const softwarePackageListColumns = `id, name, software_type, os_type, version, status, is_latest,
	content_type, file_format, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

// Get omits binary_data but keeps detail metadata for mutate responses.
const softwarePackageGetColumns = `id, name, description, software_type, os_type, version, status, is_latest,
	checksum, original_filename, content_type, file_format, file_size,
	created_at, updated_at, deactivated_at, created_by, updated_by, deactivated_by`

const (
	sqlSoftwarePackageInsert = `
INSERT INTO software_packages (
	` + softwarePackageColumns + `
) VALUES (
	$1, $2, $3, $4, $5, $6, $7, $8,
	$9, $10, $11, $12, $13, $14,
	$15, $16, $17, $18, $19, $20
)`

	sqlSoftwarePackageGet = `
SELECT ` + softwarePackageGetColumns + `
FROM software_packages
WHERE id = $1`

	sqlSoftwarePackageGetWithBinary = `
SELECT ` + softwarePackageColumns + `
FROM software_packages
WHERE id = $1`

	sqlSoftwarePackageGetLatestWithBinary = `
SELECT ` + softwarePackageColumns + `
FROM software_packages
WHERE software_type = $1
	AND os_type = $2
	AND is_latest
	AND status = 'ACTIVE'
LIMIT 1`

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
