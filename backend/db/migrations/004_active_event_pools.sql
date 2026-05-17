CREATE TABLE active_event_pools (
    event_id INT NOT NULL REFERENCES events(id),
    side TEXT NOT NULL,
    bucket INT NOT NULL,
    amount BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id, side, bucket),
    CONSTRAINT active_event_pools_bucket_check CHECK (bucket >= 0 AND bucket < 100),
    CONSTRAINT active_event_pools_amount_nonnegative CHECK (amount >= 0)
);
