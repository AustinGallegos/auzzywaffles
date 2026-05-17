-- name: AddActiveEventPool :one
UPDATE active_event_pools
SET amount = amount + $4
WHERE event_id = $1 AND side = $2 AND bucket = $3
RETURNING event_id, side, bucket, amount;

-- name: CreateActiveEventPool :one
INSERT INTO active_event_pools (event_id, side, bucket, amount)
VALUES ($1, $2, $3, $4)
RETURNING event_id, side, bucket, amount;

-- name: ListActiveEventPoolTotals :many
SELECT side,
    COALESCE(SUM(amount), 0)::bigint AS amount
FROM active_event_pools
WHERE event_id = $1
GROUP BY side;

-- name: DeleteActiveEventPools :exec
DELETE FROM active_event_pools
WHERE event_id = $1;
