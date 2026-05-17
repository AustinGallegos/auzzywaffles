CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    amount BIGINT NOT NULL,
    type TEXT NOT NULL,
    event_id INT REFERENCES events(id),
    bet_id INT REFERENCES bets(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user ON transactions (user_id, created_at);
