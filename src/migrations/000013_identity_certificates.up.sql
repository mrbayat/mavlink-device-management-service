CREATE TABLE IF NOT EXISTS identity_certificates (
    id              UUID PRIMARY KEY,
    identity_id     UUID NOT NULL REFERENCES identities (id) ON DELETE CASCADE,
    material_enc    BYTEA NOT NULL,
    enc_key_id      TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,
    not_before      TIMESTAMPTZ NOT NULL,
    not_after       TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT identity_certificates_identity_uk UNIQUE (identity_id),
    CONSTRAINT identity_certificates_fingerprint_uk UNIQUE (fingerprint),
    CONSTRAINT identity_certificates_validity_ck CHECK (not_after > not_before)
);

DROP TRIGGER IF EXISTS trigger_identity_certificates_updated_at ON identity_certificates;

CREATE TRIGGER trigger_identity_certificates_updated_at
BEFORE UPDATE ON identity_certificates
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
