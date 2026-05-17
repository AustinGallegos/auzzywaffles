-- name: CreateTransaction :one
INSERT INTO transactions (user_id, amount, type, event_id, bet_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, amount, type, event_id, bet_id, created_at;

-- name: ListTransactionsByUser :many
SELECT id, user_id, amount, type, event_id, bet_id, created_at
FROM transactions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 20 OFFSET $2;

-- name: CountRecentRewardTransactions :one
SELECT COUNT(*)
FROM transactions
WHERE user_id = $1
  AND type = 'Ad Reward'
  AND created_at >= now() - interval '8 hours';
  
-- name: FirstRecentRewardTransaction :one
SELECT created_at
FROM transactions
WHERE user_id = $1
  AND type = 'Ad Reward'
  AND created_at >= now() - interval '8 hours'
ORDER BY created_at ASC
LIMIT 1;

-- name: LatestRewardTransactionTime :one
SELECT created_at
FROM transactions
WHERE user_id = $1
  AND type = 'Ad Reward'
ORDER BY created_at DESC
LIMIT 1;

-- name: ListTopWins :many
WITH win_counts AS (
    SELECT user_id, COUNT(*) AS wins
    FROM stream_session_winners
    GROUP BY user_id
)
SELECT u.username, win_counts.wins
FROM win_counts
JOIN users u ON u.id = win_counts.user_id
ORDER BY win_counts.wins DESC, u.username
LIMIT $1 OFFSET $2;

-- name: GetUserWins :one
SELECT COUNT(*) AS wins
FROM stream_session_winners
WHERE user_id = $1;

-- name: GetUserWinRank :one
WITH win_counts AS (
    SELECT user_id, COUNT(*) AS wins
    FROM stream_session_winners
    GROUP BY user_id
), ranked AS (
    SELECT user_id, RANK() OVER (ORDER BY wins DESC, user_id ASC) AS rank
    FROM win_counts
)
SELECT rank FROM ranked WHERE user_id = $1;
