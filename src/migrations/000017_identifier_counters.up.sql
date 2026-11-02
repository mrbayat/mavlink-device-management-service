-- Shared last-value counters for allocated identifier ids (one row per scope).
CREATE TABLE IF NOT EXISTS identifier_counters (
    type   TEXT PRIMARY KEY,
    value  BIGINT NOT NULL,
    CONSTRAINT identifier_counters_type_ck CHECK (type IN ('DM_LINK', 'GCS_CONTROLLER')),
    CONSTRAINT identifier_counters_value_ck CHECK (value >= 0)
);

-- Both counters start at 999 so the first allocated identifier_id is 1000.
INSERT INTO identifier_counters (type, value) VALUES
    ('DM_LINK', 999),
    ('GCS_CONTROLLER', 999);
