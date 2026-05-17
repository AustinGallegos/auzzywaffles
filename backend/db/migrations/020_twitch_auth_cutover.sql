TRUNCATE TABLE users RESTART IDENTITY CASCADE;

DROP TABLE IF EXISTS verification_tokens;
DROP TABLE IF EXISTS password_reset_tokens;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS twitch_id TEXT,
    ADD COLUMN IF NOT EXISTS twitch_login TEXT;

UPDATE users
SET twitch_id = COALESCE(twitch_id, ''),
    twitch_login = COALESCE(twitch_login, '');

ALTER TABLE users
    ALTER COLUMN twitch_id SET NOT NULL,
    ALTER COLUMN twitch_login SET NOT NULL,
    ALTER COLUMN email DROP NOT NULL,
    ALTER COLUMN email DROP DEFAULT,
    ALTER COLUMN password DROP NOT NULL;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_twitch_id_key,
    DROP CONSTRAINT IF EXISTS users_twitch_login_key,
    ADD CONSTRAINT users_twitch_id_key UNIQUE (twitch_id),
    ADD CONSTRAINT users_twitch_login_key UNIQUE (twitch_login);

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS username_format,
    ADD CONSTRAINT username_format CHECK (username ~ '^[a-zA-Z0-9_]{3,25}$');
