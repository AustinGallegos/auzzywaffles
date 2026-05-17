WITH fixed_events AS (
    SELECT id FROM events WHERE market = 'fixed'
),
fixed_bets AS (
    SELECT id FROM bets WHERE event_id IN (SELECT id FROM fixed_events)
)
DELETE FROM notifications
WHERE event_id IN (SELECT id FROM fixed_events)
   OR bet_id IN (SELECT id FROM fixed_bets);

WITH fixed_events AS (
    SELECT id FROM events WHERE market = 'fixed'
),
fixed_bets AS (
    SELECT id FROM bets WHERE event_id IN (SELECT id FROM fixed_events)
)
DELETE FROM transactions
WHERE event_id IN (SELECT id FROM fixed_events)
   OR bet_id IN (SELECT id FROM fixed_bets);

DELETE FROM bets
WHERE event_id IN (SELECT id FROM events WHERE market = 'fixed');

DELETE FROM event_odds_snapshots
WHERE event_id IN (SELECT id FROM events WHERE market = 'fixed');

DELETE FROM active_event_pools
WHERE event_id IN (SELECT id FROM events WHERE market = 'fixed');

DELETE FROM event_pool_totals
WHERE event_id IN (SELECT id FROM events WHERE market = 'fixed');

DELETE FROM events
WHERE market = 'fixed';
