package dto

import "mavlink-device-management-service/internal/domain/systemsettings"

// SystemSettingsResponse is the public singleton settings body.
type SystemSettingsResponse struct {
	RouterAddress string `json:"router_address"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// FromSystemSettings maps a public settings view to the HTTP body.
func FromSystemSettings(view systemsettings.PublicView) SystemSettingsResponse {
	return SystemSettingsResponse{
		RouterAddress: view.RouterAddress,
		CreatedAt:     rfc3339UTC(view.CreatedAt),
		UpdatedAt:     rfc3339UTC(view.UpdatedAt),
	}
}
