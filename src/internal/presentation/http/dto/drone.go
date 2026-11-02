package dto

import "mavlink-device-management-service/internal/domain/drone"

// CreateDroneRequest is the create body. Extra fields are rejected by binding.
type CreateDroneRequest struct {
	DisplayName string `json:"display_name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// UpdateDroneRequest is the update body. Extra fields are rejected by binding.
type UpdateDroneRequest struct {
	DisplayName string `json:"display_name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// DroneResponse is one drone on the wire.
type DroneResponse struct {
	ID            string  `json:"id"`
	DisplayName   string  `json:"display_name"`
	Type          string  `json:"type"`
	Description   string  `json:"description"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeactivatedAt *string `json:"deactivated_at"`
	CreatedBy     string  `json:"created_by"`
	UpdatedBy     string  `json:"updated_by"`
	DeactivatedBy *string `json:"deactivated_by"`
}

// DroneListResponse is a page of drones.
type DroneListResponse struct {
	Items []DroneResponse `json:"items"`
	Limit int             `json:"limit"`
	Page  int             `json:"page"`
}

// FromDrone maps a domain drone to the HTTP body.
func FromDrone(d drone.Drone) DroneResponse {
	return DroneResponse{
		ID:            d.ID.String(),
		DisplayName:   d.DisplayName,
		Type:          d.Type,
		Description:   d.Description,
		Status:        string(d.Status),
		CreatedAt:     rfc3339UTC(d.CreatedAt),
		UpdatedAt:     rfc3339UTC(d.UpdatedAt),
		DeactivatedAt: rfc3339UTCPtr(d.DeactivatedAt),
		CreatedBy:     d.CreatedBy.String(),
		UpdatedBy:     d.UpdatedBy.String(),
		DeactivatedBy: uuidStringPtr(d.DeactivatedBy),
	}
}

// FromDrones maps a page of drones to HTTP items.
func FromDrones(items []drone.Drone) []DroneResponse {
	out := make([]DroneResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromDrone(item))
	}
	return out
}
