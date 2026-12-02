# QATAR MAINTENANCE HYBRID MARKETPLACE

## Project Objective
Build a Qatar-first hybrid maintenance marketplace connecting customers with legally eligible individual maintenance workers and maintenance companies.

## Platforms
- Customer Website: Next.js
- Customer Mobile App: Flutter
- Worker Mobile App: Flutter
- Maintenance Company Portal: Next.js
- Admin Dashboard: Web

## Core Services
Plumbing, electrical, painting, mechanical, civil maintenance, welding/iron works, and other approved maintenance categories.

## Core Features
- Instant, hourly, daily, multi-day and fixed-price service booking
- Customer job requests with photos and location
- Quotations and customer approvals
- Multi-worker scheduling and replacement
- Worker and company verification with legal eligibility checks
- Nearby worker matching and category notifications
- Emergency requests, attendance, disputes and ratings
- Cash payments and legally approved PSP options
- English and Arabic customer support; Nepali, Hindi, Bengali and Urdu worker support

## Technical Direction (Proposed)
- Backend: Go modular monolith
- Database: PostgreSQL + PostGIS
- Web: Next.js and TypeScript
- Mobile: Flutter
- Hosting and cloud: Undecided

## Development Rules
1. Work in Chat Mode, one step at a time.
2. Verify each step before continuing.
3. Owner approval is required before starting a new phase.
4. Do not modify other projects, databases or services.
5. Update PROJECT_STATE.md and HANDOFF.md at milestones.
6. Use Git and backups once separately approved.
7. Do not activate legally restricted work or payment flows without required Qatar legal/PSP verification.
8. Never claim tests passed unless actually executed.

## Current Status
Phase 0.0 — COMPLETE. Phase 0.1 — AWAITING OWNER APPROVAL.
No application coding, migrations or deployment has started.



## 2026-11-27 — Verified Technical Progress Addendum

### Purpose
Record current verified technical progress without changing
the original project objective, proposed architecture,
business scope or approved development rules.

### Verified Backend Progress
- Backend foundation implemented through DEV-004E.
- Latest completed milestone: DEV-004E.
- Repository: Nimonsany/qatar-maintenance-marketplace
- Verified Git commit:
  117c1bfed966acabb4b8e1da35314995823c2c83
- Branch: main
- Local and origin/main synchronized at last verification.
- Backend module: qatar-maintenance/backend
- Go version declared in backend/go.mod: 1.26

### Implemented Backend Foundation
- Local GET /health endpoint
- Graceful HTTP server shutdown
- Structured JSON API error responses
- Cryptographically generated request IDs
- Baseline HTTP security headers
- Centralized validated application configuration
- Structured JSON logging with sensitive-key redaction
- Reusable HTTP server and lifecycle components
- Application bootstrap integration
- Occupied-port and SIGTERM integration tests

### DEV-004E Verification Evidence
- Full backend regression tests: PASS.
- Go race detector: PASS.
- go vet: PASS.
- Formatting and Git whitespace checks: PASS.
- Code and Git safety review: PASS.
- Local Git commit: COMPLETE.
- GitHub remote synchronization: VERIFIED.

### Current Development Direction
- DEV-004F: PLAN MODE.
- Proposed topic: Backend Lifecycle Reliability Hardening.
- Proposed focus: active-request shutdown, timeout behavior,
  forced-close fallback and deterministic lifecycle tests.
- DEV-004F BUILD: NOT AUTHORIZED.

### Governance Status
- Phase 0.0: Historical completion verified.
- Existing continuity documents do not record formal
  Phase 0.1 owner approval.
- Phase 0.1 governance reconciliation remains unresolved.
- Later technical progress does not automatically prove
  formal Phase 0.1 approval or completion.
- Preserve DEC-001 through DEC-005 and all historical records.

### Implementation Boundaries
- Existing business features remain project requirements,
  not claims of implemented marketplace functionality.
- Database migrations: Not started.
- Cloud deployment: Not started.
- Payment or PSP activation: Not authorized.
- Qatar legal eligibility and operating model verification:
  Still required before legally restricted operations.
- Hosting and cloud provider: Undecided.

### Current Authorized Work
Documentation-only reconciliation of the five project
Markdown documents, one file at a time.

Not authorized:
- Backend code changes
- Database migrations
- Infrastructure modifications
- Git staging, commit or push
- DEV-004F BUILD

### Change Control
This addendum preserves the original project master record.
Any binding change to architecture, business scope or
approved development rules requires separate owner approval.


## 2026-11-27 — DEV-008 Current Technical Status (Superseding Addendum)

This section is the CURRENT checkpoint. Earlier dated statements about
"DEV-004F PLAN MODE", "no application coding", or previous authorization
were accurate only for their respective historical snapshots.
They are not current operating instructions.

### Verified Milestones and Git Checkpoints
- DEV-004F: HTTP lifecycle reliability hardening — COMPLETE;
  commit a4b222e1aa01d4507c8d524861239c7d75769d8e.
- DEV-005: isolated marketplace domain and booking state machine — COMPLETE;
  commit 4a0be0e8b198f9ec0f495df444c8fff6f588f475.
- DEV-006: application services, repository and trusted-identity contracts — COMPLETE;
  commit 9b13814667e29009aed1150bcb5b1d3f4ad9b740.
- DEV-007: isolated, unregistered HTTP API adapter and contract tests — COMPLETE;
  commit db8f2e16773c8f5bb3b3efbf49adcb3393548778.
- At the DEV-007 checkpoint: local main and GitHub origin/main SHAs matched;
  working tree was clean; backend regression, race tests, vet and formatting PASS.
- Backend module declares Go 1.26.

### Current Operational Boundaries
- Implemented API adapter is NOT registered in the application router.
- No live public marketplace booking or quotation endpoints are activated.
- No production authentication, verified worker eligibility, database
  migrations, PSP/payment activation, cloud deployment or infrastructure work.
- PostgreSQL/PostGIS and technology proposals are not approved solely
  because these Go foundations were implemented.
- Phase 0.0 historical completion: verified; Phase 0.1 formal approval
  evidence remains absent from the five original continuity records.
  Phase 0.1 governance reconciliation: UNRESOLVED.
- DEC-001 through DEC-005 remain unchanged and approved.

### Current Authorization
- DEV-008 documentation-only reconciliation of the five named Markdown
  continuity files is approved; preserve all historical sections.
- No backend code modifications or unrelated file modifications.
- Git stage, commit and GitHub push require separate explicit authorization.
- No new runtime feature or DEV-009 BUILD authorization is implied.


## 2026-12-02 — DEV-012 Continuity Reconciliation (CURRENT)

This latest section supersedes older 'current' snapshots operationally while preserving every earlier paragraph as historical evidence.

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

## 2026-12-02 — DEV-057 Conversation Migration Addendum

### Purpose
Preserve project continuity before starting a new ChatGPT
conversation. This addendum does not amend the original
project objective, business scope, technology proposals,
or approved decisions DEC-001 through DEC-005.

### Latest Evidence-Based Milestone
- Latest owner-reported completed task: DEV-057.
- Scope: Offline broker-to-provisioning integration contract.
- Mode: SANDBOX_PREPARATION_ONLY.
- Independent offline adversarial tests: 146/146 PASS,
  according to owner-provided local terminal output.
- Artifact manifest integrity and archive SHA256: PASS,
  according to owner-provided verification output.
- Readiness: OFFLINE_PASS_LIVE_NO_GO.
- Production, privileged runtime and PostgreSQL DDL: NO-GO.

### Repository and Artifact Separation
- Private repository: Nimonsany/qatar-maintenance-marketplace.
- Branch: main.
- Last observed local HEAD:
  817a4ea1f0dbbd0ceb820393129cfd3dfe77b0ea.
- At the last Git check, the working tree was clean and
  local main matched local origin/main tracking reference.
- A fresh direct GitHub server HEAD verification was not
  performed during this migration review.
- DEV-057 artifact is stored separately under ~/Downloads.
- DEV-057 is not represented as a Git-committed milestone.

### Preserved Security Boundaries
- All DEV-057 runtime and release switches remain disabled.
- No permission for root broker, socket, lock, journal,
  systemd activation, PostgreSQL DDL or production launch.
- Real kernel authentication, executor attestation,
  broker lock lifetime and crash durability remain unverified.
- Qatar legal eligibility and payment operating permissions
  remain subject to separate verification and approval.

### Historical Evidence Limitation
Previous documentation contains the DEV-012 checkpoint.
The local Git baseline includes later foundation work.
Additional offline DEV artifacts were inventoried, but
not every intermediate milestone was individually audited.
Do not infer missing approvals or test results.

### Conversation Continuity Rule
Before beginning any new development task:
1. Read all five authoritative continuity documents.
2. Read the newest dated checkpoint as the active status.
3. Verify the relevant Git and artifact evidence.
4. Confirm unresolved security findings and release gates.
5. Complete the new-chat recovery test.
6. Obtain separate explicit authorization for further work.

This addendum creates no new BUILD approval.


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

### Project-scope interpretation
- Customer booking, worker matching, discovery and notification intent are progressively modeled as isolated non-production components.
- No live customer service request, real worker matching or outbound notification is enabled. Qatar legal eligibility, trusted identity and payment policy remain unresolved.
- Next recommended activity: DEV-071 offer-lifecycle and freshness/revalidation design plus isolated tests, subject to its own scope; no live activation.
