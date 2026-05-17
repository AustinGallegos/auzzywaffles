CREATE TABLE IF NOT EXISTS played_song_requests (
    spotify_track_id TEXT PRIMARY KEY,
    track_name TEXT NOT NULL,
    artist_names TEXT NOT NULL,
    album_name TEXT NOT NULL,
    played_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
