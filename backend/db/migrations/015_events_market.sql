ALTER TABLE events
    ADD COLUMN market TEXT NOT NULL DEFAULT 'parimutuel',
    ADD COLUMN side_a_odds INT,
    ADD COLUMN side_b_odds INT;
