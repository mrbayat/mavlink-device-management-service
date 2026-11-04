CREATE TABLE IF NOT EXISTS system_settings (
    id                          boolean PRIMARY KEY DEFAULT true CHECK (id),
    ca_config_enc               BYTEA NOT NULL,
    server_config_enc           BYTEA NOT NULL,
    ca_enc_key_id               TEXT NOT NULL,
    router_address              TEXT NOT NULL,
    agent_cert_config           JSONB NOT NULL DEFAULT '{"ca_file":"/etc/mavlink-device-agent/certs/ca.pem","cert_file":"/etc/mavlink-device-agent/certs/client.pem","key_file":"/etc/mavlink-device-agent/certs/client.key"}'::jsonb,
    gcs_connector_cert_config   JSONB NOT NULL DEFAULT '{"ca_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\ca.pem","cert_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.pem","key_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.key"}'::jsonb,
    created_at                  TIMESTAMPTZ NOT NULL,
    updated_at                  TIMESTAMPTZ NOT NULL
);

DROP TRIGGER IF EXISTS trigger_system_settings_updated_at ON system_settings;

CREATE TRIGGER trigger_system_settings_updated_at
BEFORE UPDATE ON system_settings
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Seeded singleton. Encrypted blobs and related values are replaced by
-- cmd/migrate (IssueCA + IssueServer with ROUTER_ADDRESS as DNS) before
-- this file is applied. The committed file keeps only the placeholders.
INSERT INTO system_settings (
    id, ca_config_enc, server_config_enc, ca_enc_key_id, router_address,
    agent_cert_config, gcs_connector_cert_config, created_at, updated_at
) VALUES (
    true,
    decode('{{SYSTEM_SETTINGS_CA_CONFIG_ENC_B64}}', 'base64'),
    decode('{{SYSTEM_SETTINGS_SERVER_CONFIG_ENC_B64}}', 'base64'),
    '{{SYSTEM_SETTINGS_CA_ENC_KEY_ID}}',
    '{{ROUTER_ADDRESS}}',
    '{"ca_file":"/etc/mavlink-device-agent/certs/ca.pem","cert_file":"/etc/mavlink-device-agent/certs/client.pem","key_file":"/etc/mavlink-device-agent/certs/client.key"}'::jsonb,
    '{"ca_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\ca.pem","cert_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.pem","key_file":"C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.key"}'::jsonb,
    NOW(),
    NOW()
);
