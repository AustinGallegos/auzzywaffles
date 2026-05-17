CREATE TABLE stream_sessions (
    id SERIAL PRIMARY KEY,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    status TEXT NOT NULL CHECK (status IN ('active', 'ended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT stream_sessions_status_ended_at_check CHECK (
        (status = 'active' AND ended_at IS NULL)
        OR (status = 'ended' AND ended_at IS NOT NULL)
    )
);

CREATE UNIQUE INDEX idx_stream_sessions_one_active
    ON stream_sessions ((1))
    WHERE status = 'active';

CREATE TABLE stream_session_winners (
    stream_session_id INT NOT NULL REFERENCES stream_sessions(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (stream_session_id, user_id)
);

CREATE INDEX idx_stream_session_winners_user_id
    ON stream_session_winners (user_id);
