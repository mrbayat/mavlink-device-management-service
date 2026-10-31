package dto

import "mavlink-device-management-service/internal/domain/systemsettings"

// SystemSettingsCAResponse is the non-secret CA metadata.
type SystemSettingsCAResponse struct {
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

// SystemSettingsServerResponse is the non-secret server cert metadata.
type SystemSettingsServerResponse struct {
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
	DNS         string `json:"dns"`
}

// SystemSettingsResponse is the public singleton settings body.
type SystemSettingsResponse struct {
	RouterAddress string                       `json:"router_address"`
	CreatedAt     string                       `json:"created_at"`
	UpdatedAt     string                       `json:"updated_at"`
	CAConfig      SystemSettingsCAResponse     `json:"ca_config"`
	ServerConfig  SystemSettingsServerResponse `json:"server_config"`
}

// FromSystemSettings maps a public settings view to the HTTP body.
func FromSystemSettings(view systemsettings.PublicView) SystemSettingsResponse {
	return SystemSettingsResponse{
		RouterAddress: view.RouterAddress,
		CreatedAt:     rfc3339UTC(view.CreatedAt),
		UpdatedAt:     rfc3339UTC(view.UpdatedAt),
		CAConfig:      fromSystemSettingsCA(view.CA),
		ServerConfig:  fromSystemSettingsServer(view.Server),
	}
}

func fromSystemSettingsCA(v systemsettings.PublicCAView) SystemSettingsCAResponse {
	return SystemSettingsCAResponse{
		Fingerprint: v.Fingerprint,
		NotBefore:   rfc3339UTC(v.NotBefore),
		NotAfter:    rfc3339UTC(v.NotAfter),
	}
}

func fromSystemSettingsServer(v systemsettings.PublicServerView) SystemSettingsServerResponse {
	return SystemSettingsServerResponse{
		Fingerprint: v.Fingerprint,
		NotBefore:   rfc3339UTC(v.NotBefore),
		NotAfter:    rfc3339UTC(v.NotAfter),
		DNS:         v.DNS,
	}
}
