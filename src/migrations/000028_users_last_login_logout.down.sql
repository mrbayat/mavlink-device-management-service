ALTER TABLE users
    DROP COLUMN IF EXISTS last_logout,
    DROP COLUMN IF EXISTS last_login;
