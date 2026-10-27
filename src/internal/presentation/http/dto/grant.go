package dto

import "mavlink-device-management-service/internal/domain/grant"

// CreateGrantRequest is the create body. Extra fields are rejected by binding.
type CreateGrantRequest struct {
	DeviceID string `json:"device_id"`
	GCSID    string `json:"gcs_id"`
}

// GrantResponse is one grant on the wire.
type GrantResponse struct {
	ID            string  `json:"id"`
	DeviceID      string  `json:"device_id"`
	DeviceName    string  `json:"device_name"`
	GCSID         string  `json:"gcs_id"`
	GCSName       string  `json:"gcs_name"`
	Mode          string  `json:"mode"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeactivatedAt *string `json:"deactivated_at"`
	CreatedBy     string  `json:"created_by"`
	UpdatedBy     string  `json:"updated_by"`
	DeactivatedBy *string `json:"deactivated_by"`
}

// GrantListResponse is a page of grants.
type GrantListResponse struct {
	Items []GrantResponse `json:"items"`
	Limit int             `json:"limit"`
	Page  int             `json:"page"`
}

// FromGrant maps a domain grant to the HTTP body.
func FromGrant(g grant.Grant) GrantResponse {
	return GrantResponse{
		ID:            g.ID.String(),
		DeviceID:      g.DeviceID.String(),
		DeviceName:    g.DeviceName,
		GCSID:         g.GCSID.String(),
		GCSName:       g.GCSName,
		Mode:          g.Mode,
		Status:        string(g.Status),
		CreatedAt:     rfc3339UTC(g.CreatedAt),
		UpdatedAt:     rfc3339UTC(g.UpdatedAt),
		DeactivatedAt: rfc3339UTCPtr(g.DeactivatedAt),
		CreatedBy:     g.CreatedBy.String(),
		UpdatedBy:     g.UpdatedBy.String(),
		DeactivatedBy: uuidStringPtr(g.DeactivatedBy),
	}
}

// FromGrants maps a page of grants to HTTP items.
func FromGrants(items []grant.Grant) []GrantResponse {
	out := make([]GrantResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromGrant(item))
	}
	return out
}
