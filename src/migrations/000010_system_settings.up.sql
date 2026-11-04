CREATE TABLE IF NOT EXISTS system_settings (
    id                boolean PRIMARY KEY DEFAULT true CHECK (id),
    ca_config_enc     BYTEA NOT NULL,
    server_config_enc BYTEA NOT NULL,
    ca_enc_key_id     TEXT NOT NULL,
    router_address    TEXT NOT NULL,
    router_port       TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL,
    updated_at        TIMESTAMPTZ NOT NULL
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
    id, ca_config_enc, server_config_enc, ca_enc_key_id, router_address, router_port, created_at, updated_at
) VALUES (
    true,
    decode('{{SYSTEM_SETTINGS_CA_CONFIG_ENC_B64}}', 'base64'),
    decode('{{SYSTEM_SETTINGS_SERVER_CONFIG_ENC_B64}}', 'base64'),
    '{{SYSTEM_SETTINGS_CA_ENC_KEY_ID}}',
    '{{ROUTER_ADDRESS}}',
    '{{ROUTER_PORT}}',
    NOW(),
    NOW()
);
