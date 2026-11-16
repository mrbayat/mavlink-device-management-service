-- Revert to SUPERADMIN/ADMIN only. Fails if any OPERATOR row still exists.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_ck;
ALTER TABLE users
    ADD CONSTRAINT users_role_ck CHECK (role IN ('SUPERADMIN', 'ADMIN'));
