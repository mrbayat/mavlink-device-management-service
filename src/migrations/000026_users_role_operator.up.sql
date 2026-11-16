-- Allow OPERATOR alongside the existing SUPERADMIN (seeded) and ADMIN roles.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_ck;
ALTER TABLE users
    ADD CONSTRAINT users_role_ck CHECK (role IN ('SUPERADMIN', 'ADMIN', 'OPERATOR'));
