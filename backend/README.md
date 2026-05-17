# Backend Configuration

This backend listens on port `8080`, loads environment variables from `backend/.env`, connects to Postgres, and serves the Gin API registered in `routes.SetupRoutes`.

## Public repo note

This repository is intended to be safe to publish publicly. Keep real credentials in `backend/.env`, which is gitignored, and do not commit secrets into tracked files.

## Running locally

From the repo root:

```bash
cp backend/.env.example backend/.env
go run ./backend
```

From the `backend/` directory:

```bash
cp .env.example .env
go run .
```

Fill `backend/.env` with real local values before starting the server.

Local defaults worth knowing:

- The backend listens on `:8080`.
- `backend/.env` is loaded automatically by the config loader.
- `CORS_ALLOWED_ORIGINS` defaults to `http://localhost:5173`.
- `BASE_URL` defaults to `http://localhost:8080`.
- `SECURE_COOKIES` defaults to `false` unless `BASE_URL` uses `https://`.

## Required environment variables

The backend will fail to start if any of these variables are missing.

For a public code showcase, document these values locally instead of committing a filled-in `.env` file.
Start by copying `backend/.env.example` to `backend/.env` and replacing the placeholders.

### Database

| Variable | Default | Description |
| --- | --- | --- |
| `DB_USER` | _required_ | Postgres user name. |
| `DB_PASSWORD` | _required_ | Postgres password. |
| `DB_HOST` | _required_ | Postgres host. |
| `DB_PORT` | _required_ | Postgres port. |
| `DB_NAME` | _required_ | Postgres database name. |
| `DB_SSLMODE` | `require` | SSL mode passed into the Postgres DSN. |
| `DB_SSLROOTCERT` | _(unset)_ | CA bundle path passed as `sslrootcert` when set. |

The current DSN builder only appends `sslmode` and optional `sslrootcert`. It does not currently read or document client certificate or client key settings.

For local development without TLS, set `DB_SSLMODE=disable`.

### Twitch auth and reward flow

| Variable | Default | Description |
| --- | --- | --- |
| `TWITCH_CLIENT_ID` | _required_ | Twitch application client ID. |
| `TWITCH_CLIENT_SECRET` | _required_ | Twitch application client secret. |
| `TWITCH_REDIRECT_URI` | _required_ | OAuth callback URL used by `/auth/twitch/callback`. |
| `TWITCH_REWARD_CHANNEL_LOGIN` | _required_ | Twitch channel login used by the reward-status checks. |

These values are startup-critical because the config loader validates them before the server boots.

## Optional environment variables

These variables adjust runtime behavior but are not required for process startup.

| Variable | Default | Description |
| --- | --- | --- |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Comma-separated allowed origins. `*` entries are ignored. The first resolved origin is also used as the default frontend URL in some flows. |
| `CORS_ALLOWED_HEADERS` | `Content-Type,X-CSRF-Token` | Comma-separated allowed CORS headers. `*` entries are ignored. |
| `BASE_URL` | `http://localhost:8080` | Backend base URL used to infer secure cookie defaults. |
| `SECURE_COOKIES` | inferred | Explicit cookie security override. Truthy values force secure cookies; falsy values disable them. |
| `DOMAIN` | _(unset)_ | Cookie domain override. |
| `GIN_MODE` | _(unset)_ | Set to `release` to run Gin in release mode. |
| `AUTH_REDIRECT_URL` | first `CORS_ALLOWED_ORIGINS` entry | Post-auth redirect target after Twitch login completes. |
| `GRACEFUL_SHUTDOWN_TIMEOUT` | `25s` | Graceful shutdown timeout parsed as a Go duration string. |
| `SPOTIFY_CLIENT_ID` | _(unset)_ | Spotify client ID for catalog search. |
| `SPOTIFY_CLIENT_SECRET` | _(unset)_ | Spotify client secret for catalog search. |

## Public sharing checklist

- Keep `backend/.env` untracked.
- Use local or deployment secret management for database, Twitch, Spotify, and Stripe credentials.
- Review Git history before publishing if secrets may have been committed in older branches or earlier commits.

## Integrations and behavior

### Health and readiness

- `GET /health` returns the basic health response.
- `GET /ready` is wired to the drain controller and is intended for readiness checks during shutdown-aware deployments.

### Spotify catalog search

`GET /spotify/search?q=<query>&limit=<n>` is always registered.

- If `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` are set, the route performs Spotify catalog lookups.
- If either value is missing, the route responds with `503 Service Unavailable`.

### Stripe checkout and webhook handling

Stripe configuration is route-dependent. The server can start without these variables, but the Stripe-backed routes will not work correctly unless they are set.

| Variable | Description |
| --- | --- |
| `STRIPE_SECRET_KEY` | Secret key used by checkout session creation and webhook fulfillment. |
| `STRIPE_WEBHOOK_SECRET` | Webhook signing secret used by `POST /webhook`. |
| `STRIPE_PRICE1K_ID` | Stripe price ID mapped to `1000` credits. |
| `STRIPE_PRICE3K_ID` | Stripe price ID mapped to `3000` credits. |
| `STRIPE_PRICE10K_ID` | Stripe price ID mapped to `10000` credits. |
| `STRIPE_PRICE25K_ID` | Stripe price ID mapped to `25000` credits. |
| `STRIPE_PRICE100K_ID` | Stripe price ID mapped to `100000` credits. |
| `STRIPE_PRICE1M_ID` | Stripe price ID mapped to `1000000` credits. |

Current behavior:

- `POST /create-checkout-session` validates the requested credit amount against the configured Stripe price IDs.
- `POST /webhook` verifies the Stripe signature using `STRIPE_WEBHOOK_SECRET`.
- Successful checkout completion maps the purchased Stripe price ID back to a credit balance update.

## Deployment sizing (ECS Fargate)

The compiled Go binary serves HTTP traffic on port `8080` using Gin and maintains a single Postgres connection pool for request handling and realtime notifications. In practice the API's steady-state resource footprint is modest, but it can briefly spike while handling concurrent requests, marshalling JSON payloads, and processing Postgres notifications. When deploying to AWS Fargate:

- Start with **0.5 vCPU and 1 GB RAM** (`cpu=512`, `memory=1024`).
- Increase to **1 vCPU and 2 GB RAM** (`cpu=1024`, `memory=2048`) if CPU stays elevated, realtime notifications are heavy, or payload processing grows.
- Enable autoscaling on CPU, and optionally memory, so the service can scale before saturation.

Record observations in CloudWatch after launch and adjust the task size accordingly. CPU pressure usually indicates high request volume or expensive queries. Memory pressure usually indicates large result sets, JSON buffers, or goroutines that are not being released promptly.
