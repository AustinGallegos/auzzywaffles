CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    email TEXT UNIQUE NOT NULL DEFAULT '',
    password TEXT NOT NULL, -- bcrypt hashed password
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    balance BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT username_format CHECK (username ~ '^[a-zA-Z0-9_]{3,20}$')
);

CREATE INDEX idx_users_balance_desc ON users (balance DESC);

-- use cd parimutuel/backend
-- then echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc
-- then source ~/.zshrc
-- then sqlc generate to migrate

-- to connect on terminal, psql -U auzzy -d parimutuel
-- \conninfo
-- Example:
-- INSERT INTO events (name, description, end_time)
-- VALUES ('Red vs Blue', 'First showdown', NOW() + INTERVAL '5 minutes');
-- SELECT * FROM events;

-- use psql -h winfluence.che0eq6a2mrc.us-west-1.rds.amazonaws.com -U auzzy -d winfluence
