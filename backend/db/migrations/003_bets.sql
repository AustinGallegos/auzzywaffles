CREATE TABLE bets (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    event_id INT NOT NULL REFERENCES events(id),
    side TEXT NOT NULL,
    amount BIGINT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    CONSTRAINT bets_amount_positive CHECK (amount > 0)
);

CREATE INDEX idx_bets_user_event ON bets (user_id, event_id);
CREATE INDEX idx_bets_event_side ON bets (event_id, side);
