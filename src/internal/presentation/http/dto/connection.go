package dto

import "mavlink-device-management-service/internal/domain/connection"

// CreateConnectionRequest is the create body. Extra fields are rejected by binding.
type CreateConnectionRequest struct {
	Description     string `json:"description"`
	DroneID         string `json:"drone_id"`
	DMLinkID        string `json:"dm_link_id"`
	GCSControllerID string `json:"gcs_controller_id"`
}

// ConnectionPackageResponse is the create-package body (download URL only).
type ConnectionPackageResponse struct {
	URL string `json:"url"`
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

// ConnectionListItemResponse is one connection on the list wire.
type ConnectionListItemResponse struct {
	ID                        string            `json:"id"`
	DroneID                   string            `json:"drone_id"`
	DMLinkID                  string            `json:"dm_link_id"`
	GCSControllerID           string            `json:"gcs_controller_id"`
	Status                    string            `json:"status"`
	PresenceStatus            string            `json:"presence_status"`
	CreatedAt                 string            `json:"created_at"`
	UpdatedAt                 string            `json:"updated_at"`
	DroneDisplayName          string            `json:"drone_display_name"`
	DroneType                 string            `json:"drone_type"`
	DMLinkDisplayName         string            `json:"dm_link_display_name"`
	DMLinkIdentifierID        int64             `json:"dm_link_identifier_id"`
	GCSControllerDisplayName  string            `json:"gcs_controller_display_name"`
	GCSControllerIdentifierID int64             `json:"gcs_controller_identifier_id"`
	DMLinkPresence            *PresenceResponse `json:"dm_link_presence"`
	GCSControllerPresence     *PresenceResponse `json:"gcs_controller_presence"`
}

// ConnectionListResponse is a page of connections.
type ConnectionListResponse struct {
	Items []ConnectionListItemResponse `json:"items"`
	Limit int                          `json:"limit"`
	Page  int                          `json:"page"`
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

// FromConnectionListItem maps a list row to the HTTP body with presence always set.
func FromConnectionListItem(item connection.ListItem) ConnectionListItemResponse {
	return ConnectionListItemResponse{
		ID:                        item.ID.String(),
		DroneID:                   item.DroneID.String(),
		DMLinkID:                  item.DMLinkID.String(),
		GCSControllerID:           item.GCSControllerID.String(),
		Status:                    string(item.Status),
		PresenceStatus:            string(item.PresenceStatus),
		CreatedAt:                 rfc3339UTC(item.CreatedAt),
		UpdatedAt:                 rfc3339UTC(item.UpdatedAt),
		DroneDisplayName:          item.DroneDisplayName,
		DroneType:                 item.DroneType,
		DMLinkDisplayName:         item.DMLinkDisplayName,
		DMLinkIdentifierID:        item.DMLinkIdentifierID,
		GCSControllerDisplayName:  item.GCSControllerDisplayName,
		GCSControllerIdentifierID: item.GCSControllerIdentifierID,
		DMLinkPresence:            FromPresence(item.DMLinkPresence),
		GCSControllerPresence:     FromPresence(item.GCSControllerPresence),
	}
}

// FromConnectionListItems maps a page of list rows to HTTP items.
func FromConnectionListItems(items []connection.ListItem) []ConnectionListItemResponse {
	out := make([]ConnectionListItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromConnectionListItem(item))
	}
	return out
}
