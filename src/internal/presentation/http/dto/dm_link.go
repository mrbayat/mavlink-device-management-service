package dto

import "mavlink-device-management-service/internal/domain/dmlink"

// CreateDMLinkRequest is the create body. Extra fields are rejected by binding.
type CreateDMLinkRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

// DMLinkResponse is one DM Link on the wire (no PEM or sealed material).
type DMLinkResponse struct {
	ID            string  `json:"id"`
	IdentifierID  int64   `json:"identifier_id"`
	DisplayName   string  `json:"display_name"`
	Description   string  `json:"description"`
	Status        string  `json:"status"`
	Fingerprint   string  `json:"fingerprint"`
	NotBefore     string  `json:"not_before"`
	NotAfter      string  `json:"not_after"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeactivatedAt *string `json:"deactivated_at"`
	CreatedBy     string  `json:"created_by"`
	UpdatedBy     string  `json:"updated_by"`
	DeactivatedBy *string `json:"deactivated_by"`
}

// FromDMLink maps a domain DM Link to the HTTP body.
func FromDMLink(l dmlink.Link) DMLinkResponse {
	return DMLinkResponse{
		ID:            l.ID.String(),
		IdentifierID:  l.IdentifierID,
		DisplayName:   l.DisplayName,
		Description:   l.Description,
		Status:        string(l.Status),
		Fingerprint:   l.Fingerprint,
		NotBefore:     rfc3339UTC(l.NotBefore),
		NotAfter:      rfc3339UTC(l.NotAfter),
		CreatedAt:     rfc3339UTC(l.CreatedAt),
		UpdatedAt:     rfc3339UTC(l.UpdatedAt),
		DeactivatedAt: rfc3339UTCPtr(l.DeactivatedAt),
		CreatedBy:     l.CreatedBy.String(),
		UpdatedBy:     l.UpdatedBy.String(),
		DeactivatedBy: uuidStringPtr(l.DeactivatedBy),
	}
}
