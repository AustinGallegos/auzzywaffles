-- name: AddEventPoolTotal :one
INSERT INTO event_pool_totals (event_id, side, amount)
VALUES ($1, $2, $3)
ON CONFLICT (event_id, side) DO UPDATE
SET amount = event_pool_totals.amount + EXCLUDED.amount
RETURNING event_id, side, amount;

-- name: ListEventPoolTotals :many
SELECT side, amount
FROM event_pool_totals
WHERE event_id = $1;
