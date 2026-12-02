# DEV-022 — schema and integration planning draft

**Status: DRAFT, NOT AN APPROVED MIGRATION. DO NOT EXECUTE SQL.**

- Target: isolated PostgreSQL development database, subject to separate environment inspection and owner approval.
- SQL is stored under `internal/dev022persistence/drafts/` to avoid automatic migration discovery.
- Existing `application.Repository` and all runtime routing remain unchanged.
- `service_requests` holds one quotation/provider in the first MVP model; more than one quotation requires redesign.
- Photos remain opaque references, at most five, with no file-upload capability.
- `booking_events` models an append-only record by application convention; real immutability permissions/triggers require later review.
- `idempotency_records` is a *candidate* shape. It lacks expiry/replay policy and transaction-scoped atomic insertion implementation.
- Workers' legal eligibility and discovery, admin authorization/MFA, authoritative session-state revocation/commit ordering, and company membership must be specified before any live write path.
- Future transactional update must verify trusted identity and locked authoritative booking/version, and atomically update booking, event and deduplication result.
- Review SQL types, consistency checks, FK behavior, indexes and retention before any owner-authorized migration.
- No DROP/rollback SQL is delivered. Rollback/recovery design requires separately reviewed procedures plus backup/restore validation.
- No DB secrets, connection strings, database connections, database creation or migrations are included.
