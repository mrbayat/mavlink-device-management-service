package systemsettings

const (
	sqlSystemSettingsGet = `
SELECT ca_config_enc, server_config_enc, ca_enc_key_id, router_address, router_port, created_at, updated_at
FROM system_settings
WHERE id = true`
)
