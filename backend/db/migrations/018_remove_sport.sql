ALTER TABLE events
    DROP COLUMN IF EXISTS sport;

DROP TABLE IF EXISTS user_sport_earnings;

CREATE OR REPLACE FUNCTION notify_event_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'events_updates',
        json_build_object(
            'event_id', NEW.id
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION notify_active_event_pool_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'active_event_pools_updates',
        json_build_object(
            'event_id', NEW.event_id
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION notify_bet_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'bets_updates',
        json_build_object(
            'event_id', NEW.event_id,
            'user_id', NEW.user_id
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
