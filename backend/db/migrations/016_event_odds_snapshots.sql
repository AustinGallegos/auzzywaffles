CREATE TABLE event_odds_snapshots (
    id SERIAL PRIMARY KEY,
    event_id INT NOT NULL REFERENCES events(id),
    side_a_odds INT,
    side_b_odds INT,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_event_odds_snapshots_event_id_created_at ON event_odds_snapshots (event_id, created_at DESC);

ALTER TABLE bets
    ADD COLUMN odds_snapshot_id INT REFERENCES event_odds_snapshots(id);
