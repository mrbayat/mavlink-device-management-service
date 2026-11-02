package dronetype

import "time"

// Canonical seed names for drone_types.
const (
	NameVTOL       = "VTOL"
	NameFixedWing  = "FIXED_WING"
	NameMultirotor = "MULTIROTOR"
)

// DroneType is one catalog row keyed by name.
type DroneType struct {
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
