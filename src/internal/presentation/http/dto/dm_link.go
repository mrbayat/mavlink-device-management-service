package dto

import (
	"time"

	"mavlink-device-management-service/internal/domain/dmlink"
	dompresence "mavlink-device-management-service/internal/domain/presence"
)

// CreateDMLinkRequest is the create body. Extra fields are rejected by binding.
type CreateDMLinkRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

// UpdateDMLinkRequest is the update body. Extra fields are rejected by binding.
type UpdateDMLinkRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

// DMLinkClientLinkResponse is the agent-side link config object.
type DMLinkClientLinkResponse struct {
	Mode   string `json:"mode"`
	Device string `json:"device"`
	Baud   int    `json:"baud"`
}

// DMLinkPresenceResponse is the latest known presence for hover/list UI.
type DMLinkPresenceResponse struct {
	Online               bool    `json:"online"`
	CurrentSessionID     *string `json:"current_session_id"`
	RouterInstanceID     *string `json:"router_instance_id"`
	LastConnectedAt      *string `json:"last_connected_at"`
	LastDisconnectedAt   *string `json:"last_disconnected_at"`
	LastDisconnectReason *string `json:"last_disconnect_reason"`
	UpdatedAt            *string `json:"updated_at"`
}

// DMLinkResponse is one DM Link on the wire (no PEM or sealed material).
type DMLinkResponse struct {
	ID              string                   `json:"id"`
	IdentifierID    int64                    `json:"identifier_id"`
	DisplayName     string                   `json:"display_name"`
	Description     string                   `json:"description"`
	ClientLink      DMLinkClientLinkResponse `json:"client_link"`
	Status          string                   `json:"status"`
	Fingerprint     string                   `json:"fingerprint"`
	NotBefore       string                   `json:"not_before"`
	NotAfter        string                   `json:"not_after"`
	DaysUntilExpiry int                      `json:"days_until_expiry"`
	CreatedAt       string                   `json:"created_at"`
	UpdatedAt       string                   `json:"updated_at"`
	DeactivatedAt   *string                  `json:"deactivated_at"`
	CreatedBy       string                   `json:"created_by"`
	UpdatedBy       string                   `json:"updated_by"`
	DeactivatedBy   *string                  `json:"deactivated_by"`
	Presence        *DMLinkPresenceResponse  `json:"presence,omitempty"`
}

// DMLinkListResponse is a page of DM Links.
type DMLinkListResponse struct {
	Items []DMLinkResponse `json:"items"`
	Limit int              `json:"limit"`
	Page  int              `json:"page"`
}

// DMLinkMaterialResponse is decrypted client-certificate material for one link.
type DMLinkMaterialResponse struct {
	ID          string `json:"id"`
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

// FromDMLink maps a domain DM Link to the HTTP body (Get/mutations omit presence).
func FromDMLink(l dmlink.Link) DMLinkResponse {
	return DMLinkResponse{
		ID:           l.ID.String(),
		IdentifierID: l.IdentifierID,
		DisplayName:  l.DisplayName,
		Description:  l.Description,
		ClientLink: DMLinkClientLinkResponse{
			Mode:   l.ClientLink.Mode,
			Device: l.ClientLink.Device,
			Baud:   l.ClientLink.Baud,
		},
		Status:          string(l.Status),
		Fingerprint:     l.Fingerprint,
		NotBefore:       rfc3339UTC(l.NotBefore),
		NotAfter:        rfc3339UTC(l.NotAfter),
		DaysUntilExpiry: daysUntilExpiry(l.NotAfter),
		CreatedAt:       rfc3339UTC(l.CreatedAt),
		UpdatedAt:       rfc3339UTC(l.UpdatedAt),
		DeactivatedAt:   rfc3339UTCPtr(l.DeactivatedAt),
		CreatedBy:       l.CreatedBy.String(),
		UpdatedBy:       l.UpdatedBy.String(),
		DeactivatedBy:   uuidStringPtr(l.DeactivatedBy),
	}
}

// FromDMLinks maps a page of DM Links to HTTP items with presence always set.
func FromDMLinks(items []dmlink.Link) []DMLinkResponse {
	out := make([]DMLinkResponse, 0, len(items))
	for _, item := range items {
		resp := FromDMLink(item)
		resp.Presence = fromDMLinkPresence(item.Presence)
		out = append(out, resp)
	}
	return out
}

func fromDMLinkPresence(st *dompresence.EndpointStatus) *DMLinkPresenceResponse {
	if st == nil {
		return &DMLinkPresenceResponse{Online: false}
	}
	out := &DMLinkPresenceResponse{
		Online:               st.Online,
		CurrentSessionID:     uuidStringPtr(st.CurrentSessionID),
		RouterInstanceID:     uuidStringPtr(st.RouterInstanceID),
		LastConnectedAt:      rfc3339UTCPtr(st.LastConnectedAt),
		LastDisconnectedAt:   rfc3339UTCPtr(st.LastDisconnectedAt),
		LastDisconnectReason: st.LastDisconnectReason,
	}
	if !st.UpdatedAt.IsZero() {
		s := rfc3339UTC(st.UpdatedAt)
		out.UpdatedAt = &s
	}
	return out
}

// FromDMLinkMaterial maps decrypted certificate material to the HTTP body.
func FromDMLinkMaterial(l dmlink.Link) DMLinkMaterialResponse {
	return DMLinkMaterialResponse{
		ID:          l.ID.String(),
		Certificate: l.Certificate,
		PrivateKey:  l.PrivateKey,
		Fingerprint: l.Fingerprint,
		NotBefore:   rfc3339UTC(l.NotBefore),
		NotAfter:    rfc3339UTC(l.NotAfter),
	}
}

func daysUntilExpiry(notAfter time.Time) int {
	return int(notAfter.UTC().Sub(time.Now().UTC()) / (24 * time.Hour))
}
