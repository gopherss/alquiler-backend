CREATE TABLE user_profiles (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    first_name VARCHAR(80) NOT NULL,
    paternal_last_name VARCHAR(80) NOT NULL,
    maternal_last_name VARCHAR(80) NOT NULL,
    dni VARCHAR(8) NOT NULL,
    birth_date DATE NOT NULL,
    phone VARCHAR(9) NOT NULL,
    is_tenant BOOLEAN NOT NULL DEFAULT TRUE,
    is_owner BOOLEAN NOT NULL DEFAULT FALSE,
    occupants SMALLINT NOT NULL DEFAULT 1,
    has_pets BOOLEAN NOT NULL DEFAULT FALSE,
    is_smoker BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'incomplete',
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_user_profiles_dni ON user_profiles (dni);
CREATE INDEX idx_user_profiles_status ON user_profiles (status);
