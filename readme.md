# CekAman

CekAman is a progressive web app for checking Indonesian bank accounts, e-wallets, WhatsApp numbers, and suspicious domains before a transaction. Results communicate verified risk information and treat missing data as unknown, never as proof of safety.

## Stack

- Go 1.23+ API with `pgx/v5` and `go-redis/v9`
- Next.js App Router, TypeScript, Tailwind CSS, Serwist PWA
- PostgreSQL 17 as the source of truth; Redis for caching and rate limits
- Dexie/IndexedDB for a future offline high-risk cache

## Documentation

- `ARCHITECTURE.md`: components, lookup, privacy, and risk rules
- `DESIGN.md`: schema and user experience
- `SKILLS.md`: normalization and domain invariants
- `TODO.md`: implementation queue
- `AGENTS.md`: engineering workflow and invariants

## Local development

Prerequisites: Go 1.23+, Node.js 20+, npm, and Docker Compose v2.

Start PostgreSQL and Redis from the repository root with `docker compose -f deploy/compose.yaml up -d`. PostgreSQL is exposed on port 5432 and Redis on port 6379. The default password is for local development only; set `POSTGRES_PASSWORD` for a private environment.

Run the API from `backend` with `go run ./cmd/api` (initial health endpoint: `/healthz`). Run `npm install --workspace frontend` and `npm run dev --workspace frontend` from the repository root to start the PWA.

Configuration examples are in `backend/.env.example`. Never commit secrets.
