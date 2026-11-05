package dto

import dompresence "mavlink-device-management-service/internal/domain/presence"

// PresenceResponse is the latest known presence for hover/list UI.
type PresenceResponse struct {
	Online               bool    `json:"online"`
	CurrentSessionID     *string `json:"current_session_id"`
	RouterInstanceID     *string `json:"router_instance_id"`
	LastConnectedAt      *string `json:"last_connected_at"`
	LastDisconnectedAt   *string `json:"last_disconnected_at"`
	LastDisconnectReason *string `json:"last_disconnect_reason"`
	UpdatedAt            *string `json:"updated_at"`
}

// FromPresence maps domain endpoint status for list items.
// A nil status becomes online=false with null detail fields.
func FromPresence(st *dompresence.EndpointStatus) *PresenceResponse {
	if st == nil {
		return &PresenceResponse{Online: false}
	}
	out := &PresenceResponse{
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
