# CekAman

CekAman is a progressive web app for checking Indonesian bank accounts, e-wallets, WhatsApp numbers, and suspicious domains before a transaction. Results communicate verified risk information and treat missing data as unknown, never as proof of safety.

The `/laporkan` page includes an in-browser evidence masking tool and report form. The source image stays on the device; only the new redacted PNG is sent with an authenticated report.

The `/sanggah` form accepts proof links or optional JPG/PNG uploads. Uploaded proof images have metadata stripped on the server and are stored in the private evidence directory.

## Stack

- Go 1.23+ API with `pgx/v5` and `go-redis/v9`
- Next.js App Router, TypeScript, Tailwind CSS, Serwist PWA
- PostgreSQL 17 as the source of truth; Redis for caching and rate limits
- Dexie/IndexedDB for a future offline high-risk cache

## Documentation

- `ARCHITECTURE.md`: components, lookup, privacy, and risk rules
- `OPERATIONS.md`: hosting choices and when to add identity, monitoring, or orchestration services
- `DESIGN.md`: schema and user experience
- `SKILLS.md`: normalization and domain invariants
- `TODO.md`: implementation queue
- `AGENTS.md`: engineering workflow and invariants

## Local development

Prerequisites: Go 1.23+, Node.js 20+, npm, and Docker Compose v2.

Before starting the local services, copy `.env.example` to `.env` in the repository root and set `POSTGRES_PASSWORD`. For a new database volume, choose a local password; for an existing volume, use the password it was initialized with because changing this variable does not rotate the database user's password. In PowerShell use `Copy-Item .env.example .env`; in Command Prompt use `copy .env.example .env`. From the repository root, start only PostgreSQL and Redis with `docker compose --env-file .env -f deploy/compose.yaml up -d postgres redis`; these map to `localhost:5437` and `localhost:6380`.

From the repository root, run `npm run dev:backend` to start the Go API (`/healthz`, `/readyz`, and `GET /api/v1/lookup`). The command loads `backend/.env` when present. Run `npm install --workspace frontend` and `npm run dev --workspace frontend` to start the PWA; Next.js proxies API requests to `API_URL` (default `http://localhost:8080`). Start PostgreSQL and Redis first with the Docker Compose command above.

Configuration examples are in `.env.example`, `backend/.env.example`, and `frontend/.env.example`. Copy `backend/.env.example` to `backend/.env`; for the Compose PostgreSQL service, set `DATABASE_URL` to `postgres://cekaman:<password>@localhost:5437/cekaman?sslmode=disable`, using the same password as the root `.env` and URL-encoding reserved characters. `npm run dev:backend` loads it automatically. For multi-instance deployments, set a random stable `CACHE_KEY_SECRET`; set `TRUSTED_PROXY_CIDRS` only to the CIDRs of controlled reverse proxies. Never commit secrets.

To enable Google sign-in, create an OAuth 2.0 web client and register the exact value of `GOOGLE_REDIRECT_URL` (local default: `http://localhost:8080/auth/google/callback`). Set the client ID and secret in the backend environment, and set `FRONTEND_URL` to the web app origin (local default: `http://localhost:3000`). For HTTPS deployments, set `COOKIE_SECURE=true`.

URL lookups can optionally check a normalized hostname against Google Web Risk. Enable the Web Risk API in Google Cloud, set `WEB_RISK_API_KEY` only in the backend environment, then restart the API. Only the hostname is sent to Web Risk; URL paths and query strings are not. A match is shown separately from community report risk, and no match is not a safety guarantee. Web Risk has a free allowance and may charge above it; review [current pricing](https://cloud.google.com/web-risk/pricing). Email addresses alone cannot establish that a message is spam or phishing; reliable sender authentication checks require message headers and SPF/DKIM/DMARC results.

The `/sanggah` form uses a visible Google reCAPTCHA v2 checkbox. Set `NEXT_PUBLIC_RECAPTCHA_SITE_KEY` in the frontend environment and the matching `RECAPTCHA_SECRET_KEY` only on the backend. Add both `localhost` and the deployed frontend hostname to the reCAPTCHA key's allowed domains. The backend checks each token with Google's verification endpoint and rejects submissions when the CAPTCHA is missing, invalid, or unavailable; the secret must never be exposed to the frontend.

## Deploy the frontend to Vercel

Deploy the Next.js frontend as a Vercel project and keep the Go API, PostgreSQL, Redis, and private evidence storage on a backend host. In Vercel, import this repository, set the Root Directory to `frontend`, and enable **Include source files outside of the Root Directory in the Build Step** so the npm workspace and root lockfile remain available. Keep the Next.js framework defaults.

Add `API_URL` in the Vercel project's Preview and Production environments with the public HTTPS origin of the Go API, without a trailing slash, then redeploy. The existing Next.js rewrites proxy `/api/v1/*` and `/auth/*` to that backend.

For Google login, set these variables on the backend host: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`, `FRONTEND_URL`, and `COOKIE_SECURE=true`. Set `GOOGLE_REDIRECT_URL` to `https://<your-vercel-domain>/auth/google/callback` and `FRONTEND_URL` to `https://<your-vercel-domain>`. Register that exact callback URI in the Google OAuth web client. The OAuth secret stays on the backend; do not add it to Vercel's `NEXT_PUBLIC_*` variables.

For CAPTCHA, add `NEXT_PUBLIC_RECAPTCHA_SITE_KEY` to the Vercel frontend project and `RECAPTCHA_SECRET_KEY` to the backend host. Use the same reCAPTCHA v2 checkbox key pair and allow the frontend's Vercel hostname in the key settings. Redeploy the frontend after setting the public key so Next.js includes it in the page bundle.
