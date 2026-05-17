-- name: CreateUser :one
INSERT INTO users (username, is_admin, twitch_id, twitch_login)
VALUES ($1, $2, $3, $4)
RETURNING id, username, is_admin, balance, twitch_id, twitch_login;

-- name: GetUserByUsername :one
SELECT id, username, is_admin, balance, twitch_id, twitch_login FROM users
WHERE username = $1;

-- name: GetUserByTwitchID :one
SELECT id, username, is_admin, balance, twitch_id, twitch_login FROM users
WHERE twitch_id = $1;

-- name: GetUser :one
SELECT id, username, is_admin, balance, twitch_id, twitch_login FROM users
WHERE id = $1;

-- name: AddUserBalance :one
UPDATE users
SET balance = balance + $2
WHERE id = $1
RETURNING id, username, is_admin, balance, twitch_id, twitch_login;

-- name: DebitUserBalanceIfSufficient :one
UPDATE users
SET balance = balance - $2
WHERE id = $1
  AND balance >= $2
RETURNING id, username, is_admin, balance, twitch_id, twitch_login;

-- name: ListTopBalances :many
SELECT username, balance FROM users
ORDER BY balance DESC
LIMIT $1 OFFSET $2;

-- name: GetUserRank :one
SELECT rank FROM (
    SELECT id, RANK() OVER (ORDER BY balance DESC) AS rank
    FROM users
) AS ranked_users
WHERE id = $1;

-- name: UpdateUsername :exec
UPDATE users SET username = $2 WHERE id = $1;

-- name: UpdateUserFromTwitch :exec
UPDATE users
SET username = $2,
    twitch_login = $3
WHERE id = $1;
