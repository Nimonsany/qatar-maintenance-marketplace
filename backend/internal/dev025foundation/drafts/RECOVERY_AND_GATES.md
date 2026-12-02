# DEV-025 — review gaps, backup and acceptance gates

**PROPOSED SAFETY PLAN. No backup, restore, migration, SQL execution or infrastructure action is authorized.**

## T-03 — draft SQL review

- Candidate evolves DEV-022 draft without modifying it. Draft is under this `drafts/` directory, not an executable migration location.
- `booking_events` unique `(request_id, booking_version)` gives uniqueness, but does NOT enforce append-only immutability; permissions/privileges need review.
- Idempotency needs request payload fingerprint semantics, retry TTL/retention, operation namespace, and safe replay authorization.
- Concurrency needs a real DB transaction, row locks or compare-and-swap version checks, and atomic booking/event/idempotency commit.
- Session revocation ordering across identity/session store and booking transaction remains an explicit unresolved blocker.
- Worker eligibility, discovery, quotation, admin scope/MFA and company membership are not approved production policies. Keep quotation fail-closed.
- Draft check constraints are not comprehensive: UTF-8/control char/whitespace validation, status transition constraints, audit state consistency, timestamp bounds, retention, auth/RLS, and referential identities require review.

## T-04 — migration and restore controls

1. Determine isolated database/role identifiers and non-target ownership; obtain owner approval first.
2. Review actual SQL, migration version naming, and lock/timeout strategy; make no attempt to apply draft as is.
3. Before any migration, define logical backup target, redaction/retention, encrypted storage and restore drill in a separate isolated scratch DB with new approval.
4. An explicit migration gate must check target database identifier, role, environment, hash of approved file, clean Git state and absence of non-target modifications.
5. No destructive down migration is provided. Rollback requires a documented restore or forward migration path, rehearsed and separately approved.

## T-05 — controlled build acceptance matrix (NOT EXECUTED)

- Safe creation scoped to new database and roles; existing databases unchanged (before/after catalog comparison).
- App role cannot CREATE/ALTER/DROP schema or read unrelated databases; migrate role has no cluster-wide rights.
- Schema constraints confirmed by SQL tests in isolated DB; migrations atomic or recoverable.
- Verify duplicate request/idempotency replay and altered payload conflicts across app restarts.
- Verify optimistic version conflicts, concurrent one-winner transitions, atomic booking/audit/dedup write.
- Verify fail-closed session revocation, role change, company membership change; define external commit/revocation ordering before production.
- Verify backup and restore consistency with separate explicit authorization.
- Full Go backend tests, race detector, vet, gofmt and exact Git file-scope PASS.
- Public routes, production authentication, payments and worker eligibility remain disabled.

## Owner approval gates

- Approval A: future catalog read-only checks for remaining `qmm_migrator`/owner name collisions.
- Approval B: narrowly scoped database/role creation on verified local cluster.
- Approval C: audited SQL migration execution (separate from B).
- Approval D: Git stage/commit/push (separate from A-C).
