CREATE TABLE IF NOT EXISTS connection_packages (
    id              UUID PRIMARY KEY,
    connection_id   UUID NOT NULL,
    name            TEXT NOT NULL,
    binary_data     BYTEA NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    created_by      UUID NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    used            BOOLEAN NOT NULL DEFAULT FALSE,
    used_at         TIMESTAMPTZ NULL,
    CONSTRAINT connection_packages_name_ck CHECK (char_length(btrim(name)) > 0),
    CONSTRAINT connection_packages_binary_ck CHECK (octet_length(binary_data) > 0),
    CONSTRAINT connection_packages_expires_ck CHECK (expires_at > created_at),
    CONSTRAINT connection_packages_used_ck CHECK (
        (used = FALSE AND used_at IS NULL)
        OR
        (used = TRUE AND used_at IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS connection_packages_connection_id_idx ON connection_packages (connection_id);
CREATE INDEX IF NOT EXISTS connection_packages_created_at_idx ON connection_packages (created_at);
