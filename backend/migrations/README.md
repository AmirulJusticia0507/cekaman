# Database migrations

The initial schema targets PostgreSQL 17 and enables `pg_trgm`. Apply it to a new local database with:

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/migrations/000001_initial_schema.up.sql
```

Rollback with `000001_initial_schema.down.sql`. The rollback keeps `pg_trgm` installed because extensions may be shared by other applications in the same database.

Report status and entity aggregates are recalculated in PostgreSQL triggers in the same transaction. Pending reports do not change verified counts or risk. One report can make an entity red only when a moderator sets `evidence_verified = true`; otherwise two distinct approved reporters are required. Open disputes suspend a trusted green status.

Validate risk triggers using a disposable database with the schema applied:

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/migrations/000001_initial_schema.test.sql
```

The script wraps its checks in a transaction and rolls all test rows back.
