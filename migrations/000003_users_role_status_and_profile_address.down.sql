ALTER TABLE user_profiles
    DROP COLUMN IF EXISTS address,
    ALTER COLUMN phone DROP NOT NULL;

DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_status;

ALTER TABLE users
    DROP COLUMN IF EXISTS disabled_reason,
    DROP COLUMN IF EXISTS disabled_at,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS role;
