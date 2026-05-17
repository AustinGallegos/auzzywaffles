CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    start_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    end_time TIMESTAMPTZ NOT NULL,
    winner TEXT,
    sport TEXT NOT NULL,
    side_a TEXT NOT NULL DEFAULT '',
    side_b TEXT NOT NULL DEFAULT '',
    side_a_color TEXT NOT NULL DEFAULT '#ef4444',
    side_b_color TEXT NOT NULL DEFAULT '#3b82f6'
);

CREATE INDEX idx_events_sport_start_time ON events (sport, start_time);
CREATE INDEX idx_events_sport_end_time ON events (sport, end_time);
