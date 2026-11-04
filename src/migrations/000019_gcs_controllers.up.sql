CREATE TABLE IF NOT EXISTS gcs_controllers (
    id               UUID PRIMARY KEY,
    identifier_id    BIGINT NOT NULL,
    display_name     TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    ip               TEXT NOT NULL,
    port             INTEGER NOT NULL,
    status           TEXT NOT NULL DEFAULT 'ACTIVE',
    material_enc     BYTEA NOT NULL,
    enc_key_id       TEXT NOT NULL,
    fingerprint      TEXT NOT NULL,
    not_before       TIMESTAMPTZ NOT NULL,
    not_after        TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    deactivated_at   TIMESTAMPTZ NULL,
    deleted_at       TIMESTAMPTZ NULL,
    created_by       UUID NOT NULL,
    updated_by       UUID NOT NULL,
    deactivated_by   UUID NULL,
    deleted_by       UUID NULL,
    CONSTRAINT gcs_controllers_identifier_uk UNIQUE (identifier_id),
    CONSTRAINT gcs_controllers_fingerprint_uk UNIQUE (fingerprint),
    CONSTRAINT gcs_controllers_identifier_ck CHECK (identifier_id >= 1000),
    CONSTRAINT gcs_controllers_validity_ck CHECK (not_after > not_before),
    CONSTRAINT gcs_controllers_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT gcs_controllers_display_name_ck CHECK (display_name <> ''),
    CONSTRAINT gcs_controllers_ip_ck CHECK (ip <> ''),
    CONSTRAINT gcs_controllers_port_ck CHECK (port >= 1 AND port <= 65535),
    CONSTRAINT gcs_controllers_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    ),
    CONSTRAINT gcs_controllers_deleted_ck CHECK (
        (deleted_at IS NULL AND deleted_by IS NULL)
        OR
        (deleted_at IS NOT NULL AND deleted_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS gcs_controllers_status_idx ON gcs_controllers (status);
CREATE INDEX IF NOT EXISTS gcs_controllers_deleted_at_idx ON gcs_controllers (deleted_at);

DROP TRIGGER IF EXISTS trigger_gcs_controllers_updated_at ON gcs_controllers;

CREATE TRIGGER trigger_gcs_controllers_updated_at
BEFORE UPDATE ON gcs_controllers
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
