-- Upgrade path for databases that already applied an older 000004 without user_roles.
CREATE TABLE IF NOT EXISTS user_roles (
    name         TEXT PRIMARY KEY,
    description  TEXT NOT NULL,
    assignable   BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL,
    CONSTRAINT user_roles_name_ck CHECK (name <> ''),
    CONSTRAINT user_roles_description_ck CHECK (description <> '')
);

DROP TRIGGER IF EXISTS trigger_user_roles_updated_at ON user_roles;

CREATE TRIGGER trigger_user_roles_updated_at
BEFORE UPDATE ON user_roles
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO user_roles (name, description, assignable, created_at, updated_at) VALUES
    (
        'SUPERADMIN',
        'Highest privilege role; seeded bootstrap account only.',
        false,
        NOW(),
        NOW()
    ),
    (
        'ADMIN',
        'Day-to-day management administrator with full administration API access.',
        true,
        NOW(),
        NOW()
    ),
    (
        'OPERATOR',
        'Operations user for routine monitoring and operational workflows.',
        true,
        NOW(),
        NOW()
    )
ON CONFLICT (name) DO NOTHING;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_ck;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'users_role_fkey'
           OR conname = 'users_role_fk'
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT users_role_fk
            FOREIGN KEY (role) REFERENCES user_roles (name);
    END IF;
END $$;
