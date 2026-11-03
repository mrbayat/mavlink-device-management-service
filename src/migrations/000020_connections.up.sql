CREATE TABLE IF NOT EXISTS connections (
    id                 UUID PRIMARY KEY,
    description        TEXT NOT NULL DEFAULT '',
    drone_id           UUID NOT NULL,
    dm_link_id         UUID NOT NULL,
    gcs_controller_id  UUID NOT NULL,
    status             TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at         TIMESTAMPTZ NOT NULL,
    updated_at         TIMESTAMPTZ NOT NULL,
    deactivated_at     TIMESTAMPTZ NULL,
    created_by         UUID NOT NULL,
    updated_by         UUID NOT NULL,
    deactivated_by     UUID NULL,
    CONSTRAINT connections_dm_link_uk UNIQUE (dm_link_id),
    CONSTRAINT connections_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT connections_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS connections_status_idx ON connections (status);
CREATE INDEX IF NOT EXISTS connections_drone_id_idx ON connections (drone_id);
CREATE INDEX IF NOT EXISTS connections_gcs_controller_id_idx ON connections (gcs_controller_id);

DROP TRIGGER IF EXISTS trigger_connections_updated_at ON connections;

CREATE TRIGGER trigger_connections_updated_at
BEFORE UPDATE ON connections
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
