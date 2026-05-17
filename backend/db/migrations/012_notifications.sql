CREATE TABLE notifications (
    user_id INT NOT NULL REFERENCES users(id),
    event_id INT NOT NULL REFERENCES events(id),
    bet_id INT NOT NULL REFERENCES bets(id),
    result TEXT NOT NULL CHECK (result IN ('win', 'loss')),
    net_amount BIGINT NOT NULL,
    seen BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, event_id, bet_id)
);

CREATE INDEX idx_notifications_user_unseen ON notifications (user_id) WHERE seen = FALSE;

CREATE OR REPLACE FUNCTION notify_notification_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'notifications_updates',
        json_build_object('user_id', NEW.user_id)::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notifications_notify_change
AFTER INSERT OR UPDATE ON notifications
FOR EACH ROW EXECUTE FUNCTION notify_notification_change();
