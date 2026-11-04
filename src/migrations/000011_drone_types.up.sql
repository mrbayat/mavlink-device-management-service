-- Catalog of drone airframe kinds (e.g. VTOL). Name is the primary key.
CREATE TABLE IF NOT EXISTS drone_types (
    name        TEXT PRIMARY KEY,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    CONSTRAINT drone_types_name_ck CHECK (name <> '')
);

DROP TRIGGER IF EXISTS trigger_drone_types_updated_at ON drone_types;

CREATE TRIGGER trigger_drone_types_updated_at
BEFORE UPDATE ON drone_types
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
