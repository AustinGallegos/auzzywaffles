CREATE TABLE user_sport_earnings (
    user_id INT REFERENCES users(id),
    sport TEXT,
    earnings BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, sport)
);

CREATE INDEX idx_user_sport_earnings_sport_earnings_desc ON user_sport_earnings (sport, earnings DESC);
