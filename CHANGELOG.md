# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versioning follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Task 50 SRS traceability completion (branch `docs/task-50-rtm-srs-trace`,
  docs only): `.orchestration/docs/requirements-traceability-matrix.md` now
  contains per-requirement rows for SRS-F-001…019 and SRS-NFR-001…010 linking
  PRD, decision/ADR, implementation, verification procedure and DOM-8 evidence
  status. Updated
  guidelines-readiness §5/§11 and TODO Task 50. Statuses remain Draft/Proposed
  pending user approval; no lab or vendor-live claim is made. Verified:
  `python scripts/validate.py` exit 0 (7 pre-existing warnings, 0 errors), RTM
  ID coverage check (all SRS/PRD IDs present), `git diff --check` clean.
- Task 50 foundation baseline drafts (branch `docs/task-50-foundation-baseline`,
  docs only): `.orchestration/docs/prd.md` (PRD-001…019 from confirmed sources,
  modules, boundaries, open decisions), `srs.md` (SRS-F-001…019, NFR-001…010,
  interfaces, verification), `system-threat-model.md` (baseline boundaries
  TM-01…18, FMEA FM-01…10, residual risks, all NOT ACCEPTED/NOT RUN for lab),
  `implementation-roadmap.md` (stages 0–7 + release, dependency map, gates; no
  invented dates), and an expanded `requirements-traceability-matrix.md`.
  Updated guidelines-readiness §5/§8/§11/§12, risk R-12/R-13, README, docs
  index, TODO Task 50 and decision log. Recorded remote CI race evidence
  (PR #1 run 50957317345 and merged main push run 50957642909, both `verify`
  success incl. `go test -race ./...`). `scripts/validate.py` now requires the
  four Task 50 docs. All drafts are Draft/Proposed pending user approval; no
  product capability is claimed and no new §26 decision is locked. Verified:
  `python scripts/validate.py` exit 0 (7 pre-existing warnings, 0 errors) —
  docs-only, no Go code changed.
- Guidelines v1.0 framework readiness + skills (branch
  `docs/guidelines-framework-readiness`, docs/framework only — no Go/product
  code changed): adopted the 38-page Project Initialization Package v1.0
  (`guidelines/FRESHSTART AEGIS.pdf`) with a text reading copy at
  `docs/guidelines-v1-project-initialization.md`. Added
  `.orchestration/docs/guidelines-readiness.md` (understanding, confirmed
  requirements, unresolved §26 decisions, assumptions, §24 foundation gap
  table, dependency map, risks, next objective, skill routing). Installed six
  project-authored skills under `.orchestration/skills/` (`requirements-gate`,
  `adr-authoring`, `threat-model-fmea`, `go-core-dev`,
  `verification-evidence`, `release-licensing`), registered in
  `skills-registry.md`, hash-pinned in `skills-lock.json`, and wired
  `opencode.json` `skills` to `./.orchestration/skills`. Added seed
  `risk-register.md`, `requirements-traceability-matrix.md`, plus
  `test-evidence-template.md`, `prd-template.md`, `srs-template.md`. Added
  `RULES.md` DOM-8 (evidence status labels) and DOM-9 (no invented accepted
  decisions); upgraded ADR template/index to the 13 Guidelines §2.3 fields;
  updated AGENTS.md, all six personas, engineering-standards, docs index,
  Cursor rule, PR template, README and TODO (Task 50 queue; stale "stack not
  locked" and M0-pin items corrected; Core stack = Go per ADR-0012, candidate
  components remain unselected). `scripts/validate.py` now verifies skill
  registry/lock/hash/frontmatter integrity and OpenCode discovery wiring
  (negative test in temp copy: exit 1 with 2 expected errors). Verified:
  `python scripts/validate.py` exit 0, 7 pre-existing placeholder warnings,
  0 errors; all six lock SHA-256 hashes match `SKILL.md` (local, 2026-12-22).
  NOT RUN: hardware/lab/remote CI race evidence (unchanged); foundation
  artifacts PRD/SRS/threat model/full RTM/roadmap remain Task 50 pending user
  approval.
- Go M4 parity gate and Java retirement (branch `feat/go-m4-parity-gate`):
  `.orchestration/docs/go-parity-inventory.md` maps all 325 Java baseline
  `@Test` methods across 42 classes (tag `archive/java-phase3`, `993ab2a`) to
  existing Go tests — 0 unmapped, 0 dropped (`C9`), 65 additive Go-only tests,
  and documented structural adaptations (null→zero value, typed errors,
  defensive copies, value-slice nil-event case). Golden-path parity
  re-verified: report SHA-256 prefix `72d81724dd0e` in service tests and the
  `cmd/aegis-core` demo (`report events=2 sha256=72d81724dd0e`). Docs
  (ARCHITECTURE source tree, README, stack-annex, docs index,
  go-migration-plan, ADR-0012 §9, TODO) updated to Go-only. Verified locally
  on Windows/amd64 after Java removal (Go 1.27.5, `GOFLAGS=-mod=readonly`):
  `gofmt -l .` empty, `go vet ./...` exit 0, `go test -count=1 ./...` pass
  (389 top-level tests, 0 failures: cmd/aegis-core 2, application 243,
  adapters 41, persistence 83, stubs 20), `golangci-lint run` `0 issues.`,
  `govulncheck ./...` no vulnerabilities, CycloneDX 1.6 SBOM 10 components,
  `CGO_ENABLED=0 go build -trimpath` binary runs exit 0 without a JVM,
  `scripts/validate.py` OK. NOT RUN locally: `go test -race ./...` (no
  gcc/cgo; CI-only) — CI has not yet executed remotely.
- Go M3 persistence, adapters, and demo binary (branch
  `feat/go-m3-persistence-adapters`): SQLite stores behind ports for outbox,
  tenant/appliance binding, digest-keyed session, policy (with partial unique
  index enforcing one `DEPLOYED` row), enrolment, incident (transactional
  child-table replace), scan job, and namespaced append-only audit (DB
  `BEFORE UPDATE`/`BEFORE DELETE` abort triggers); matching in-memory oracle
  stubs; shared schema migrations (`schema_migrations`, contiguous per
  component, newer-version refusal); `OutboxService` with retries/DEAD letter
  and unified event+outbox transaction (`EventOutboxWriter`,
  `SQLiteEventOutboxWriter`, `EnqueueAndStore`); `SignedPolicyPullService`
  (signature verification, quarantine on tamper/downgrade/tenant mismatch);
  `HTTPTransport` (5s connect / 10s request, non-2xx/≥400 error, URI joining)
  plus MISP and OpenSearch fixture adapters with loopback integration tests;
  `VACUUM INTO` consistent SQLite backup helper; `cmd/aegis-core` composition
  demo over one temporary SQLite file (events, incidents, distinct `incident`
  and `report` audit namespaces) printing redacted INFO lines including
  `disposition=INCIDENT`, `state=CLOSED`, and report SHA-256 prefix
  `72d81724dd0e`. ADR-0011 §7 remediation decisions and residual risks are
  recorded in ADR-0011 §11. Verified locally on Windows/amd64 (Go 1.27.5,
  `GOFLAGS=-mod=readonly`): `gofmt -l .` empty, `go vet ./...` exit 0,
  `go test -count=1 ./...` pass (389 top-level tests, 0 failures:
  cmd/aegis-core 2, application 243, adapters 41, persistence 83, stubs 20),
  `golangci-lint run` `0 issues.`, `govulncheck ./...` no vulnerabilities,
  `CGO_ENABLED=0 go build -trimpath` binary runs without a JVM exit 0,
  `scripts/validate.py` OK; `go test -race` remains CI-only (not run locally;
  CI not yet executed remotely). NOT RUN: kill-9/corruption/power-loss,
  backup/restore offline, migration rollback drills; encryption at rest and
  per-tenant keying remain open acceptance inputs.
- Go M2 control services (branch `feat/go-m2-control-services`): framework-free
  domain records/enums/ports and typed errors (`ValidationError`,
  `StateError`, `QuarantineError`) for policy lifecycle, threat intel,
  sessions, incidents, reports, tenants/appliance bindings, enrolment,
  exposure scans, media verification, log redaction, workflow simulation,
  placement config validation, and health evaluation. Services port Java
  authorization gates, audit order/details, tenant scoping, deterministic
  report SHA-256, SHA-256 session token digests with rotation/absolute expiry,
  SHA-256 + RSA media verification with downgrade rejection, and canary log
  redaction. Stub infrastructure includes deny-by-default identity,
  scripted threat-intel/scan fakes, and mutex-guarded in-memory stores
  preserving insertion order with defensive copies. Ported tests cover every
  M2 service plus incident/report golden path (report SHA-256 prefix
  `72d81724dd0e`). Verified locally on Windows/amd64 (Go 1.27.5,
  `GOFLAGS=-mod=readonly`): `gofmt -l .` empty, `go vet ./...` exit 0,
  `go test -count=1 ./...` pass (265 top-level tests, 0 failures),
  `golangci-lint run` `0 issues.`, `govulncheck ./...` no vulnerabilities,
  `go build ./...` exit 0, `scripts/validate.py` OK; `go test -race` remains
  CI-only (not run locally; CI not yet executed remotely).
- Go M1 event slice (branch `feat/go-m1-event-slice`): framework-free domain
  event types/ports with typed `QuarantineError` (`NormalizedEvent`,
  `VendorEvent`, `Disposition`, `SaveOutcome`, `IngestionStats`,
  `CorrelationGroup`, `PromotionResult`, `EventRepository`); Suricata EVE,
  Zeek conn, and Wazuh alert parsers with Java-parity coercion/quarantine
  rules; `NormalizationService` (UUIDv3 IDs, verdict mapping); in-memory and
  SQLite event repositories (tenant-scoped first-wins dedupe, WAL +
  `synchronous=FULL` + `busy_timeout`, UTC `RFC3339Nano` timestamps preserving
  nanos); `IngestionPipelineService`; `CorrelationService` (COR-1…COR-4
  union-find with tenant partition); `PromotionService` (corroborated
  prevented / indicator-detection promotion and disposition precedence).
  Ported tests for every item plus golden-path core (blocked Suricata EVE +
  Zeek conn → COR-2 → INCIDENT `CORROBORATED_PREVENTED`) and golden-path
  tenant isolation. Verified locally on Windows/amd64 (Go 1.27.5,
  `GOFLAGS=-mod=readonly`): `gofmt -l .` empty, `go vet ./...` exit 0,
  `go test -count=1 ./...` pass (108 top-level tests, 0 failures),
  `golangci-lint run` `0 issues.`, `govulncheck ./...` no vulnerabilities,
  `go build ./...` exit 0, `scripts/validate.py` OK; `go test -race` remains
  CI-only (not run locally; CI not yet executed remotely).
- Go M0 scaffold (branch `feat/go-m0-scaffold`): module `aegis-core` pinned to
  Go 1.27.5 (`go.mod` + `go.sum`), `cmd/aegis-core` placeholder entrypoint,
  `internal/{domain,application,infrastructure/{adapters,persistence,stubs}}`
  layout, modernc.org/sqlite v1.64.0 WAL smoke test, `.golangci.yml` (v2),
  `.github/workflows/ci.yml` (gofmt/vet/lint/race-test/govulncheck/SBOM/static
  build/validator). Tag `archive/java-phase3` at `993ab2a` freezes the Java
  reference. Verified locally on Windows/amd64: gofmt, go vet, `go test`,
  golangci-lint, govulncheck, CycloneDX SBOM, CGO-free static build,
  `scripts/validate.py`; `go test -race` is CI-only (no gcc locally).
- Go stack decision packet (Task 49, branch `docs/adr-0012-go-stack`):
  ADR-0012 Proposed (ten FSA §10 fields) — **Go primary for Aegis Core**,
  supersedes ADR-0008 on acceptance per user direction 2026-12-19; same
  repository, control-plane only (ADR-0002 boundary), static CGO-free signed
  offline binary + systemd, tests-as-spec against the 325-test Java baseline,
  cleanup of ADR-0011 §7 gaps in Go rather than porting them. Reference-stack
  items (ClickHouse, NATS JetStream, OCSF, Next.js, OpenTelemetry, Docker)
  explicitly **not** adopted — separate ADRs required.
- `docs/go-migration-plan.md`: target Go layout mapping, slices M0–M4 with
  exit gates, Java freeze tag `archive/java-phase3`, Java retirement at M4,
  rollback note. Plan only — no Go code written, Go commands NOT RUN (Go
  toolchain not installed on current workstation).

- FreshStart Aegis control-plane adoption (Task 1 bootstrap, branch
  `docs/fsa-bootstrap-task1`): filled the universal-dev orchestration
  template from FSA-RD-001 v1.0 — `AGENTS.md`, `.orchestration/README.md`,
  `ARCHITECTURE.md` (two-plane model, Locked/Candidate/Unknown-TODO tags),
  RULES §0 DOM-1…DOM-7, `docs/stack-annex.md` (stack NOT locked), live
  `TODO.md` mapping Research Lines 02–08, project root `README.md`.
- `docs/FSA-RD-001.md`: FreshStart Aegis product research baseline
  (Research Line 01), preserved verbatim from the project owner.
- ADR-0001 (Proposed): validator narrowly allows this project's identity
  and candidate-stack names; all other prior-project tokens remain forbidden.
- ADR-0002 (Proposed, Task 2 / RL02 paper packet): inline forwarding and
  Suricata inline-mode alternatives compared; L2 bridge + AF_PACKET proposed
  as the RL07 evaluation baseline only (conditional, unvalidated, no numeric
  performance claims); failure-semantics + health vocabulary defined;
  V1–V9 lab verification procedures specified as NOT RUN. No fail-mode
  default, hardware, or threshold selected (RL03 + user inputs + RL07 lab).

### Removed

- Java 21 / Maven Phase-3 skeleton retired at M4 in one commit: `pom.xml`,
  `mvnw`, `mvnw.cmd`, `.mvn/`, `src/main/java`, `src/test/java` (plus local
  untracked `dependency-reduced-pom.xml`/`target/`). The baseline remains
  readable at git tag `archive/java-phase3` (`993ab2a`); no Java/JVM/Maven is
  required to build, test, or run Aegis Core.

### Changed

- Docs record M4 evidence: `TODO.md` M4 ticked and decision log updated,
  `go-migration-plan.md` M4 ticked with retirement/evidence and rollback
  note, `ARCHITECTURE.md` source tree Go-only (Java only at the tag),
  `README.md` and `stack-annex.md` Go-only (legacy Java commands removed),
  `docs/README.md` index adds `go-parity-inventory.md`, ADR-0012 §9 records
  Go M0–M4 results and the pending remote CI race gate. `.gitignore` drops the
  unused Java/JVM section.
- Docs record M3 evidence: `TODO.md` M3 ticked, `go-migration-plan.md` M3
  checkboxes ticked with evidence, `stack-annex.md` status updated to M0–M3,
  and ADR-0011 §11 added with the Go remediation decisions (schema
  migrations, unified event+outbox transaction, single-DEPLOYED index,
  `VACUUM INTO` backup, audit triggers, wiring) and residual risks (per-tenant
  keying deferred, no application encryption, no action+audit unit-of-work,
  no ingestion auto-enqueue, countAll id/audit hash-chain/FK residuals,
  offline drills NOT RUN).
- Stack docs record M0 evidence: `stack-annex.md` Go commands now verified
  (with `go test -race` marked CI-only), `AGENTS.md`/`README.md` note Go as
  the accepted Core stack with M0 landed, TODO M0 ticked + decision log.
- ADR-0012 **Accepted (paper decision, 2026-12-19 — user “go”)**; supersedes
  ADR-0008; Go migration queue (M0–M4) unblocked in TODO.
- Stack docs moved to the Go target per ADR-0012: `ARCHITECTURE.md`
  (stack paragraph, legacy/target source tree, ADR table), `docs/stack-annex.md`
  (Go target commands marked NOT RUN + frozen Java 21 legacy commands),
  `docs/README.md`, `README.md` (status/quick start, test count corrected
  228 → 325), ADR-0008 supersession note + ADR index, and `TODO.md` Task 49 +
  M0–M4 migration queue + decision log. Doc-level only — no behavior change.
- `scripts/validate.py`: removed `freshstart`/`wazuh`/`opensearch` from the
  core-hygiene `FORBIDDEN` list per ADR-0001 (negative test retained).
- ADR-0002 status: Proposed → **Accepted (paper decision)** by user
  approval (2026-12-15). Unvalidated until RL07; inputs deferred to RL03/04/07.
- ADR-0003 (Proposed, provisional) + RL03 hardware requirements (Task 3):
  candidate classes, sizing worksheet, threshold register, FMEA sketch,
  B/R reliability test plan. No SKU/threshold/fail-mode default selected;
  selection provisional pending user HW + RL07 bench. NOT RUN.
- ADR-0004 (Proposed) + RL04 security-intelligence packet (Task 4):
  candidate placement, NormalizedEvent schema v0.1 (ECS-aligned),
  deterministic correlation, cache-aside TI via policy lifecycle, stub
  enrolment contracts, proposed overload policy, Phase-3 stub plan and
  C1–C8/L1–L7 verification tables. No vendor selected; live auth RL05. NOT RUN.
- ADR-0005 (Proposed) + RL05 product-security packet (Task 5): conditional
  hybrid auth + Core identity SoR, per-boundary STRIDE/FMEA status, encryption
  + signed-update designs, tenancy design input, compliance register,
  licence/SBOM gates (all candidates UNVERIFIED), ST/LT verification plan.
  ⚠ Licence conflict flagged: FSA proprietary Core vs unfilled MIT LICENSE
  template — legal reconciliation blocked on owner. NOT RUN.
- Initial Product Security Decisions recorded (2026-12-15): both SMB+enterprise
  segments, local + Entra ID/Google Workspace SSO, offline local auth mandatory,
  proprietary licence intent (holder name TBD), 365-day retention target,
  exception authority + breakglass custody. ADR-0005 remains Proposed.
- ADR-0006 (Proposed) + RL06 installation packet (Task 6): S0–S11 plug-and-play
  workflow (signed offline media primary, SZTP optional-future only), ordered
  orchestration + partial-failure states, factory-reset proposal, stub build
  plan, P3/HW-01…10 verification tables. Completion needs user HW install logs.
  NOT RUN.
- ADR-0007 (Proposed report shell) + RL07 master validation plan (Task 7):
  69 IDs consolidated into alias groups + Stages 0–10/G0–G9, threshold-freeze
  protocol, evidence manifest/integrity rules, §8 #1–12 traceability with gaps
  (#7/#10 carried open), reopen rules, minimal first lab session. All NOT RUN.
- ADR-0008 (Proposed, conditional): Aegis Core stack — Go primary (static
  signed Linux bundle), Rust flip trigger on proven team depth, Python/JVM
  only on proven assets, C++ excluded for Core. No commands locked until
  user answers team-skill/asset/hiring questions. FSA §4 has candidates only.
- Stack decision inputs recorded (2026-12-15): user best languages
  Python/Java/C++, strongest **Java**, enterprise-grade target → ADR-0008
  primary flipped Go → **Java/Kotlin** (Go fallback on JVM footprint).
- ADR-0008 **Accepted (paper decision)** by user (“go accept”, 2026-12-15);
  stack annex filled: Java 21 LTS, Maven wrapper, JUnit 5, Spotless gate,
  CycloneDX SBOM + OWASP Dependency-Check commands (versions pinned at
  Phase-3 skeleton). Phase-3 stub build unblocked; no code exists yet.
- Phase-3 stub skeleton (Task 8, first product code): Maven/Java 21 project
  (`pom.xml`, wrapper), domain/application/infrastructure-stub packages —
  workflow simulator (S0–S11 + go-live composite), typed config validator
  (MTU/secret/mgmt-collision/no-default-fail-mode), health evaluator
  (never-green), dedupe event repository, deny-by-default identity stub.
  `./mvnw -B verify`: 14 tests pass, Spotless clean (2026-12-15,
  Temurin JDK 21.0.13.1 + Maven 3.9.9). Control-plane contracts only.
- Normalization/correlation increment (Task 9): NormalizedEvent v0.1 expanded,
  VendorEvent + NormalizationService (deterministic IDs, quarantine,
  disposition mapping unknown→UNRESOLVED), CorrelationService COR-1 flow
  grouping, presentation Main stub (java -jar exits 0), CycloneDX/OWASP
  plugin pins + SBOM generated (0 runtime comps). `./mvnw -B verify`:
  32 tests pass, Spotless clean. Audit execution NOT RUN (NVD priming owed).
- Policy/threat-intel increment (Task 10): PolicyLifecycleService
  (propose→review→approve/approveException→deploy→rollback, audit trail,
  duplicate-propose guard added in review), ThreatIntelService cache-aside
  (fresh/stale/expired/revoked, latestFetchedAt wins). OWASP plugin wired to
  `NVD_API_KEY` env var; first audit run FAILED at NVD update (no key set)
  = NOT RUN pending user-provided env key. `./mvnw -B verify`: 46 tests pass.
- Enrolment lifecycle increment (Task 11): domain IdentityPort (StubIdentityPort
  deny-by-default implements it), EnrolmentService full state chain with
  AUTH_DENIED auditing (ungated heartbeat overload removed in review),
  duplicate-discover idempotent. `./mvnw -B verify`: 58 tests pass.
- Correlation/promotion increment (Task 12): NormalizedEvent +5-tuple/indicator
  fields, CorrelationService COR-1…4 union-find grouping (window-scoped),
  PromotionService (corroborated-prevented/indicator → INCIDENT, else highest
  disposition). `./mvnw -B verify`: 87 tests pass, Spotless clean.
- Vendor fixture adapters (Task 13): Jackson 2.17.2 runtime dep;
  SuricataEveParser (alert.action→verdict, community/flow ids, tuple+rule
  extraction, quarantine on malformed) and ZeekLogParser (conn JSON, passive
  → UNRESOLVED) feeding NormalizationService (protocol lower-cased for COR-2).
  Synthetic fixtures only — shapes TBD-verify at RL06. 97 tests pass, SBOM
  regenerated (bom.json 10965 bytes, runtime comps >0 now).
- HTTP fixture adapters (Task 14): HttpTransport seam, WazuhAlertParser
  (endpoint telemetry → UNRESOLVED, assetRef=agent), OpenSearchFixtureAdapter
  (index captured JSON + tolerant search parsing), MispFixtureAdapter
  (canned attributes → ThreatIntelService FRESH lookup). Synthetic only.
  `./mvnw -B verify`: 108 tests pass, Spotless clean.
- Session/audit stubs (Task 15, ST-2/ST-3): SessionService (server-generated
  tokens only, expiry/revocation/rotation with absolute lifetime, re-auth on
  validate), shared AllowAllIdentityPort test fake, AuditCompletenessTest
  (every enrolment/policy mutation audited in exact action order; denied
  enrolment leaves state untouched). 128 tests pass. Policy service auth gate
  remains a separate task (noted, not hidden).
- Policy authorization gate (Task 16): PolicyLifecycleService now requires
  IdentityPort (no no-arg constructor); every mutation gated on
  `policy.manage` before id/state/justification checks, denial audited
  `AUTH_DENIED` with state unchanged (ST-1 semantics). 131 tests pass.
- Exposure-scan jobs (Task 17): ScanKind/ScanJob domain + ScanRunnerPort,
  FakeScanRunner stub, ExposureScanService (idempotent submit with conflict
  rejection, gated poll/cancel, QUEUED→COMPLETED/FAILED synchronous stub
  execution, full audit). `./mvnw -B verify`: 146 tests pass.
- Signed-media verification (Task 18): MediaManifest + MediaVerificationService
  (SHA-256 hash, RSA signature vs trusted key, signer-id match, downgrade
  rejection vs minimum version — all rejections quarantine, never partial
  accept; ephemeral synthetic test keys only). 157 tests pass.
- Log redaction stub (Task 19, ST-4): LogRedactionService (sensitive-key =
  /JSON/Bearer patterns → REDACTED, structured sink lines, canary fixtures
  prove secrets never reach output; benign text preserved). 167 tests pass.
- Workflow abort/resume fixtures (Task 20, P3-SM-02/03): WorkflowSimulator
  fail/resume (pre-failure state restored, double-resume rejected), operator
  abort → NOT_GO_LIVE (idempotent), snapshot/restore power-loss continuity.
  `./mvnw -B verify`: 181 tests pass, Spotless clean.
- Licence register (Task 21 research): all 8 FSA §4 candidates SPDX-verified
  from upstream texts 2026-12-15 (`docs/licence-register.md`): OpenSearch/Zeek/
  Amass/Nuclei/Naabu permissive-clean; Suricata GPL-2.0-only + Wazuh GPL/AGPL
  split + MISP AGPL need legal bundling review; Nmap NPSL probe data ⛔ excluded.
  Engineering research, not legal advice.
- Component-evaluation plans (Task 26): `docs/component-evaluations.md` — per-candidate
  compat/perf/security/maintenance lab procedures + three independent wiring gates
  (legal / technical / RoE). Suricata+Wazuh+MISP bundling legal reviews owed;
  Naabu NPSL zero-artefact verification; scanner active modes RoE-blocked. Paper only.
- RL08 managed-SOC packet (Task 22): ADR-0009 Proposed + `docs/managed-soc-rl08.md`
  — (d)+(a) hybrid tenancy (tenantId reserved now, server-derived scope),
  outbound-only store-and-forward SOC channel, pull-based signed policy,
  incident-candidate→confirmed workflow, response-authority matrix, pilot
  criteria P-1…P-5 + 13 negative isolation tests. Paper only; DOM-7.
- TenantId reservation (Task 23): required tenantId on NormalizedEvent/
  VendorEvent/Policy/Enrolment/Audit/Indicator/ScanJob/Session records;
  tenant-prefixed dedupe (eventId basis includes tenant), correlation partitioned
  by tenant, scoped policy/enrolment getters, TI cache keyed by tenant with
  global fallback. `./mvnw -B verify`: 193 tests pass.
- Incident records (Task 24, CT-T3): IncidentService candidate→confirmed→
  containment→close chain with per-action gates (incident.triage/.confirm/
  .propose/.approve/.execute), cross-tenant rejection, scoped getters,
  full audit. `./mvnw -B verify`: 203 tests pass.
- Tenant reports (Task 25, CT-T4 remainder): ReportService POSTURE/
  INCIDENT_SUMMARY generation over tenant-scoped events/incidents only,
  deterministic SHA-256 content hash, gated `report.export` with AUTH_DENIED
  auditing. `./mvnw -B verify`: 210 tests pass.
- JDK HTTP transport (Task 28): JdkHttpTransport (java.net.http, base-URI
  joining, timeouts, >=400 -> exception) + loopback HttpServer integration
  tests proving MISP/OpenSearch fixture adapters over real HTTP to 127.0.0.1.
  `./mvnw -B verify`: 220 tests pass.
- Ingestion pipeline (Task 29): IngestionPipelineService wiring EVE/Zeek/Wazuh
  parsers → normalization → tenant-scoped repository with per-line quarantine
  accounting (stored+duplicates+quarantined == total invariant, reader
  overloads). `./mvnw -B verify`: 226 tests pass.
- Golden-path integration test (Task 30): EVE blocked + Zeek same-tuple conn →
  COR-2 correlation → corroborated INCIDENT promotion → full incident chain to
  CLOSED → tenant posture report (PREVENTED=1/CLOSED=1), plus tenant-b negative
  companion. Test-only change. `./mvnw -B verify`: 228 tests pass.
- Tenant lifecycle (Task 31): TenantService gated `tenant.manage` — create →
  bind appliance (1:1, vault-ref only) → suspend (local protection continues) →
  offboard → exported(hash) → deleted, fully audited. 239 tests pass.
- SOC outbox (Task 32): OutboxService store-and-forward — gated enqueue
  (tenant+event dedupe), flushTenant via HttpTransport with failure-counted
  retries → DEAD after 3, loopback-proven. `./mvnw -B verify`: 250 tests pass.
- Signed policy pull (Task 33): SignedPolicyPullService — gated pull →
  envelope parse → tenant-binding check → media verification (hash/signature/
  downgrade) → policy lifecycle deploy; stub canonical payload documented
  (real bundle format TBD RL06). `./mvnw -B verify`: 257 tests pass.
- Persistent-store ADR (Task 36): ADR-0010 Proposed-conditional hybrid —
  SQLite appliance-local primary, PostgreSQL central transactional,
  OpenSearch derived projection only, JSONL archive; port extraction +
  SaveOutcome contract is the first code follow-up. Paper only, NOT RUN.
- Main composition root (Task 34): Main wires ingestion→correlation→promotion→
  incident→report over stub fixtures with redacted structured output; shade
  fat-jar packaging added (plain jar lacked Jackson at runtime — caught by jar
  smoke). `./mvnw -B verify` green; `java -jar` prints INCIDENT/CLOSED demo.
- Hashed session tokens (Task 35): SessionService stores only SHA-256 digests
  (raw token returned once at create/rotate, never persisted; get/logout return
  hashed records, rotation collision leaves old session valid, duplicate-token
  errors show digest not raw). `./mvnw -B verify`: 258 tests pass.
- SQLite event repository (Task 38): SqliteEventRepository behind EventRepository
  port (WAL, synchronous FULL, tenant-prefixed UNIQUE dedupe with null-safe
  pre-check, ISO-text instants preserving nanos, seq ordering, close/reopen
  persistence). sqlite-jdbc 3.47.1.0 pinned. `./mvnw -B verify`: 264 tests pass.
- Main SQLite wiring (Task 39): demo composition root now runs over a temp-file
  SqliteEventRepository (try-with-resources, best-effort WAL sidecar cleanup);
  jar output unchanged (report sha256 prefix identical — round-trip fidelity).
  `./mvnw -B verify` green; `java -jar` exit 0.
- Durable SQLite outbox (Task 40): domain OutboxStore port, InMemory + SQLite
  impls (WAL, UNIQUE(tenant,event), seq ordering); OutboxService refactored onto
  the port, queue survives restart (close/reopen flush test), store failures
  after send propagate instead of miscounting. `./mvnw -B verify`: 271 tests pass.
- SQLite tenant store (Task 41): domain TenantStore port (derived from service
  map usage incl. atomic deleteBinding + findAll), InMemory + SQLite impls
  (WAL, upsert PKs, rowid ordering); TenantService refactored with unchanged
  signatures/audit, binding survives restart. `./mvnw -B verify`: 279 tests pass.
- SQLite session store (Task 42): domain SessionStore port (find/save/delete by
  digest), InMemory + SQLite impls (WAL, upsert); SessionService refactored with
  Task-35 invariant intact — raw tokens never reach the store (file-scan test),
  sessions survive restart, revoked stays revoked. `./mvnw -B verify`: 286 tests pass.
- SQLite policy store (Task 43): domain PolicyStore port mirroring actual
  PolicyLifecycleService semantics (id-keyed records, deployed = DEPLOYED state,
  single global rollback pointer — no redesign), InMemory + SQLite impls (WAL,
  composite PK); service refactored, audit still in-memory.
  `./mvnw -B verify`: 294 tests pass.
- SQLite enrolment store (Task 44): domain EnrolmentStore port (find/save/findAll/
  findByTenant, heartbeat = upsert) mirroring current global endpoint keying
  (per-tenant keying gap documented, not redesigned), InMemory + SQLite impls
  (WAL, tenant_id indexed); service refactored, audit still in-memory.
  `./mvnw -B verify`: 302 tests pass.
- SQLite incident store (Task 45): domain IncidentStore port (find/save/findByTenant/
  countAll) mirroring global incidentId keying, InMemory + SQLite impls (WAL,
  child tables for constituents/reasons with transactional replace); service
  refactored, audit still in-memory. `./mvnw -B verify`: 309 tests pass.
- SQLite scan-job store (Task 46): domain ScanJobStore port (find/save/findAll/
  findByTenant/findByIdempotencyKey/countAll) mirroring global jobId keying +
  first-match idempotency, InMemory + SQLite impls (WAL); service refactored,
  audit still in-memory. `./mvnw -B verify`: 316 tests pass.
- SQLite audit store (Task 47): append-only domain AuditStore port (append/findAll/
  count, no update/delete), InMemory + namespaced SqliteAuditStore (WAL, one DB
  file hosts disjoint per-service trails); 8 services migrated with identical
  auditTrail() behavior, ReportService ids seeded from store count. This completes
  the ADR-0010/0011 SQLite persistence sequence (threat-intel cache volatile by
  design). `./mvnw -B verify`: 325 tests pass.
- ADR-0011 proposed (Task 48): records implemented transactional-class persistence
  (Tasks 40–47) and reviewer-verified gaps — event+outbox not unified, no schema
  versioning/backup/encryption, count-seeded ID collision risks, global keying.
  Paper only.
- EventRepository port (Task 37): domain EventRepository + SaveOutcome
  (stored/duplicate-existing replaces count-delta dedupe in pipeline);
  InMemory impl preserves stub semantics, assertSame→assertEquals contracts.
  `./mvnw -B verify`: 259 tests pass.
  Also: Jackson 2.17.2→2.21.5 CVE fix merged+pushed (clean OWASP audit);
  JDK 21 + Maven cache relocated to D: (machine setup, no repo change).

### Security

- OWASP Dependency-Check first executed (446,665 NVD records primed with
  user-set `NVD_API_KEY` env): jackson-databind 2.17.2 flagged
  CVE-2026-54512 (High 8.1, PTV bypass — not exploitable in our tree-only
  Jackson usage, no polymorphic typing enabled), CVE-2026-54513/14/15.
  Upgraded Jackson 2.17.2 → 2.21.4 → **2.21.5** (patched per GHSA);
  re-audit **CLEAN** (no vulnerabilities), `./mvnw -B verify` green.
  Note: the first key pasted in chat was treated as exposed and rotated
  by the user before use; the key itself is never in git/pom/logs.
- OpenSearch tenancy fix (Task 27): tenant-scoped index naming
  (`aegis-<sanitized-tenant>`, blank rejected), tenantId in indexed docs,
  search requires tenant+flowId bool filter — no bare `/_doc/<id>` collisions.
  `./mvnw -B verify`: 213 tests pass.

<!--
Sections: Added, Changed, Deprecated, Removed, Fixed, Security.
Write user-visible impact first; cite RULES IDs or ADR numbers when relevant.
Template history removed on adoption (2026-12-15); see git history.
-->
