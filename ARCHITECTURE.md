# CekAman System Architecture

## Overview

CekAman is a read-heavy modular monolith. The Next.js PWA calls a Go REST API. PostgreSQL is the source of truth; Redis accelerates lookup and provides rate limiting. Evidence processing is kept out of the lookup path.

```text
Next.js PWA ── HTTPS REST ── Go API
   │                           ├── Redis cache and rate limiter
   └── IndexedDB                ├── PostgreSQL (entities, reports, users, disputes)
                               └── Private evidence storage / processing (Phase 2)
```

## Lookup flow

1. The client and server normalize the query using the same documented rules.
2. The server detects one entity type. A phone-shaped value is a `PHONE_WA`; it is not assumed to belong to a specific e-wallet provider.
3. The API checks Redis, then queries PostgreSQL using the unique entity key.
4. An entity with no reports or trusted verification is `YELLOW` (unknown; use caution). A pending report does not make an entity `RED`.
5. `RED` requires either two approved reports from distinct reporters or one approved report whose evidence a moderator has explicitly confirmed. `GREEN` requires an explicit trusted/verified designation, no pending or approved scam reports, and no open dispute that suspends that designation.

Lookup responses contain only public summary fields. They never expose reporter identities, contacts, private notes, or raw evidence. The Go endpoint uses Redis for a 60-request/minute per-client limit and a short-lived result cache (30 seconds for known entities, 15 seconds for unknown entities). Cache keys are HMACs; cache values contain only public result aggregates. Configure a stable `CACHE_KEY_SECRET` when running multiple API replicas. Cache failures do not block database lookups; rate-limit failures fail closed.

The frontend proxies `/api/v1/*` to `API_URL` (default `http://localhost:8080`). Rate limiting trusts `X-Forwarded-For` only when the direct peer is in `TRUSTED_PROXY_CIDRS`. Configure only controlled proxies and ensure they append/sanitize the forwarded chain. Without a trusted proxy, the API uses the direct peer address. Performance goals are measured only against a named environment and workload; no latency target is a guarantee by itself.

## Reporting, moderation, and disputes

Report submission and moderation are authenticated workflows. Evidence is stored privately. Client masking is a convenience; server-side processing removes EXIF metadata and only reviewed/redacted derivatives may ever be made public. A reporter may have only one active report per entity. Pending reports do not contribute to public verified counts or losses.

When moderation status changes, report status and derived entity counters/risk are updated atomically in a database transaction. Disputes are recorded separately and may suspend a prior green designation pending review; they do not erase the report history.

## Privacy and identity

Google OAuth identifies an account; phone verification is a separate capability and must not be represented as implemented until its provider and consent flow exist. Store only necessary identity data, protect secrets, and keep evidence and contact details out of public endpoints.

## Offline and sharing

The future high-risk sync endpoint sends a compact, timestamped snapshot/delta containing only fields needed for local matching. Offline results are marked with their last update time and may be stale. Open Graph result images are generated from public summary data only.
