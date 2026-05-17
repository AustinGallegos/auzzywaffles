-- name: CreateSongRequest :exec
INSERT INTO song_requests (
    user_id,
    spotify_track_id,
    track_name,
    artist_names,
    album_name,
    image_url,
    external_url
) VALUES (
    sqlc.arg(user_id),
    sqlc.arg(spotify_track_id),
    sqlc.arg(track_name),
    sqlc.arg(artist_names),
    sqlc.arg(album_name),
    NULLIF(sqlc.narg(image_url), ''),
    sqlc.arg(external_url)
);

-- name: SongAlreadyPlayed :one
SELECT EXISTS (
    SELECT 1
    FROM played_song_requests
    WHERE spotify_track_id = sqlc.arg(spotify_track_id)
);

-- name: GetRandomSongRequest :one
SELECT
    sr.spotify_track_id,
    sr.track_name,
    sr.artist_names,
    sr.album_name,
    u.username
FROM song_requests sr
JOIN users u ON u.id = sr.user_id
ORDER BY RANDOM()
LIMIT 1;

-- name: DeleteSongRequestsBySpotifyTrackID :exec
DELETE FROM song_requests
WHERE spotify_track_id = sqlc.arg(spotify_track_id);

-- name: CreatePlayedSongRequest :exec
INSERT INTO played_song_requests (
    spotify_track_id,
    track_name,
    artist_names,
    album_name
) VALUES (
    sqlc.arg(spotify_track_id),
    sqlc.arg(track_name),
    sqlc.arg(artist_names),
    sqlc.arg(album_name)
)
ON CONFLICT (spotify_track_id) DO NOTHING;

-- name: ClearPlayedSongRequests :exec
DELETE FROM played_song_requests;

-- name: ClearSongRequests :exec
DELETE FROM song_requests;
