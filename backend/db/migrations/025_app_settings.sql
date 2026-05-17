CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    boolean_value BOOLEAN NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO app_settings (key, boolean_value)
VALUES ('homepage_song_search_enabled', FALSE)
ON CONFLICT (key) DO NOTHING;
