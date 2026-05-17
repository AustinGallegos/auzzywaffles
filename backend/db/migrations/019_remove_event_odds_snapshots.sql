ALTER TABLE bets
    DROP COLUMN IF EXISTS odds_snapshot_id;

DROP TABLE IF EXISTS event_odds_snapshots;
