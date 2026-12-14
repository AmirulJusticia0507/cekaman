# CekAman monorepo

## Prerequisites

- Go 1.23 or newer
- Node.js 20 or newer and npm
- Docker Compose v2

## Start local data services

From the repository root, run `docker compose -f deploy/compose.yaml up -d`. PostgreSQL is available on port 5432 and Redis on port 6379. Local credentials are for development only; set `POSTGRES_PASSWORD` for a private local environment.

## Backend

From `backend`, run `go mod download` then `go run ./cmd/api` (API implementation is added in a later Phase 1 task).

## Frontend

From the repository root, run `npm install --workspace frontend`, then `npm run dev --workspace frontend`.

Configuration examples are in `backend/.env.example`. Never commit secrets.
