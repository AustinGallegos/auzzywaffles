-- name: CreateSession :one
INSERT INTO sessions (user_id, token, csrf_token, expires_at)
VALUES ($1, $2, $3, now() + interval '7 days')
RETURNING id, user_id, token, csrf_token, created_at, expires_at;

-- name: GetSession :one
SELECT id, user_id, token, csrf_token, created_at, expires_at
FROM sessions
WHERE token = $1 AND expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE expires_at <= now();

-- name: DeleteSessionsByUser :exec
DELETE FROM sessions
WHERE user_id = $1;
