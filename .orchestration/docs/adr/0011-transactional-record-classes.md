# ADR-0011: Transactional record classes on SQLite ports — implemented sequence, proposed

<!-- All ten FSA-RD-001 §10 fields explicit. PROPOSED: implementation landed
     Tasks 40-47 ahead of ADR-0010 acceptance; gaps in §7 are acceptance inputs.
     Test results: ./mvnw -B verify 325 tests green at time of writing (§9). -->

- **Decision ID:** ADR-0011
- **Status:** Proposed (implementation exists; acceptance blocked on §10 inputs + §7 gap remediation plan)
- **Date:** 2026-12-17
- **Deciders:** ARCHITECT inventory + REVIEWER gap analysis; user approval required to Accept

## 1. Decision ID

ADR-0011 — Persistence of transactional record classes (Outbox, Tenant/Binding, Session, Policy, Enrolment, Incident, ScanJob, Audit) behind domain ports with SQLite appliance-local implementations.

## 2. Problem being solved

ADR-0010 decided events-first with transactional classes to follow here. In-memory stubs violated their own contracts across restart: outbox queue lost (breaks SOC replication), tenant bindings (the server-derived tenantId source) lost, sessions forced global logout, audit trails lost (D3/D6), report/incident/outbox/scan id counters restarted. Each class needed durability + atomicity + unique-key semantics without redesigning service-visible behavior mid-flight.

## 3. Available alternatives

Per class: (a) keep in-memory (rejected: restart loss), (b) SQLite behind new domain port (selected, ADR-0010 locus), (c) PostgreSQL/OpenSearch directly (deferred to ADR-0010 central loci), (d) one shared generic store vs per-class ports (per-class ports selected — keying/ordering semantics differ per class). For audit specifically: shared single trail table (rejected for now: AuditRecord has no source-service field; per-service namespaced tables preserve exact auditTrail() semantics with a documented future UNION consolidation path).

## 4. Selected approach (as implemented, Tasks 40–47)

Nine ports, each with InMemory stub (tests) + Sqlite impl (WAL, busy_timeout=5000, synchronous=FULL, synchronized single connection, SQLException→IllegalStateException, idempotent close):
- **OutboxStore** (Task 40): seq-ordered, UNIQUE(tenant,event), message counter seeded from countAll.
- **TenantStore** (41): tenants + appliance_bindings upsert PKs, atomic deleteBinding, rowid order.
- **SessionStore** (42): digest-keyed (SHA-256 only, Task-35 invariant; raw token proven absent from DB file by scan test).
- **PolicyStore** (43): composite PK(tenant,policy,version) + singleton rollback pointer; deployed = DEPLOYED state scan — mirrors real service semantics (id-keyed, global deployed/rollback), no same-id versioning redesign.
- **EnrolmentStore** (44): endpoint_id PK global (per-tenant keying gap documented, not redesigned), tenant_id indexed column.
- **IncidentStore** (45): incident_id PK global (gap documented); constituents/reasons in child tables replaced in ONE transaction per save (only multi-statement txn in persistence layer); inc-N seeded from countAll.
- **ScanJobStore** (46): job_id PK global + global first-match idempotency (cross-tenant conflict preserved); scan-N seeded from countAll; poll durably saves RUNNING before runner.
- **AuditStore** (47): append-only port (append/findAll/count; no update/delete exists), namespaced audit_<namespace> tables (allowlisted, quoted) so one file hosts disjoint per-service trails; 8 services migrated (Policy, Enrolment, Incident, Tenant, Report, Outbox, ExposureScan, SignedPolicyPull); ReportService ids seeded from audit count.
Remaining volatile by design: ThreatIntelService cache (cache-aside, never truth). Unpersisted record classes: quarantine (exception-only today, raw lines lost), assets/identities (strings only), transient DTOs by design.

## 5. Technical justification

Per-class ports preserved every service's observable semantics (signatures, messages, audit strings, keying) while moving durability behind the seam — proven by 325 green tests incl. per-class restart tests (queue flush, binding enforcement, session validate, policy rollback, enrolment heartbeat, incident constituents, scan dedup, audit trail equality across reopen). SQLite locally gives DB-enforced uniqueness where the port needs it (outbox, events) and single-file restore shape; in-memory impls remain the contract-test oracle per ADR-0010.

## 6. Applicable standards

FSA §7 guidance; RULES A8 (one SoR per class — see §7 fragmentation caveat), D1/D2/D3 (partially — §7), D4 (NOT met — §7), D5 (port-level only — §7), D6 (NOT met — §7), S1/S2/S8 (NOT met at rest — §7), DOM-4/DOM-5.

## 7. Risks and limitations (REVIEWER-verified, acceptance inputs)

- **High — audit append-only is port-level only.** No DB triggers, hash-chain, or read verification; anyone with file access can UPDATE/DELETE/fabricate. Namespace `-`/`_` collision possible; default-namespace ctor can intermix trails if miswired (documented unsafe for sharing).
- **High — action+audit never share a DB transaction (D3).** Pattern is committed save-then-append across stores/connections; crash between = durable mutation, lost audit. No unit-of-work across ports.
- **Critical — event save + outbox enqueue not unified and not called from ingestion (ADR-0010 §4 required one transaction).** IngestionPipelineService never enqueues; manual save→enqueue spans two stores. Crash between = event stored, no queue record. Must fix before any SOC replication claim.
- **High — policy deploy/rollback non-atomic + no DB-level single-DEPLOYED invariant** (partial-unique index absent; findDeployed LIMIT 1 can hide a second DEPLOYED).
- **High — countAll-seeded IDs** (inc-/outbox-/scan-) assume never-delete/contiguous; direct store inserts with arbitrary ids, older-backup restore, or concurrent instances → collision (incident/scan silently upsert-overwrite another tenant's row; outbox throws). Service counters are also unsynchronized read-modify-write. report-N seeded from audit count (unique single-instance; gaps after denied audits).
- **High — no encryption at rest (S8)** in any store (events IPs, outbox payloads, credential_refs, audit details all plaintext incl. WAL sidecars). **No backup/restore exists (D6)** — main-file-only copy can miss uncheckpointed WAL data.
- **High — no schema versioning (D4).** CREATE TABLE IF NOT EXISTS only; no user_version/migrations/rollback. Future DDL changes silently no-op on existing DBs. ADR-0010's "versioned schema v1 + tested rollback" not implemented.
- **Driver pin:** sqlite-jdbc 3.47.1.0 vs ADR-0010's ≥3.51.3-class WAL-fix floor — upgrade/re-verify owed.
- **Keying gaps (High):** Policy addressing/deployed/rollback global despite composite PK (one tenant's deploy supersedes another's); Incident/Enrolment/ScanJob tenant is a mutable plain column on a global PK (store-level upsert can overwrite tenant_id; transitions unscoped by id); Session/Binding upserts can reassign tenant at store level. No FKs between stores (incident constituents→events, bindings→tenants, outbox→events unchecked).
- **Audit fragmentation (A8):** per-service disjoint trails, no cross-service query, trail reads tenant-unscoped within a namespace.
- **Wiring:** Main still wires only events to a temp SQLite file; other eight Sqlite stores are test-only instantiations. Production single-file wiring + config selection not built.

## 8. Verification procedure

Per-class contract + restart suites (in-memory oracle + SQLite temp-file): round-trip fidelity, upsert-replace, fail-closed blanks, tenant isolation, close/reopen persistence, service-level restart behavior, counter continuation. Remediation verification owed before Accept: kill-9 subprocess durability per store, crash-window tests for deploy/enqueue, backup→restore drill (D6), migration drill old→new schema + rollback (D4).

## 9. Test results

`./mvnw -B verify` BUILD SUCCESS — Tests run: 325, Failures: 0, Spotless clean (JDK 21, 2026-12-17). NOT RUN: kill-9/corruption/power-loss drills, backup/restore, RL06/RL07 lab.

## 10. Approval status

**Proposed.** Acceptance requires: remediation plan or explicit risk acceptance for §7 items (prioritize event+outbox unification, schema versioning, backup/restore, encryption mechanism, driver pin upgrade, per-tenant keying decisions), plus ADR-0010 §10 user inputs (sizing/residency/cadence/pilot). Flip triggers: any §7 Critical/High item invalidated by RL07 evidence reopens this ADR by supersession.
