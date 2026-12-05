DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS user_identities;

ALTER TABLE users
    DROP COLUMN IF EXISTS avatar_url,
    ADD COLUMN IF NOT EXISTS password_hash text NOT NULL DEFAULT '';

    