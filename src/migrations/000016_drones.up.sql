CREATE TABLE IF NOT EXISTS drones (
    id              UUID PRIMARY KEY,
    display_name    TEXT NOT NULL,
    drone_type      TEXT NOT NULL REFERENCES drone_types (name),
    description     TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    deactivated_at  TIMESTAMPTZ NULL,
    created_by      UUID NOT NULL,
    updated_by      UUID NOT NULL,
    deactivated_by  UUID NULL,
    CONSTRAINT drones_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT drones_display_name_ck CHECK (display_name <> ''),
    CONSTRAINT drones_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS drones_status_idx ON drones (status);
CREATE INDEX IF NOT EXISTS drones_drone_type_idx ON drones (drone_type);

DROP TRIGGER IF EXISTS trigger_drones_updated_at ON drones;

CREATE TRIGGER trigger_drones_updated_at
BEFORE UPDATE ON drones
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
