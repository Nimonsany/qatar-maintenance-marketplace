# DEV-025 — isolated PostgreSQL role and database plan

**PLANNING ONLY. No executable database or role creation commands are delivered.**

## T-01/T-02 — target and privilege separation

- PostgreSQL target: verified local `18/main`, Unix socket, port 5432. Existing two non-template databases and their owners must not be modified.
- Proposed new database: `qmm_dev`; proposed application role: `qmm_app`; proposed migration role: `qmm_migrator`.
- DEV-024C reported **no collisions** for `qmm_dev` and `qmm_app`. Collision for `qmm_migrator` **has not been checked**; do not assume it is available.
- No credentials, passwords, connection strings, CREATE ROLE, CREATE DATABASE, GRANT, or migrations in this batch.
- App role: LOGIN, only dedicated database CONNECT/USAGE and minimum per-table DML after approval. NO superuser, CREATEDB, CREATEROLE, schema CREATE, ownership, BYPASSRLS, replication or cluster-wide privileges.
- Migration role: separately authenticated identity; only proposed dedicated database/schema DDL scope, no superuser, CREATEROLE or CREATEDB, no cross-database privileges. Actual grant design needs PostgreSQL catalog review.
- Ownership of `qmm_dev` and schema should be a distinct no-login owner role if approved; otherwise review how to deny application-role DDL. Do not silently make `qmm_app` database/schema owner.
- Default privileges and public schema CREATE/CONNECT must be reviewed. Object creation under migrations must never be available to app runtime credentials.
- Future role provisioning should use secure credential management, not persisted plaintext or passwords in chat/CLI history.
- Historical DEC-001..005 are preserved. PostgreSQL development direction is owner approved; actual role/database creation is NOT approved.

## Blocking isolation gates

1. Verify dedicated names including migration/owner roles against catalogs (read-only), and determine existing app dependencies without touching them.
2. Explicit owner authorization for database/role creation before any DDL.
3. Audited implementation script must abort if target names exist, if cluster differs, or if any unrelated object is present.
4. Never drop/reset/reconfigure an existing cluster/database; never alter other projects.
