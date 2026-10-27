CREATE TABLE IF NOT EXISTS router_policy_counter (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    revision bigint NOT NULL
);

INSERT INTO router_policy_counter (revision) VALUES (0);

CREATE TABLE IF NOT EXISTS router_policy_publications (
    id            UUID PRIMARY KEY,
    revision      BIGINT NOT NULL UNIQUE,
    description   TEXT NOT NULL,
    published_by  UUID NULL,
    published_at  TIMESTAMPTZ NOT NULL,
    snapshot      JSONB NOT NULL,
    status        TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT router_policy_publications_status_ck CHECK (status IN ('pending', 'published', 'failed'))
);

DROP TRIGGER IF EXISTS trigger_router_policy_publications_updated_at ON router_policy_publications;

CREATE TRIGGER trigger_router_policy_publications_updated_at
BEFORE UPDATE ON router_policy_publications
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
