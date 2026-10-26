CREATE TABLE IF NOT EXISTS identities (
    id              UUID PRIMARY KEY,
    role            TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,
    status          TEXT NOT NULL,
    display_name    TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    deactivated_at  TIMESTAMPTZ NULL,
    created_by      UUID NOT NULL,
    updated_by      UUID NOT NULL,
    deactivated_by  UUID NULL,
    CONSTRAINT identities_role_ck CHECK (role IN ('DEVICE', 'GCS')),
    CONSTRAINT identities_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT identities_fingerprint_uk UNIQUE (fingerprint),
    CONSTRAINT identities_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS identities_status_idx ON identities (status);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
   NEW.updated_at = NOW();
   RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_identities_updated_at ON identities;

CREATE TRIGGER trigger_identities_updated_at
BEFORE UPDATE ON identities
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
