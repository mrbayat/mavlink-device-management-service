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
	RouterPort    string                       `json:"router_port"`
	CreatedAt     string                       `json:"created_at"`
	UpdatedAt     string                       `json:"updated_at"`
	CAConfig      SystemSettingsCAResponse     `json:"ca_config"`
	ServerConfig  SystemSettingsServerResponse `json:"server_config"`
}

// SystemSettingsCAMaterialResponse is the fully decrypted CA config.
type SystemSettingsCAMaterialResponse struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

// SystemSettingsServerMaterialResponse is the fully decrypted server config.
type SystemSettingsServerMaterialResponse struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
	DNS         string `json:"dns"`
}

// SystemSettingsMaterialResponse is the decrypted CA and server material body.
type SystemSettingsMaterialResponse struct {
	CAConfig     SystemSettingsCAMaterialResponse     `json:"ca_config"`
	ServerConfig SystemSettingsServerMaterialResponse `json:"server_config"`
}

// FromSystemSettings maps a public settings view to the HTTP body.
func FromSystemSettings(view systemsettings.PublicView) SystemSettingsResponse {
	return SystemSettingsResponse{
		RouterAddress: view.RouterAddress,
		RouterPort:    view.RouterPort,
		CreatedAt:     rfc3339UTC(view.CreatedAt),
		UpdatedAt:     rfc3339UTC(view.UpdatedAt),
		CAConfig:      fromSystemSettingsCA(view.CA),
		ServerConfig:  fromSystemSettingsServer(view.Server),
	}
}

// FromSystemSettingsMaterial maps decrypted settings to the HTTP body.
func FromSystemSettingsMaterial(got systemsettings.Settings) SystemSettingsMaterialResponse {
	return SystemSettingsMaterialResponse{
		CAConfig: SystemSettingsCAMaterialResponse{
			Certificate: got.CA.Certificate,
			PrivateKey:  got.CA.PrivateKey,
			Fingerprint: got.CA.Fingerprint,
			NotBefore:   rfc3339UTC(got.CA.NotBefore),
			NotAfter:    rfc3339UTC(got.CA.NotAfter),
		},
		ServerConfig: SystemSettingsServerMaterialResponse{
			Certificate: got.Server.Certificate,
			PrivateKey:  got.Server.PrivateKey,
			Fingerprint: got.Server.Fingerprint,
			NotBefore:   rfc3339UTC(got.Server.NotBefore),
			NotAfter:    rfc3339UTC(got.Server.NotAfter),
			DNS:         got.Server.DNS,
		},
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
