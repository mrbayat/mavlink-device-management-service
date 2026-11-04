package drone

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
