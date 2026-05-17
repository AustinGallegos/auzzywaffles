-- name: CreateStreamSession :one
INSERT INTO stream_sessions (started_at, status)
VALUES (now(), 'active')
RETURNING id, started_at, ended_at, status, created_at;

-- name: GetActiveStreamSession :one
SELECT id, started_at, ended_at, status, created_at
FROM stream_sessions
WHERE status = 'active'
LIMIT 1;

-- name: EndActiveStreamSession :one
UPDATE stream_sessions
SET ended_at = now(), status = 'ended'
WHERE id = (
    SELECT id
    FROM stream_sessions
    WHERE status = 'active'
    ORDER BY started_at DESC, id DESC
    LIMIT 1
)
RETURNING id, started_at, ended_at, status, created_at;

-- name: GetLatestEndedStreamSession :one
SELECT id, started_at, ended_at, status, created_at
FROM stream_sessions
WHERE status = 'ended'
ORDER BY ended_at DESC, id DESC
LIMIT 1;

-- name: ListStreamSessionLeaders :many
WITH bounds AS (
    SELECT stream_sessions.started_at, COALESCE(stream_sessions.ended_at, now()) AS session_end_at
    FROM stream_sessions
    WHERE stream_sessions.id = $1
),
profits AS (
    SELECT t.user_id, COALESCE(SUM(t.amount), 0)::BIGINT AS profit
    FROM transactions t
    CROSS JOIN bounds b
    WHERE t.created_at >= b.started_at
      AND t.created_at < b.session_end_at
      AND t.type IN ('Bet', 'Win', 'Refund')
    GROUP BY t.user_id
)
SELECT u.username, p.profit
FROM profits p
JOIN users u ON u.id = p.user_id
ORDER BY p.profit DESC, u.username ASC
LIMIT $2 OFFSET $3;

-- name: GetUserStreamSessionProfit :one
WITH bounds AS (
    SELECT stream_sessions.started_at, COALESCE(stream_sessions.ended_at, now()) AS session_end_at
    FROM stream_sessions
    WHERE stream_sessions.id = $1
)
SELECT COALESCE(SUM(t.amount), 0)::BIGINT AS profit
FROM transactions t
CROSS JOIN bounds b
WHERE t.user_id = $2
  AND t.created_at >= b.started_at
  AND t.created_at < b.session_end_at
  AND t.type IN ('Bet', 'Win', 'Refund');

-- name: GetUserStreamSessionRank :one
WITH bounds AS (
    SELECT stream_sessions.started_at, COALESCE(stream_sessions.ended_at, now()) AS session_end_at
    FROM stream_sessions
    WHERE stream_sessions.id = $1
),
profits AS (
    SELECT t.user_id, COALESCE(SUM(t.amount), 0)::BIGINT AS profit
    FROM transactions t
    CROSS JOIN bounds b
    WHERE t.created_at >= b.started_at
      AND t.created_at < b.session_end_at
      AND t.type IN ('Bet', 'Win', 'Refund')
    GROUP BY t.user_id
),
ranked AS (
    SELECT user_id, RANK() OVER (ORDER BY profit DESC, user_id ASC) AS rank
    FROM profits
)
SELECT rank
FROM ranked
WHERE user_id = $2;

-- name: ListStreamSessionWinningUsers :many
WITH bounds AS (
    SELECT stream_sessions.started_at, COALESCE(stream_sessions.ended_at, now()) AS session_end_at
    FROM stream_sessions
    WHERE stream_sessions.id = $1
),
profits AS (
    SELECT t.user_id, COALESCE(SUM(t.amount), 0)::BIGINT AS profit
    FROM transactions t
    CROSS JOIN bounds b
    WHERE t.created_at >= b.started_at
      AND t.created_at < b.session_end_at
      AND t.type IN ('Bet', 'Win', 'Refund')
    GROUP BY t.user_id
),
max_profit AS (
    SELECT MAX(profit) AS profit
    FROM profits
)
SELECT p.user_id
FROM profits p
CROSS JOIN max_profit m
WHERE p.profit = m.profit;

-- name: CreateStreamSessionWinner :exec
INSERT INTO stream_session_winners (stream_session_id, user_id)
VALUES ($1, $2)
ON CONFLICT (stream_session_id, user_id) DO NOTHING;
