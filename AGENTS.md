# Engineering Rules for CekAman

## Workflow

- Treat `TODO.md` as the task queue and work from top to bottom, one item at a time.
- Complete and check each item before marking its checkbox complete.
- After each completed item, update `TODO.md`, make a dedicated commit, and push it to the current working branch before starting the next item.
- Continue to the next TODO item without asking the user for confirmation between tasks.
- Do not commit incomplete work or include unrelated user changes. Inspect Git status and stage only files for the current task.
- If a relevant check fails, fix it and rerun it before committing. If a push is blocked by conflicts, credentials, permissions, or remote failure, stop before the next item and report the blocker.

## Stack and interfaces

- Backend: Go 1.23+, `pgx/v5`, `go-redis/v9`; HTTP API under `/api/v1`.
- Frontend: Next.js App Router, TypeScript, Tailwind CSS, Serwist PWA, Dexie for offline data.
- Data: PostgreSQL 17 with migrations tracked in the repository; Redis is a cache and rate-limit store, never the source of truth.
- Keep the monorepo runnable locally with documented environment configuration and Docker Compose services.

## Domain and privacy invariants

- An entity with no reports or no authoritative verification is `YELLOW` (unknown/caution), never `GREEN` merely because no report exists. `GREEN` requires an explicit trusted/verified status and no pending or approved scam reports or open disputes.
- `RED` is derived only from approved reports: at least two distinct reporters, or one approved report with a moderator-confirmed valid proof. Pending reports must not turn an entity red.
- Public lookup responses must not expose reporter identity/contact, raw evidence, or private moderation notes. Evidence is private until reviewed and redacted.
- Normalize equivalent inputs identically in Go and TypeScript. Detect a phone number as `PHONE_WA`; do not infer a particular e-wallet without an explicit provider. Provider is nullable and participates in entity uniqueness.
- A reporter may submit at most one active report per entity. New or low-reputation accounts remain pending moderation.
- Changes to report moderation status and derived entity risk counters/level must be applied atomically in one database transaction.
- Strip image metadata server-side; client-side masking is helpful but not a security boundary.

## TODO execution

- Implement each checkbox as a reviewable vertical slice and add relevant tests where the TODO explicitly requests them or correctness depends on them.
- Do not claim performance targets such as P95 latency until measured under a named environment and workload.
- When all TODO items are complete, summarize implementation and commits.
