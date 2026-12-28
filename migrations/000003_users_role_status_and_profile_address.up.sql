ALTER TABLE users
    ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'user',
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'active',
    ADD COLUMN disabled_at TIMESTAMPTZ,
    ADD COLUMN disabled_reason TEXT;

CREATE INDEX idx_users_status ON users (status);
CREATE INDEX idx_users_role ON users (role);

ALTER TABLE user_profiles
    ADD COLUMN address TEXT NOT NULL DEFAULT '',
    ALTER COLUMN phone SET NOT NULL;
