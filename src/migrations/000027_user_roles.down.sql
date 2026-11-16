ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_fk;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_fkey;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_ck;
ALTER TABLE users
    ADD CONSTRAINT users_role_ck CHECK (role IN ('SUPERADMIN', 'ADMIN', 'OPERATOR'));

DROP TRIGGER IF EXISTS trigger_user_roles_updated_at ON user_roles;
DROP TABLE IF EXISTS user_roles;
