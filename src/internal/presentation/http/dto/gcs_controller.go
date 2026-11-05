package dto

import (
	"mavlink-device-management-service/internal/domain/gcscontroller"
)

// CreateGCSControllerRequest is the create body. Extra fields are rejected by binding.
type CreateGCSControllerRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
}

// UpdateGCSControllerRequest is the update body. Extra fields are rejected by binding.
type UpdateGCSControllerRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
}

// GCSControllerResponse is one GCS Controller on the wire (no PEM or sealed material).
type GCSControllerResponse struct {
	ID              string            `json:"id"`
	IdentifierID    int64             `json:"identifier_id"`
	DisplayName     string            `json:"display_name"`
	Description     string            `json:"description"`
	IP              string            `json:"ip"`
	Port            int               `json:"port"`
	Status          string            `json:"status"`
	Fingerprint     string            `json:"fingerprint"`
	NotBefore       string            `json:"not_before"`
	NotAfter        string            `json:"not_after"`
	DaysUntilExpiry int               `json:"days_until_expiry"`
	CreatedAt       string            `json:"created_at"`
	UpdatedAt       string            `json:"updated_at"`
	DeactivatedAt   *string           `json:"deactivated_at"`
	CreatedBy       string            `json:"created_by"`
	UpdatedBy       string            `json:"updated_by"`
	DeactivatedBy   *string           `json:"deactivated_by"`
	Presence        *PresenceResponse `json:"presence,omitempty"`
}

// GCSControllerListResponse is a page of GCS Controllers.
type GCSControllerListResponse struct {
	Items []GCSControllerResponse `json:"items"`
	Limit int                     `json:"limit"`
	Page  int                     `json:"page"`
}

// GCSControllerMaterialResponse is decrypted client-certificate material for one controller.
type GCSControllerMaterialResponse struct {
	ID          string `json:"id"`
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

// FromGCSController maps a domain GCS Controller to the HTTP body (Get/mutations omit presence).
func FromGCSController(c gcscontroller.Controller) GCSControllerResponse {
	return GCSControllerResponse{
		ID:              c.ID.String(),
		IdentifierID:    c.IdentifierID,
		DisplayName:     c.DisplayName,
		Description:     c.Description,
		IP:              c.IP,
		Port:            c.Port,
		Status:          string(c.Status),
		Fingerprint:     c.Fingerprint,
		NotBefore:       rfc3339UTC(c.NotBefore),
		NotAfter:        rfc3339UTC(c.NotAfter),
		DaysUntilExpiry: daysUntilExpiry(c.NotAfter),
		CreatedAt:       rfc3339UTC(c.CreatedAt),
		UpdatedAt:       rfc3339UTC(c.UpdatedAt),
		DeactivatedAt:   rfc3339UTCPtr(c.DeactivatedAt),
		CreatedBy:       c.CreatedBy.String(),
		UpdatedBy:       c.UpdatedBy.String(),
		DeactivatedBy:   uuidStringPtr(c.DeactivatedBy),
	}
}

// FromGCSControllers maps a page of GCS Controllers to HTTP items with presence always set.
func FromGCSControllers(items []gcscontroller.Controller) []GCSControllerResponse {
	out := make([]GCSControllerResponse, 0, len(items))
	for _, item := range items {
		resp := FromGCSController(item)
		resp.Presence = FromPresence(item.Presence)
		out = append(out, resp)
	}
	return out
}

// FromGCSControllerMaterial maps decrypted certificate material to the HTTP body.
func FromGCSControllerMaterial(c gcscontroller.Controller) GCSControllerMaterialResponse {
	return GCSControllerMaterialResponse{
		ID:          c.ID.String(),
		Certificate: c.Certificate,
		PrivateKey:  c.PrivateKey,
		Fingerprint: c.Fingerprint,
		NotBefore:   rfc3339UTC(c.NotBefore),
		NotAfter:    rfc3339UTC(c.NotAfter),
	}
}
