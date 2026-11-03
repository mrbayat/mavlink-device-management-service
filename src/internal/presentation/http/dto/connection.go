package dto

import "mavlink-device-management-service/internal/domain/connection"

// CreateConnectionRequest is the create body. Extra fields are rejected by binding.
type CreateConnectionRequest struct {
	Description     string `json:"description"`
	DroneID         string `json:"drone_id"`
	DMLinkID        string `json:"dm_link_id"`
	GCSControllerID string `json:"gcs_controller_id"`
}

// ConnectionResponse is one connection on the wire.
type ConnectionResponse struct {
	ID              string  `json:"id"`
	Description     string  `json:"description"`
	DroneID         string  `json:"drone_id"`
	DMLinkID        string  `json:"dm_link_id"`
	GCSControllerID string  `json:"gcs_controller_id"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	DeactivatedAt   *string `json:"deactivated_at"`
	CreatedBy       string  `json:"created_by"`
	UpdatedBy       string  `json:"updated_by"`
	DeactivatedBy   *string `json:"deactivated_by"`
}

// FromConnection maps a domain connection to the HTTP body.
func FromConnection(c connection.Connection) ConnectionResponse {
	return ConnectionResponse{
		ID:              c.ID.String(),
		Description:     c.Description,
		DroneID:         c.DroneID.String(),
		DMLinkID:        c.DMLinkID.String(),
		GCSControllerID: c.GCSControllerID.String(),
		Status:          string(c.Status),
		CreatedAt:       rfc3339UTC(c.CreatedAt),
		UpdatedAt:       rfc3339UTC(c.UpdatedAt),
		DeactivatedAt:   rfc3339UTCPtr(c.DeactivatedAt),
		CreatedBy:       c.CreatedBy.String(),
		UpdatedBy:       c.UpdatedBy.String(),
		DeactivatedBy:   uuidStringPtr(c.DeactivatedBy),
	}
}
