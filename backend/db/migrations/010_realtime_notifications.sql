CREATE OR REPLACE FUNCTION notify_event_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'events_updates',
        json_build_object(
            'event_id', NEW.id,
            'sport', NEW.sport
        )::text
    );
    IF TG_OP = 'UPDATE' AND OLD.sport IS DISTINCT FROM NEW.sport THEN
        PERFORM pg_notify(
            'events_updates',
            json_build_object(
                'event_id', NEW.id,
                'sport', OLD.sport
            )::text
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION notify_active_event_pool_change() RETURNS trigger AS $$
DECLARE
    sport TEXT;
BEGIN
    SELECT e.sport INTO sport FROM events e WHERE e.id = NEW.event_id;
    PERFORM pg_notify(
        'active_event_pools_updates',
        json_build_object(
            'event_id', NEW.event_id,
            'sport', sport
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION notify_bet_change() RETURNS trigger AS $$
DECLARE
    sport TEXT;
BEGIN
    SELECT e.sport INTO sport FROM events e WHERE e.id = NEW.event_id;
    PERFORM pg_notify(
        'bets_updates',
        json_build_object(
            'event_id', NEW.event_id,
            'sport', sport,
            'user_id', NEW.user_id
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER bets_notify_change
AFTER INSERT OR UPDATE ON bets
FOR EACH ROW EXECUTE FUNCTION notify_bet_change();

CREATE TRIGGER active_event_pools_notify_change
AFTER INSERT OR UPDATE ON active_event_pools
FOR EACH ROW EXECUTE FUNCTION notify_active_event_pool_change();

CREATE TRIGGER events_notify_change
AFTER INSERT OR UPDATE ON events
FOR EACH ROW EXECUTE FUNCTION notify_event_change();
