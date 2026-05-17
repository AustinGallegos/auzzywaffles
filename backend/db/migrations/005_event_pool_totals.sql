CREATE TABLE event_pool_totals (
    event_id INT NOT NULL REFERENCES events(id),
    side TEXT NOT NULL,
    amount BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id, side),
    CONSTRAINT event_pool_totals_amount_nonnegative CHECK (amount >= 0)
);
