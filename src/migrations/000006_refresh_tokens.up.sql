-- superseded_at is deliberately separate from revoked_at. The two must not be
-- collapsed: a real logout would become recoverable by rotation.
--
--   revoked_at set and superseded_at set   — normal rotation; inside the grace
--                                            window the same successor is served
--   revoked_at set and superseded_at null  — explicit invalidation (logout or
--                                            family revoke); rotation cannot
--                                            recover it
--   is_active and revoked_at null          — live token; the rotation candidate
--
-- Rotation writes only through Supersede and fills both timestamps. Family
-- revoke marks live tokens is_active = false and sets revoked_at, leaving
-- superseded_at null.
--
-- token_hash is the SHA-256 hex of the JWT. The JWT itself is not stored.
-- successor_token_enc is the successor JWT sealed with AES-256-GCM.
-- AAD is this row's token_hash. The column never reaches a log, a metric, or a
-- response; RefreshToken.String redacts it.
--
-- family_id is nullable on purpose. A chain with no family never turns theft
-- detection on. New tokens receive a family at issuance. A row that has none
-- adopts one on its next rotation, not through a backfill.
CREATE TABLE IF NOT EXISTS refresh_tokens (
    token_hash          TEXT PRIMARY KEY,
    jti                 UUID NOT NULL,
    user_id             UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    session_id          UUID NOT NULL,
    role                TEXT NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL,
    revoked_at          TIMESTAMPTZ NULL,
    is_active           BOOLEAN NOT NULL DEFAULT true,
    replaced_by_jti     UUID NULL,
    successor_token_enc BYTEA NULL,
    successor_key_id    TEXT NULL,
    superseded_at       TIMESTAMPTZ NULL,
    generation          INTEGER NOT NULL DEFAULT 0,
    family_id           UUID NULL REFERENCES refresh_token_families (family_id),
    CONSTRAINT refresh_tokens_jti_uk UNIQUE (jti),
    CONSTRAINT refresh_tokens_role_ck CHECK (role IN ('SUPERADMIN', 'ADMIN')),
    CONSTRAINT refresh_tokens_generation_ck CHECK (generation >= 0)
);

CREATE INDEX IF NOT EXISTS refresh_tokens_user_idx
    ON refresh_tokens (user_id);

CREATE INDEX IF NOT EXISTS refresh_tokens_user_session_active_idx
    ON refresh_tokens (user_id, session_id)
    WHERE is_active;

CREATE INDEX IF NOT EXISTS refresh_tokens_family_idx
    ON refresh_tokens (family_id);

CREATE INDEX IF NOT EXISTS refresh_tokens_superseded_at_idx
    ON refresh_tokens (superseded_at)
    WHERE superseded_at IS NOT NULL;
