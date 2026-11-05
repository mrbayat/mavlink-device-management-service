-- Installable DM Link and GCS Connector packages for operations download.
-- Version uniqueness is per (software_type, os_type). Binary is stored in-row.
-- checksum is a hex digest written by the application layer (SHA-256).
-- is_latest marks the current installer for a (software_type, os_type) family.
CREATE TABLE IF NOT EXISTS software_packages (
    id                  UUID PRIMARY KEY,
    name                TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    software_type       TEXT NOT NULL,
    os_type             TEXT NOT NULL,
    version             TEXT NOT NULL,
    status              TEXT NOT NULL,
    is_latest           BOOLEAN NOT NULL,
    checksum            TEXT NOT NULL,
    binary_data         BYTEA NOT NULL,
    original_filename   TEXT NOT NULL,
    content_type        TEXT NOT NULL,
    file_format         TEXT NOT NULL,
    file_size           BIGINT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    deactivated_at      TIMESTAMPTZ NULL,
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    deactivated_by      UUID NULL,
    CONSTRAINT software_packages_name_ck CHECK (name <> ''),
    CONSTRAINT software_packages_version_ck CHECK (version <> ''),
    CONSTRAINT software_packages_checksum_ck CHECK (checksum <> ''),
    CONSTRAINT software_packages_filename_ck CHECK (original_filename <> ''),
    CONSTRAINT software_packages_content_type_ck CHECK (content_type <> ''),
    CONSTRAINT software_packages_file_format_ck CHECK (file_format = 'zip'),
    CONSTRAINT software_packages_file_size_ck CHECK (file_size > 0),
    CONSTRAINT software_packages_binary_ck CHECK (octet_length(binary_data) > 0),
    CONSTRAINT software_packages_software_type_ck CHECK (software_type IN ('DMLINK', 'GCS_CONNECTOR')),
    CONSTRAINT software_packages_os_type_ck CHECK (os_type IN ('LINUX', 'WINDOWS')),
    CONSTRAINT software_packages_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT software_packages_type_os_version_uk UNIQUE (software_type, os_type, version),
    CONSTRAINT software_packages_deactivated_ck CHECK (
        (status = 'ACTIVE' AND deactivated_at IS NULL AND deactivated_by IS NULL)
        OR
        (status = 'INACTIVE' AND deactivated_at IS NOT NULL AND deactivated_by IS NOT NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS software_packages_latest_type_os_uk
    ON software_packages (software_type, os_type)
    WHERE is_latest;

CREATE INDEX IF NOT EXISTS software_packages_status_idx ON software_packages (status);
CREATE INDEX IF NOT EXISTS software_packages_type_os_idx ON software_packages (software_type, os_type);
CREATE INDEX IF NOT EXISTS software_packages_is_latest_idx ON software_packages (is_latest);

DROP TRIGGER IF EXISTS trigger_software_packages_updated_at ON software_packages;

CREATE TRIGGER trigger_software_packages_updated_at
BEFORE UPDATE ON software_packages
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
