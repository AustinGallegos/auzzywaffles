WITH grouped_wins AS (
    SELECT
        t.user_id,
        t.event_id,
        b.side,
        SUM(t.amount) AS total_amount,
        MIN(t.created_at) AS first_created_at
    FROM transactions t
    JOIN bets b ON t.bet_id = b.id
    WHERE t.type = 'Win'
    GROUP BY t.user_id, t.event_id, b.side
),
removed AS (
    DELETE FROM transactions t
    USING bets b
    WHERE t.type = 'Win'
      AND t.bet_id = b.id
    RETURNING t.user_id, t.event_id, b.side
)
INSERT INTO transactions (user_id, amount, type, event_id, bet_id, created_at)
SELECT g.user_id,
       g.total_amount,
       'Win',
       g.event_id,
       NULL,
       g.first_created_at
FROM grouped_wins g
WHERE EXISTS (
    SELECT 1
    FROM removed r
    WHERE r.user_id = g.user_id
      AND r.event_id = g.event_id
      AND r.side = g.side
);
