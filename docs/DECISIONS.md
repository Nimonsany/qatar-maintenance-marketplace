# QATAR MAINTENANCE MARKETPLACE — DECISION REGISTER

## Approved Decisions

### DEC-001 — Development Workflow
Status: APPROVED
Decision: Build the project in Chat Mode, slowly and phase by phase, with one verified task at a time.

### DEC-002 — Project Continuity
Status: APPROVED
Decision: Maintain PROJECT_MASTER.md, PROJECT_STATE.md, DECISIONS.md, CHANGELOG.md and HANDOFF.md as persistent project records.

### DEC-003 — Existing Project Safety
Status: APPROVED
Decision: Keep this project isolated. Do not modify other repositories, databases, services or project configurations.

### DEC-004 — Approval Gates
Status: APPROVED
Decision: Require owner approval before starting a new development phase or performing potentially destructive operations.

### DEC-005 — AI Collaboration
Status: APPROVED
Decision: ChatGPT provides step-by-step architecture, implementation guidance and review support. Codex may provide independent technical review. Do not rely on NVIDIA Nemotron as the primary architect.

## Proposed Technical Direction — NOT YET APPROVED
- Go modular-monolith backend
- PostgreSQL and PostGIS
- Next.js and TypeScript for web
- Flutter for mobile apps
- Cloud provider undecided

## External Dependencies — NOT APPROVED
- Qatar legal eligibility and permitted maintenance-work model
- Customer payment collection and PSP settlement arrangements
- Data protection, insurance, consumer rights and payroll boundaries

## Change Control
Never silently overwrite an approved decision. Record a new decision with the reason and owner approval before changing it.



## 2026-11-27 — Governance Reconciliation Record

### Purpose
Reconcile verified backend development with the historical
decision register without modifying previously approved decisions.

### Existing Approved Decisions
DEC-001 through DEC-005 remain approved and unchanged.

No previous approval is revoked, replaced or silently amended.

### Verified Technical Checkpoint
- Repository: Nimonsany/qatar-maintenance-marketplace
- Completed backend milestone: DEV-004E
- Git commit:
  117c1bfed966acabb4b8e1da35314995823c2c83
- Local main and origin/main synchronized at last verification.
- Backend regression and race tests: PASS.
- Code and Git safety review: PASS.

### Historical Phase 0.1 Governance Gap
- Phase 0.0 completion remains historically verified.
- The existing five continuity documents do not record
  formal owner approval for Phase 0.1.
- Phase 0.1 approval reconciliation remains unresolved.
- Subsequent backend commits do not, by themselves,
  establish formal Phase 0.1 approval or completion.
- Do not retroactively invent or infer an approval.

### DEV-004F Planning
Status: PLAN MODE ONLY

Proposed topic:
Backend Lifecycle Reliability Hardening.

Proposed work:
- Active-request graceful shutdown tests
- Shutdown timeout verification
- Forced-close fallback tests
- Deterministic test synchronization
- Preservation of existing API and security behavior

These are proposed technical requirements, not approved
BUILD instructions.

DEV-004F BUILD: NOT AUTHORIZED.

### Documentation Reconciliation Authorization
Status: OWNER AUTHORIZED

Scope:
- docs/PROJECT_STATE.md
- docs/HANDOFF.md
- docs/CHANGELOG.md
- docs/DECISIONS.md
- docs/PROJECT_MASTER.md

Conditions:
- Manual VS Code editing
- One document at a time
- Verify each step before proceeding
- Preserve historical decisions and records
- No backend modifications
- No database or infrastructure modifications
- No Git staging, commit or push
- No DEV-004F BUILD

### Pending Owner Decisions
- Reconcile historical Phase 0.1 approval evidence.
- Review and approve final DEV-004F technical scope.
- Provide separate BUILD authorization if appropriate.
- Provide separate Git authorization for documentation
  staging, commit and push.

### Change Control
This section records verified status and current restrictions.
It does not create or modify DEC-001 through DEC-005.

Any new binding architectural or business decision
requires explicit owner approval and a separate record.


## 2026-11-27 — DEV-008 Decision Register Status Addendum

This status addendum does NOT create, revoke or change any binding decision.
DEC-001, DEC-002, DEC-003, DEC-004 and DEC-005 remain APPROVED, unchanged.
The earlier DEV-004F PLAN-only and past documentation authorization entries
are preserved as historical records, not today's permission state.

### Verified Progress (Evidence, Not a New Approval)
- DEV-004F completed at a4b222e1aa01d4507c8d524861239c7d75769d8e.
- DEV-005 completed at 4a0be0e8b198f9ec0f495df444c8fff6f588f475.
- DEV-006 completed at 9b13814667e29009aed1150bcb5b1d3f4ad9b740.
- DEV-007 completed at db8f2e16773c8f5bb3b3efbf49adcb3393548778.
- Latest DEV-007 test and remote SHA verification: PASS.

### Unresolved Approvals and Controls
- No formal Phase 0.1 owner-approval record appears in the historical
  five continuity documents; the governance gap remains UNRESOLVED.
- DEV-008 authorizes documentation-only append reconciliation.
- Git staging, commits and push require separate approval.
- Existing proposed technical direction is not automatically ratified.
- No approval for live public marketplace endpoints, authentication
  integrations, database migrations, payment/PSP operations, cloud
  infrastructure or legally restricted Qatar services.
- Any new binding architecture/business decision needs an explicit
  owner approval and separately recorded decision number.


## 2026-12-02 — DEV-012 Continuity Reconciliation (CURRENT)

Status addendum ONLY. No new numbered decision is created; DEC-001, DEC-002, DEC-003, DEC-004 and DEC-005 are unchanged. The proposed technology direction and external dependencies remain proposed / not approved unless separately approved.

### Confirmed technical milestones
- DEV-008: five-document append-only reconciliation; Git checkpoint 0607d231fc3cacaf33a39204f4197000709dd549.
- DEV-009: isolated authboundary contracts and six Go files; commit 34b744d1518cf04511d4da91ef7e7419f7501d42.
- DEV-010: isolated identityintegration stack and tests; commit ee2738132afaf713f756595e182fe6dacd1ec319.
- DEV-011: isolated securityregression test suite (two _test.go files); commit c844eebb93d3510bc99959076d6bb6bc7c28b4e1.
- DEV-011 owner terminal evidence: security regression tests, full backend tests, race detector, go vet, formatting and exact file scope PASS; local HEAD matched direct GitHub main SHA; working tree clean.
- DEV-012: read-only architecture/security and release-readiness review completed in chat; NO code or Git artifact was produced by this audit.

### Preserved operating boundaries
- Existing production HTTP router only exposes the baseline health behavior; the marketplace contract adapter remains unregistered.
- No live authentication provider, credential signing, live booking routes, production database/migrations, payments/PSP, worker eligibility verification, cloud deployment or Qatar-restricted work activation.
- DEV-012 review is not a penetration test, external security certification or production readiness approval. Production release decision: NO-GO.

### Governance and authorization record
- Historical Phase 0.0 completion: 11/11 PASS.
- Earlier five documents did not record formal original Phase 0.1 approval; retain that historical gap; do not backdate or rewrite historical text.
- In later chat, owner explicitly stated prospective Phase 0.1 business-requirements/MVP-governance approval with user-declared effective date 2026-11-27. Record it as a later owner declaration, not proof of approval recorded in the historical documents and not retrospective authorization for prior work. Phase 0.1 is NOT marked complete.
- DEC-001 through DEC-005 remain APPROVED and UNCHANGED. No new binding architecture or business decision is approved by this status addendum.
- Owner authorized this append-only update of precisely the five continuity Markdown files. No Git stage, local commit or GitHub push has been authorized for this update.

### DEV-012 security/readiness findings (planning assessment)
- R-001: production cryptographic identity provider and key lifecycle absent — release blocker.
- R-002: persistent authoritative session revocation/role-state and concurrency guarantees absent — release blocker.
- R-003: booking persistence, migrations, transactional consistency and recovery absent — release blocker.
- R-004: consistent endpoint role-policy integration before public routing — high priority.
- R-005: Qatar worker/legal eligibility, payment custody and consumer safeguards require external verification/owner decisions — business release blocker.
- Further blockers: admin MFA/audit trail, operations monitoring, production testing and deployment readiness.
- DEV-013 production integration/security remediation is PROPOSED FOR PLANNING ONLY, not BUILD authorized.

### Next authorized action
- Verify the exact five-file append-only diff and historical-prefix preservation; report local verification evidence.
- Request separate explicit owner authorization before Git stage, commit or push.
- Do not modify backend, runtime routes, database, payment, infrastructure, other projects or these documents beyond this approved addendum.

## 2026-12-02 — DEV-057 Migration Governance Addendum

### Preserved Approved Decisions
- DEC-001 through DEC-005 remain APPROVED and unchanged.
- Chat Mode: one verified task at a time.
- Preserve five authoritative continuity documents.
- Protect existing projects, databases and services.
- New development requires explicit owner authorization.
- ChatGPT provides guidance; independent review may be used.

### Historical Approval Boundary
- Historical Phase 0.0: COMPLETE, 11/11 PASS.
- Original Phase 0.1 formal approval evidence was not
  recorded in the older five documents.
- Later prospective owner approval is preserved as a
  later declaration, not retrospective authorization.
- Phase 0.1 is not marked complete.

### DEV-057 Evidence, Not Production Approval
- DEV-057 is an offline broker integration preparation task.
- Mode: SANDBOX_PREPARATION_ONLY.
- Independent adversarial tests: 146/146 PASS.
- Readiness: OFFLINE_PASS_LIVE_NO_GO.
- Archive integrity and manifest verification: PASS.
- No DEV-057 privileged runtime release is approved.

### Unresolved Security Gates
- F01-F03: critical live broker integration blockers.
- F04-F09: high runtime and SQL security blockers.
- F10-F11: remaining offline assurance limitations.
- Kernel peer authentication, broker-held lock FD,
  trusted executor attestation, timeout accounting,
  journal durability, privilege separation, systemd
  deployment and actual PostgreSQL ACL verification
  require further independent evidence and approval.

### Recovery and Fail-Closed Rules
- No automatic retry or resume after uncertain execution.
- No automatic lock or journal deletion.
- Preserve existing incident and DEV-035 evidence.
- Any recovery requires a separately reviewed plan.
- Do not activate root, live socket, SQL execution,
  PostgreSQL DDL or production infrastructure.

### Authorization Status
- DEV-058: NOT AUTHORIZED.
- New backend development: NOT AUTHORIZED.
- Git staging, commit and push for this migration:
  NOT AUTHORIZED.
- Owner authorization covers append-only editing of the
  five continuity Markdown files, one at a time, with
  independent verification after each file.
- No new binding architecture, operational or business
  decision is made by this migration addendum.

### Next Governance Action
Complete the remaining continuity document updates.
Verify historical-prefix preservation and exact file scope.
Request separate approval before Git operations.
Perform a new-chat recovery test before new development.


## 2026-12-02 — DEV-070 Consolidated MVP Git Checkpoint

- Work method: human operator manually edits/runs commands in VS Code; ChatGPT supplies code, security guidance, and independent review. No OpenCode/AI agent is operating on the owner host.
- DEV-066: isolated customer HTTP request tests; existing production router remains /health plus fallback.
- DEV-067: isolated worker matching rules based on fixture category/location/flags; flags do not certify real eligibility.
- DEV-068: isolated booking discovery checks customer ownership before candidate lookup; nontransactional snapshot freshness remains a risk.
- DEV-069: offline worker job-offer intent with deterministic dedup labels; no actual message dispatch, durable delivery, or notification authorization.
- Owner-run Go 1.26.8 tests on 2026-12-02: full suite PASS (19 packages), race suite PASS (19 packages), go vet PASS, gofmt PASS.
- Seven new Go files were untracked before DEV-070; original branch main HEAD d6c3bd68cd1bc26cda682be1df84f7e32cd46f4b.
- DEV-063 read-only Ubuntu findings: UID 994 qmm-ipc-client / GID 971 qmm-ipc exist; lock directory root:root 0700; IPC directory root:qmm-ipc 0750; lock-file and broker-socket object inaccessible to normal user; no matching broker systemd service found.
- DEV-063 PostgreSQL: 18.6 cluster 18/main online at port 5432, PostGIS 3.6.2 package installed; SELECT-only audit on database postgres returned no names matching qmm|maintenance|marketplace in pg_database or pg_roles. This does not establish all possible role/database aliases, nor extension enablement in a project DB.
- Security F01–F11 remain open for live privileged broker, runtime identity, lock FD, systemd, persistence and PostgreSQL ACL; live services, privileged execution, PostgreSQL DDL and production release: NO-GO.
- Historical approvals, original Phase 0.1 gap, and DEC-001–DEC-005 are preserved unchanged; no retrospective approval is claimed.
- This append-only checkpoint captures offline development only. Verify actual Git commit SHA and GitHub main SHA from terminal results, not from this in-commit text.

### Scope and approvals
- Owner explicitly approved the DEV-070 twelve-file checkpoint: exactly seven previously added Go files and five append-only authoritative documentation files, with one local commit and push to main after checks.
- This is a scope-limited Git/documentation approval, NOT a new binding business decision or production BUILD authorization.
- DEC-001–DEC-005 are not amended; all earlier restrictive decisions and historical approval gaps remain intact as historical evidence.
- Separate review/authorization remains required for PostgreSQL DDL, privileged broker, systemd, live APIs, worker eligibility verification and notification dispatch.
