-- name: CreateNotification :exec
INSERT INTO notifications (user_id, event_id, bet_id, result, net_amount)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, event_id, bet_id) DO UPDATE
SET result = EXCLUDED.result,
    net_amount = EXCLUDED.net_amount,
    seen = FALSE,
    updated_at = now();
-- name: ListUnreadNotificationsByUser :many
SELECT
    n.user_id,
    n.event_id,
    n.bet_id,
    n.result,
    n.net_amount,
    n.seen,
    n.created_at,
    n.updated_at,
    e.name AS event_name,
    e.start_time,
    e.end_time,
    e.side_a,
    e.side_b,
    b.side
FROM notifications n
JOIN events e ON e.id = n.event_id
JOIN bets b ON b.id = n.bet_id
WHERE n.user_id = $1 AND n.seen = FALSE
ORDER BY n.created_at DESC;

-- name: MarkNotificationsSeen :exec
UPDATE notifications
SET seen = TRUE,
    updated_at = now()
WHERE user_id = $1
  AND event_id = $2
  AND bet_id = ANY(sqlc.arg(bet_ids)::int[]);
