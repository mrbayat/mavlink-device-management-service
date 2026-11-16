-- Management operators. username is stored trimmed and lowercase; uniqueness
-- is on that stored value. INACTIVE does not free the username.
--
-- password_hash is a non-empty Argon2id string written by a later phase; this
-- table does not encode the algorithm.
--
-- Bootstrap actor, when a seed is added later, is the same UUID identity uses
-- as SystemActorID: 01900000-0000-7000-8000-000000000001. This migration
-- inserts no user.
CREATE TABLE IF NOT EXISTS users (
    id             UUID PRIMARY KEY,
    username       TEXT NOT NULL,
    password_hash  TEXT NOT NULL,
    fullname       TEXT NOT NULL,
    role           TEXT NOT NULL,
    status         TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    created_by       UUID NOT NULL,
    updated_by       UUID NOT NULL,
    last_activity_at TIMESTAMPTZ NULL,
    online           BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT users_username_uk UNIQUE (username),
    CONSTRAINT users_username_ck CHECK (username <> ''),
    CONSTRAINT users_password_hash_ck CHECK (password_hash <> ''),
    CONSTRAINT users_fullname_ck CHECK (fullname <> ''),
    CONSTRAINT users_role_ck CHECK (role IN ('SUPERADMIN', 'ADMIN')),
    CONSTRAINT users_status_ck CHECK (status IN ('ACTIVE', 'INACTIVE'))
);

DROP TRIGGER IF EXISTS trigger_users_updated_at ON users;

CREATE TRIGGER trigger_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
