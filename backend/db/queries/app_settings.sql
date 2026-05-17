-- name: GetHomepageSongSearchEnabled :one
SELECT boolean_value
FROM app_settings
WHERE key = 'homepage_song_search_enabled';

-- name: SetHomepageSongSearchEnabled :exec
INSERT INTO app_settings (key, boolean_value, updated_at)
VALUES ('homepage_song_search_enabled', $1, now())
ON CONFLICT (key) DO UPDATE
SET boolean_value = EXCLUDED.boolean_value,
    updated_at = now();
