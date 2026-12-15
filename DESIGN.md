# CekAman Data Schema and UX Design

## PostgreSQL schema

The initial schema is introduced by versioned SQL migrations. Use UUID primary keys and UTC `TIMESTAMPTZ` timestamps.

### `entities`

- `id UUID PRIMARY KEY`
- `entity_type`: `BANK_ACCOUNT | EWALLET | PHONE_WA | URL_DOMAIN`
- `normalized_value TEXT NOT NULL`
- `provider_code TEXT NULL`: known bank/e-wallet provider where explicitly selected or verified; nullable for unknown provider.
- Unique key: `(entity_type, provider_code, normalized_value)`; migrations must handle PostgreSQL NULL uniqueness deliberately (for example `NULLS NOT DISTINCT` on PostgreSQL 15+).
- `risk_level`: `GREEN | YELLOW | RED`; default `YELLOW`.
- `is_trusted BOOLEAN NOT NULL DEFAULT FALSE`: explicit trusted/verified designation, never inferred from absence of reports.
- `verified_report_count INTEGER NOT NULL DEFAULT 0`, `total_loss_reported BIGINT NOT NULL DEFAULT 0`.
- `scam_categories TEXT[] NOT NULL DEFAULT '{}'`, `last_reported_at TIMESTAMPTZ NULL`, timestamps.

### `users`

Store `google_sub` as a unique provider subject, optional email hash and encrypted phone only when needed, a reputation score, role (`USER | MODERATOR | ADMIN`), ban state, and timestamps. Secrets and plaintext credentials do not belong in this table.

### `scam_reports`

Include entity and reporter foreign keys, incident date, nonnegative loss amount, category, chronology, private evidence object references (JSONB), status (`PENDING | APPROVED | REJECTED`), moderator id/note, and timestamps. Enforce one active report per reporter/entity with an appropriate partial unique index. Pending reports do not affect public risk aggregates.

### `dispute_tickets`

Include entity id, claimant name/contact (private), rebuttal chronology, private proof object references, status (`OPEN | RESOLVED_CLEARED | RESOLVED_UPHELD`), and timestamps. Disputes do not delete reports.

## Risk presentation

- **RED:** approved scam reports meet the documented evidence/independent-reporter threshold.
- **YELLOW:** no established status, only pending reports, or an active dispute suspends trusted status. Pending reports also suspend a prior green status. Copy should say “Belum ada data terverifikasi — tetap waspada”; it must not imply safety.
- **GREEN:** explicit trusted/verified status and no pending or approved scam report or suspending dispute. It means verified status within CekAman, not a guarantee of safe transactions.

Public cards show counts, aggregate reported losses, and categories only when available. Evidence is not shown publicly in the initial release.

## UX

The home page centers on one search box and a paste action. Results use labeled status text and accessible color contrast. Search should work without a login. Reporting actions may require authentication. Avoid auto-focus on mobile if it unexpectedly opens the keyboard.
