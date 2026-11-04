ALTER TABLE users
    ADD COLUMN IF NOT EXISTS failed_attempts INTEGER NOT NULL DEFAULT 0;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ NULL;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_failed_attempts_ck;

ALTER TABLE users
    ADD CONSTRAINT users_failed_attempts_ck CHECK (failed_attempts >= 0);
