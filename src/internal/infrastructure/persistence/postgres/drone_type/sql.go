package dronetype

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
