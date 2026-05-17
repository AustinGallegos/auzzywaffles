# AuzzyWaffles.com

AuzzyWaffles.com is a Twitch-integrated parimutuel prediction app with real-time event pools, stream overlays, and credit-based betting.

The repository contains the full stack for a livestream-focused product where viewers can log in with Twitch, place credit-backed predictions on featured events, follow live standings, top up balances through Stripe, and participate in stream-side interactions like song requests.

## Features

- Featured event betting with two-sided parimutuel pools
- Real-time featured event updates and live standings
- Twitch authentication and session-backed user flows
- Credit balances, payouts, and Stripe-powered top-ups
- Stream overlay views for featured events and standings
- Spotify-backed song search and song request flows

## Stack

- Backend: Go, Gin, PostgreSQL, sqlc
- Frontend: React, Vite
- Integrations: Twitch OAuth, Stripe Checkout, Spotify catalog search

## Repository Layout

```text
.
├── backend/    Go API, database access, realtime notifications, route tests
├── frontend/   React client, overlay views, hooks, component tests
├── scripts/    Small deployment/support scripts
└── buildspec-*.yml  Deployment build definitions
```

## Quick Start

1. Configure the backend environment variables described in [`backend/README.md`](backend/README.md).
2. Configure the frontend environment variables described in [`frontend/README.md`](frontend/README.md).
3. Start the backend from the `backend/` directory:

```bash
cd backend
go run .
```

4. Start the frontend from the `frontend/` directory:

```bash
npm install
npm run dev
```

By default, the backend listens on `:8080`, and the frontend uses Vite's local development server.

## Configuration

Service-specific configuration, required environment variables, and integration details live in:

- [`backend/README.md`](backend/README.md)
- [`frontend/README.md`](frontend/README.md)

## Deployment Notes

The repo includes Dockerfiles and buildspec files for deployment workflows:

- `backend/Dockerfile`
- `backend/migrations.Dockerfile`
- `frontend/dockerfile`
- `buildspec-backend.yml`
- `buildspec-frontend.yml`
- `buildspec-migrations-client.yml`
- `buildspec-postgres-base.yml`

## Further Reading

- Backend routes, database migrations, and tests: [`backend/`](backend/)
- Frontend app, overlays, and component tests: [`frontend/`](frontend/)
