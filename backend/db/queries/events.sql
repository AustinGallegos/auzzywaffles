-- name: CreateEvent :one
INSERT INTO events (name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color;

-- name: GetActiveEvent :one
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE end_time > now() AND start_time <= now()
ORDER BY end_time ASC
LIMIT 1;

-- name: ListActiveEvents :many
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE end_time > now()
  AND start_time <= now()
ORDER BY end_time ASC, id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetEvent :one
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE id = $1;

-- name: GetMostRecentEvent :one
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE end_time <= now()
ORDER BY end_time DESC
LIMIT 1;

-- name: SetEventWinner :exec
UPDATE events SET winner = $2 WHERE id = $1;

-- name: ListUpcomingEvents :many
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE start_time > now()
ORDER BY start_time ASC, id ASC
LIMIT $1 OFFSET $2;

-- name: GetNextEvent :one
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE start_time > now()
ORDER BY start_time ASC
LIMIT 1;

-- name: ListPreviousEvents :many
SELECT id, name, description, start_time, end_time, winner, side_a, side_b, side_a_color, side_b_color FROM events
WHERE end_time <= now()
ORDER BY end_time DESC, id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: ListEventsWithUserActiveBets :many
SELECT DISTINCT e.id, e.name, e.description, e.start_time, e.end_time, e.winner, e.side_a, e.side_b, e.side_a_color, e.side_b_color
        FROM events e
JOIN bets b ON b.event_id = e.id
WHERE b.user_id = $1 AND e.winner IS NULL
ORDER BY e.end_time ASC, e.id ASC;

-- name: ListEventsWithUserSettledBets :many
SELECT DISTINCT e.id, e.name, e.description, e.start_time, e.end_time, e.winner, e.side_a, e.side_b, e.side_a_color, e.side_b_color
        FROM events e
JOIN bets b ON b.event_id = e.id
WHERE b.user_id = $1 AND e.winner IS NOT NULL
ORDER BY e.end_time DESC, e.id DESC;

-- name: ListFinishedEventsNoWinner :many
SELECT id, name FROM events
WHERE end_time <= now() AND winner is NULL
ORDER BY end_time DESC, id DESC;

-- name: GetEventByNameAndEndTime :one
SELECT name, end_time FROM events
WHERE name = $1 AND end_time = $2
LIMIT 1;

-- name: GetPreviousAndActiveEvent :one
SELECT name, end_time FROM events
WHERE start_time < now()
ORDER BY end_time DESC
LIMIT 1;

-- name: HasActiveEvent :one
SELECT EXISTS(
    SELECT 1
    FROM events
    WHERE end_time > now()
);

-- name: SetActiveEventEndTimeSoon :one
WITH active_event AS (
    SELECT id
    FROM events
    WHERE start_time <= now() AND end_time > now()
    ORDER BY end_time ASC, id ASC
    LIMIT 1
)
UPDATE events
SET end_time = now() + interval '30 seconds'
WHERE id = (SELECT id FROM active_event)
RETURNING id;

-- name: EndActiveEventNow :one
WITH active_event AS (
    SELECT id
    FROM events
    WHERE start_time <= now() AND end_time > now()
    ORDER BY end_time ASC, id ASC
    LIMIT 1
)
UPDATE events
SET end_time = now()
WHERE id = (SELECT id FROM active_event)
RETURNING id;

-- name: AddThirtySecondsToActiveEventEndTime :one
WITH active_event AS (
    SELECT id
    FROM events
    WHERE start_time <= now() AND end_time > now()
    ORDER BY end_time ASC, id ASC
    LIMIT 1
)
UPDATE events
SET end_time = end_time + interval '30 seconds'
WHERE id = (SELECT id FROM active_event)
RETURNING id;
