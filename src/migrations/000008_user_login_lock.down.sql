ALTER TABLE users DROP CONSTRAINT IF EXISTS users_failed_attempts_ck;
ALTER TABLE users DROP COLUMN IF EXISTS locked_until;
ALTER TABLE users DROP COLUMN IF EXISTS failed_attempts;
