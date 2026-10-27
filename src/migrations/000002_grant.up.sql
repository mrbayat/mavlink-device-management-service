CREATE TABLE IF NOT EXISTS grants (
    id              UUID PRIMARY KEY,
    device_id       UUID NOT NULL REFERENCES identities (id),
    gcs_id          UUID NOT NULL REFERENCES identities (id),
    mode            TEXT NOT NULL,
    status          TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    deactivated_at  TIMESTAMPTZ NULL,
    created_by      UUID NOT NULL,
    updated_by      UUID NOT NULL,
    deactivated_by  UUID NULL,
    CONSTRAINT grants_mode_ck CHECK (mode = 'full-duplex'),
    CONSTRAINT grants_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT grants_pair_uk UNIQUE (device_id, gcs_id),
    CONSTRAINT grants_endpoints_ck CHECK (device_id <> gcs_id),
    CONSTRAINT grants_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS grants_gcs_id_idx ON grants (gcs_id);
CREATE INDEX IF NOT EXISTS grants_status_idx ON grants (status);

DROP TRIGGER IF EXISTS trigger_grants_updated_at ON grants;

CREATE TRIGGER trigger_grants_updated_at
BEFORE UPDATE ON grants
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
