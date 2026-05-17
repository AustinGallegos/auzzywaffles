# Frontend Configuration

This frontend runs the Vite-based React client for the parimutuel app. It loads environment variables from `frontend/.env`, connects to the backend API, and initializes the Stripe-backed checkout UI used for credit purchases.

## Public repo note

This repository is intended to be safe to publish publicly. Keep real frontend values in `frontend/.env`, which is gitignored, and do not commit local configuration into tracked files.

## Running locally

From the `frontend/` directory:

```bash
npm install
cp .env.example .env
npm run dev
```

Fill `frontend/.env` with real local values before starting the dev server.

Local defaults worth knowing:

- The dev server is started with `npm run dev`.
- Vite serves the app using its default local development settings unless you override them externally.
- `frontend/.env` is the expected source for runtime configuration during local development.

## Required environment variables

The frontend will fail during startup if either of these variables is missing because `src/config.js` validates them immediately.

For a public code showcase, document these values locally instead of committing a filled-in `.env` file.
Start by copying `frontend/.env.example` to `frontend/.env` and replacing the placeholders.

| Variable | Default | Description |
| --- | --- | --- |
| `VITE_API_BASE_URL` | _required_ | Base URL for the backend API used by the frontend data and auth flows. |
| `VITE_STRIPE_PUBLISHABLE_KEY` | _required_ | Stripe publishable key used to initialize checkout-related UI. |

These values are startup-critical because the frontend configuration module throws if either value is missing.

## Available scripts

The frontend package currently exposes these scripts:

| Command | Description |
| --- | --- |
| `npm run dev` | Start the Vite development server. |
| `npm run build` | Build the production frontend bundle. |
| `npm run test` | Run the Vitest test suite. |
| `npm run lint` | Run ESLint against the frontend source tree. |
| `npm run preview` | Serve the built frontend bundle locally for preview. |

## Public sharing checklist

- Keep `frontend/.env` untracked.
- Do not commit build output, coverage reports, or other local-only artifacts.
- Review Git history before publishing if frontend credentials or test values may have been committed in earlier work.

## Integrations and behavior

### Backend API integration

The frontend depends on `VITE_API_BASE_URL` for API requests, auth-related flows, and live application state. If this value points at the wrong backend, the UI may load but the application flows will not function correctly.

### Stripe checkout integration

The frontend depends on `VITE_STRIPE_PUBLISHABLE_KEY` to initialize Stripe in the browser for the credits purchase flow. This is a publishable client-side key, but it still should be managed through local or deployment configuration rather than committed directly into the repository.
