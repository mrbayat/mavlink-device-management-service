CREATE TABLE IF NOT EXISTS dm_links (
    id               UUID PRIMARY KEY,
    identifier_id    BIGINT NOT NULL,
    display_name     TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    client_link      JSONB NOT NULL DEFAULT '{"mode":"serial","device":"/dev/ttyACM0","baud":57600}'::jsonb,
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
    CONSTRAINT dm_links_identifier_uk UNIQUE (identifier_id),
    CONSTRAINT dm_links_fingerprint_uk UNIQUE (fingerprint),
    CONSTRAINT dm_links_identifier_ck CHECK (identifier_id >= 1000),
    CONSTRAINT dm_links_validity_ck CHECK (not_after > not_before),
    CONSTRAINT dm_links_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT dm_links_display_name_ck CHECK (display_name <> ''),
    CONSTRAINT dm_links_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    ),
    CONSTRAINT dm_links_deleted_ck CHECK (
        (deleted_at IS NULL AND deleted_by IS NULL)
        OR
        (deleted_at IS NOT NULL AND deleted_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS dm_links_status_idx ON dm_links (status);
CREATE INDEX IF NOT EXISTS dm_links_deleted_at_idx ON dm_links (deleted_at);

DROP TRIGGER IF EXISTS trigger_dm_links_updated_at ON dm_links;

CREATE TRIGGER trigger_dm_links_updated_at
BEFORE UPDATE ON dm_links
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
