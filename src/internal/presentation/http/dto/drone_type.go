package dto

import "mavlink-device-management-service/internal/domain/dronetype"

// DroneTypeResponse is one drone type on the wire.
type DroneTypeResponse struct {
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// DroneTypeListResponse is the full drone type catalog.
type DroneTypeListResponse struct {
	Items []DroneTypeResponse `json:"items"`
}

// FromDroneType maps a domain drone type to the HTTP body.
func FromDroneType(t dronetype.DroneType) DroneTypeResponse {
	return DroneTypeResponse{
		Name:      t.Name,
		CreatedAt: rfc3339UTC(t.CreatedAt),
		UpdatedAt: rfc3339UTC(t.UpdatedAt),
	}
}

// FromDroneTypes maps drone types to HTTP items.
func FromDroneTypes(items []dronetype.DroneType) []DroneTypeResponse {
	out := make([]DroneTypeResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromDroneType(item))
	}
	return out
}
