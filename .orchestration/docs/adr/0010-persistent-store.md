# ADR-0010: Persistent store — hybrid SQLite-local / PostgreSQL-central, OpenSearch derived — proposed

<!-- All ten FSA-RD-001 §10 fields explicit. PROPOSED-conditional (two loci,
     ADR-0009 (d)+(a)): no store exists yet; events-first scope, transactional
     classes follow in ADR-0011. Test results NOT RUN (§9). -->

- **Decision ID:** ADR-0010
- **Status:** Proposed (conditional — acceptance blocked on user sizing/residency/cadence inputs §10)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT + REVIEWER + DEVELOPER/QA analyses; user approval required to Accept

## 1. Decision ID

ADR-0010 — Persistent store for NormalizedEvent (first class) and record-class persistence sequence.

## 2. Problem being solved

All services are in-memory stubs: normalized events (the highest-volume class)
have no durable store, dedupe is count-delta-based in the pipeline (racy,
tenant-blind), the outbox loses queued records on restart (violating its own
ack contract), and retention (365d target, 90d searchable) has no mechanism.
ADR-0009 fixes topology (appliance-local SoR until replicated; central tenant-scoped
store) but not the engine(s).

## 3. Available alternatives

(a) OpenSearch primary everywhere · (b) embedded SQLite (JDBC) appliance-local ·
(c) external PostgreSQL central · (d) append-only JSONL + in-memory indexes.
Per-locus assessment (licence-register + evaluations): OpenSearch Apache-2.0 clean
but heavy second server on appliance + no transactions/unique dedupe beyond
create-only docs; SQLite public-domain core + Apache JDBC driver (verify shipped
jar notices/native arch at pin; pin ≥3.51.3-class fixes for WAL bugs), DB-enforced
tenant-prefixed UNIQUE, single-file backup; PostgreSQL permissive (server +
BSD-2 pgjdbc; avoid Liquibase FSL-1.1 — Flyway core Apache-2.0 at pin), RLS
strongest central isolation, heaviest local footprint; JSONL zero-dep but no
store-side dedupe/isolation/query — archive/spool only.

## 4. Selected approach (Proposed-conditional, two loci)

- **Appliance-local primary: embedded SQLite (WAL)** for NormalizedEvent SoR —
  durable ack-before-discard, atomic dedupe `UNIQUE(tenantId,sourceType,sensorId,
  vendorEventId)` with NULLs coalesced/rejected per port contract, insertion-seq
  ordering, single-file tested backup/restore. Outbox persistence pulled forward
  into the same migration (event+outbox in one transaction; restart must not lose queue).
- **Central primary: PostgreSQL** as transactional SoR (NormalizedEvent replica +
  policy/audit/enrolment/incident classes path), RLS + server-scoped queries
  (FORCE RLS, ops never as owner), tenantId partition key for later (b) move.
- **OpenSearch: derived, rebuildable search projection only** (per-tenant index +
  mandatory tenant term filter, deterministic dedupe-derived doc ids, create-only
  semantics) — adopted only if RL07 volume/query evidence demands analyst search;
  never sole SoR for transactional classes (no multi-record txns, weak delete proof).
- **JSONL: archive/export/spool format only** (per-tenant segments, SHA-256
  manifest) for the 90d→365d archival tier and offboarding export.
- Scope discipline: events first; transactional classes (Policy/Enrolment/Session/
  Incident/Audit/ScanJob/Tenant) are ADR-0011 on the same engines (SQLite locally
  presumptive). Sessions may stay volatile **only** by explicit ADR rationale
  (restart = global logout) until ADR-0011. Overload policy (ADR-0004 proposal)
  must be Accepted before implementation; storage-full = declared degraded mode.
- Port-first sequence: extract `EventRepository` interface with `SaveOutcome`
  (stored/duplicate-existing, replaces count-delta — contract debt), ingestion-seq
  ordering, TenantScope fail-closed; SQLite impl + versioned schema v1 (D4 + tested
  rollback); shadow dual-write reconciled count/hash-for-count; cutover; then central.

Schema sketch (contract level): 20 NormalizedEvent fields all persisted; indexed:
tenantId (PK prefix), dedupe id, disposition, flowId, assetRef, indicatorRef,
5-tuple, times (rollover on ingested), rule/policy ids; nullable fields omitted
never empty-string terms; unknown disposition on read → quarantine path, never coerced.

## 5. Technical justification

Only hybrid satisfies all fixed constraints simultaneously: offline SMB
plug-and-play (no second server process on appliance; SQLite in-JVM like Jackson
today), DB-enforced tenant-prefixed dedupe (JSONL/OpenSearch-across-appliances
cannot), transactional audit/policy/outbox atomicity (OpenSearch cannot),
central concurrency + RLS (SQLite single-writer file cannot serve SOC fan-in),
and licence-clean pieces (SQLite public domain + JDBC Apache-2.0 verify-at-pin;
PostgreSQL License permissive; OpenSearch Apache-2.0). Footprint claims remain
RL07-measured (RL03 envelope unfrozen) — triggers below govern flips.

## 6. Applicable standards

FSA §7 guidance (no certification); RULES A8 (one SoR per class), D1/D2/D4/D5/D6,
S1/S2/S4/S8 (encryption keys per-purpose, cadence [U]), DOM-4/DOM-5.

## 7. Risks and limitations

SQLite single-writer ceiling + WAL checkpoint starvation under long readers;
Postgres microsecond instant truncation (contract suite must pin TEXT vs timestamptz
decision — recommend TEXT ISO-8601 preserving nanos, verified by fidelity case);
OpenSearch refresh/read-your-write + dedupe raciness if promoted beyond projection;
JSONL torn-tail durability is own-code burden (why spool-only); retention legal
basis/residency TBD; backup cadence/RPO/RTO [U]; migration-tool licences at pin
(Liquibase FSL trap — avoid); native-lib SBOM for SQLite JDBC per arch.

## 8. Verification procedure

Contract suite against every impl (abstract suite, in-memory = oracle): dedupe
first-wins equal-by-value (assertSame→assertEquals replacements per C9), key-component
separation, reject-blank-unchanged, fail-closed reads, isolation+copy semantics,
20-field round-trip fidelity (nanos, "007" assetRef, 0-vs-null ports, null disposition
never coerced), concurrent dedupe race, read-your-write, store-failure surfacing,
restart persistence, kill-9/corruption behavior per engine, report/correlation over port.
RL07: eps/query/backup/restore/power-cut evidence vs frozen THRs (G0 gate).

## 9. Test results

**None. NOT RUN.** No store implemented; estimates nowhere claimed. Runnable now:
`./mvnw -B verify` (257 stub tests, in-memory only).

## 10. Approval status

**Proposed.** Acceptance blocked on user inputs: SMB-appliance vs enterprise-central
profile confirmation (both decided segments — confirm hybrid), eps/retention sizing,
residency/retention legal basis, backup cadence/RPO, per-tenant key/index triggers,
pilot tenant count. Flip triggers recorded: appliance eps miss → OpenSearch-local
revisit; central cost/ops → Postgres already primary there; Wazuh-indexer-as-SoR
selection withdraws central OpenSearch; licence/SBOM gate failure → fallback per locus.
First code task after acceptance: port extraction + SaveOutcome + SQLite impl.
