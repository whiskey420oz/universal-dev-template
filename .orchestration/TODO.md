# TODO — FreshStart Aegis Live Task Tracker

```text
PURPOSE: Live task list owned by PM. Agents check this before coding and tick items when done.
READ WHEN: Start of work. Update when a task finishes or blocks.
SEQUENCING: Interface/contract (stubs/mocks) first. Services/integrations second.
SOURCE: docs/FSA-RD-001.md Research Lines 01-08 + Project Initialization Package
        v1.0 (guidelines/FRESHSTART AEGIS.pdf; reading copy
        docs/guidelines-v1-project-initialization.md). One task at a time.
        Nothing is [x] without real test-log evidence (DOM-4 / FSA §9.6).
        Every claim carries a DOM-8 evidence status label; unresolved items are not guessed.
        User owns all physical hardware/lab + supplies real logs.
```

Legend: `[ ]` not started · `[~]` in progress · `[x]` done · `[!]` blocked (note why)

Priority: P0 critical · P1 important · P2 later
Layer: Interface · Service

---

## Task 1 — Template bootstrap / adoption (one commit, branch `docs/fsa-bootstrap-task1`)

- [x] Preserve FSA-RD-001 verbatim at `docs/FSA-RD-001.md` (included in Task 1 commit)
- [x] Fill live placeholders from FSA-RD-001 only, or textually defer naming the deciding RL
- [x] Fill RULES §0 (DOM-1…DOM-7 + S3/A6/D1 scoping notes); gaps recorded below, not invented
- [x] Fill `ARCHITECTURE.md` (two-plane model; Locked/Candidate/Unknown-TODO tags)
- [x] Create `.orchestration/docs/stack-annex.md` (historical: stack was NOT locked at Task 1; now Go per ADR-0012 — see `stack-annex.md`)
- [x] Replace root `README.md` with project README; fix stale `docs/…` paths (`.orchestration/docs/…`)
- [x] Adapt `scripts/validate.py` FORBIDDEN list narrowly + ADR-0001 (see Decisions log)
- [x] Evidence: `validate.py` exit 0 / zero ERROR; strict log recorded as remaining-work list;
      `{{` recount triaged; `git check-ignore -v .env` clean; FORBIDDEN negative test fires
- [x] Local `.env` created from `.env.example` (gitignored, never committed)
- [ ] `[!]` User-supplied identity facts still blocked: `{{SECURITY_CONTACT}}` (SECURITY.md),
      `{{OWNER_HANDLE}}` (.github/CODEOWNERS), `{{COPYRIGHT_HOLDER}}` (LICENSE) — supply to unblock.
      Template bootstrap `.gitignore` stack-section pruning deferred until stack ADR (RL02/RL06).

QA sign-off (Task 1): orchestrator-as-QA after validator/grep/git evidence above; REVIEWER persona
review (subagent, read-only) + ARCHITECT/PLANNER+PM analyses reviewed by orchestrator pre-edit.
Bootstrap section deleted on adoption per template instruction; outcome lives in Phase 1 below.

---

## Task 2 — RL02 inline architecture paper packet (branch `docs/rl02-inline-architecture`, stacked on Task 1)

State A (paper packet) done; State B (ADR Accepted, paper decision) done 2026-12-15; State C (RL07 validated) explicitly NOT done:

- [x] ADR-0002 drafted with all ten FSA §10 fields: L2-vs-L3 + AF_PACKET/NFQUEUE/DPDK compared;
      L2 + AF_PACKET proposed as RL07 evaluation baseline only (conditional triggers recorded)
- [x] Packet-processing sketch + failure-semantics requirements (FSA §6.3 cases) + health vocabulary (A9)
- [x] RL07 verification procedures V1–V9 embedded in ADR-0002 §8 — all **NOT RUN** (no HW/lab yet)
- [x] Throughput/latency envelope handed to RL03 as *requirements to freeze* (no values invented)
- [x] Evidence: `validate.py` exit 0 / zero ERROR (doc-level only — State-A evidence, never State-C)
- [x] ADR-0002 **Accepted as paper decision** (user, 2026-12-15; unvalidated until RL07).
      Open inputs explicitly deferred, still `[!]` for RL03 sizing: link speeds + envelope thresholds;
      NIC/HW inventory + lab availability; HW bypass fitted?; VLAN trunk vs access; re-addressing permitted
      (L3)?; symmetry guarantee; management placement; traffic profile (% encrypted, non-IP?);
      evidence-storage convention (pcap handling, pre-RL07); notification interface (schema RL04)
- [ ] `[!]` Fail-mode default — RL03 decision + ADR + lab evidence (DOM-3; never hardcoded here)
- [ ] Event-pipeline overload/backpressure policy — ADR required before implementation (D1/D2/A7)

---

## Task 3 — RL03 hardware + reliability paper packet (branch `docs/rl03-hardware-reliability`)

State A (provisional spec) done in this commit; State B (provisionally selected) and State C (bench-validated) NOT done:

- [x] ADR-0003 Proposed/provisional (ten FSA §10 fields) + `docs/hardware-requirements-rl03.md`:
      H-NIC/H-MGMT/H-WD/H-BYP/H-PWR/H-SEC/H-THERM requirements, candidate classes (a)/(b)/(c)
- [x] Sizing worksheet (18 rows, all user values Unknown-TODO) + threshold register (all TBD, freeze pre-RL07)
- [x] FMEA sketch (9 modes) + B1–B5/R1–R7 reliability test-plan skeleton mapped to ADR-0002 V5/V8/V9
- [x] Evidence: `validate.py` exit 0 / zero ERROR (doc-level State-A only); claim audit (no SKU/threshold/validated claims)
- [ ] `[!]` HW provisionally selected — blocked on user: candidate HW/NIC inventory or budget class;
      link speeds/frame mix; envelope thresholds; bypass fitted + de-energised behaviour;
      fail-mode intent per deployment; VLAN/symmetry/mgmt placement; site/power/thermal; HA Y/N; lab window
- [ ] `[!]` Fail-mode default — RL03 decision record + ADR acceptance + lab evidence (DOM-3; not in ADR-0003)
- [ ] NOT RUN: B1–B5 bench, R1–R7 failure/reliability execution, soak/thermal — no HW/lab (user, RL07)

---

## Task 4 — RL04 security intelligence paper packet (branch `docs/rl04-security-intelligence`)

State A (paper packet) done in this commit; stub-verified (Phase 3) and lab-validated (RL06/07) NOT done:

- [x] ADR-0004 Proposed (ten FSA §10 fields) + `docs/security-intelligence-rl04.md`:
      placement per candidate (co-location TBD), trust boundaries + STRIDE sketch (→RL05)
- [x] NormalizedEvent schema v0.1 (ECS-aligned; ~observed/ingested timestamps, dedupe key,
      quarantine, DOM-2 disposition, rawRef hash-only) + deterministic correlation C1–C4/promotion
- [x] ThreatIntel cache-aside design (provenance/expiry/staleness; staging→policy lifecycle only)
      + per-feed licence checklist (→RL05 register); enrolment lifecycle contract (stub identity)
- [x] Overload/backpressure PROPOSAL (bounded counted outcomes + gap markers) — **acceptance required
      before implementation** + RL07 overload test; Phase-3 stub/fixture plan; C1–C8/L1–L7 tables
- [x] Evidence: `validate.py` exit 0 / zero ERROR (doc-level State-A only); claim audit clean
- [ ] `[!]` ADR-0004 Accepted — user approval; inputs deferred: placement/co-location, retention/index
      lifecycle, notification destination, feed sources+licences, enrolment reachability, lab endpoints,
      NTP/skew budgets, TTL/promotion/FP-FN thresholds, evidence-storage convention, asset SoR ADR
- [ ] NOT RUN: C1–C8 stub tests, L1–L7 lab integration, live enrolment/feed/indexing (stack RL05/RL06 + user lab RL07)

---

## Task 5 — RL05 product security + compliance paper packet (branch `docs/rl05-security-compliance`)

State A (paper packet) done in this commit; Accepted and security-validated NOT done. RL05 exit gates T6 live auth:

- [x] ADR-0005 Proposed (ten fields) + `docs/product-security-rl05.md`: hybrid C+E auth proposal
      conditional on [U]; Core identity SoR; 3 identity classes; breakglass/audit contracts
- [x] Per-boundary STRIDE/FMEA consolidation status (8 boundaries; owed rows named) + S6 gate wording
- [x] Encryption properties per boundary + key-management requirements; secure-update design
      (signed/staged/rollback; keep-last-good [U]); tenancy design-input only (RL08 operates)
- [x] Compliance register (FSA §7 → obligation/control/evidence/gap, guidance-only) +
      licence/SBOM process (8 candidates UNVERIFIED; Critical/High block unless written waiver)
- [x] Evidence: `validate.py` exit 0; secrets grep over diff clean; claim/placeholder audits recorded
- [x] User decisions recorded 2026-12-15: both segments (SMB priority) · local + Entra/Google SSO ·
      offline local auth mandatory · proprietary licence intent · retention 365d (90d searchable +
      archival, configurable) · exception authority (Security Admin/SOC Lead; high-impact needs
      authorization+justification+expiry+audit) · breakglass primary+backup admins in vault, logged
- [ ] `[!]` ADR-0005 Accepted — remaining TBD: copyright holder legal name, security contact address,
      GitHub org/team, role titles/step-up/session values, retention legal basis, feed/component licence
      texts, key custody names, cert model, encrypted-traffic inputs, single-tenant confirmation,
      lab RoE, named risk-acceptance owner. (LICENSE file still MIT template — replace once holder final)
- [ ] NOT RUN: ST-1…ST-6 stub tests, LT-1…LT-8 lab security tests, SBOM/vuln execution, pen-style assessment, restore test

---

## Task 6 — RL06 installation workflow paper packet (branch `docs/rl06-installation-deployment`)

State A (paper packet) done in this commit; stub-verified / installed-on-HW / validated NOT done:

- [x] ADR-0006 Proposed (ten fields) + `docs/installation-workflow-rl06.md`: S0–S11 state machine,
      hard config gate, ordered orchestration + partial-failure states, named go-live states
- [x] Offline-first signed-media primary (SZTP optional-future only); NO default policy/fail-mode;
      factory-reset proposal (local/mgmt step-up audited, never remote; wipe scope decision owed)
- [x] Phase-3 stub build plan (simulator/config validator/health evaluator/stub adapters) +
      P3-SM-01…08, config matrix, synthetic media fixtures; HW-01…HW-10 on-HW plan + evidence packet
- [x] Evidence: `validate.py` exit 0 / zero ERROR (doc-level State-A only); claim audit clean
- [ ] `[!]` ADR-0006 Accepted + RL06 exit — user/HW inputs: target unit, media/signing custody,
      placement answers, fail-mode intent + bypass declaration, lab endpoints, site IdP profile,
      initial policy pack, THR-BOOT freeze, drill window, evidence storage. Live identity step
      additionally gated on ADR-0005 acceptance. Completion requires user install + real logs on HW.
- [ ] NOT RUN: all P3 fixtures, HW-01…HW-10 execution, R7/V1/V4/V9 subset (no media/stack/HW/lab)

---

## Task 7 — RL07 lab validation plan consolidation (branch `docs/rl07-lab-validation`)

Plan packet done in this commit; execution NOT RUN (user HW/lab/thresholds):

- [x] ADR-0007 Proposed report shell (ten fields; per-claim verdict table all NOT RUN) +
      `docs/lab-validation-plan-rl07.md`: 69 IDs → alias groups A–I, Stages 0–10 with gates G0–G9,
      COR-1…4 disambiguation, minimal first session (V4/V1→V2→V3)
- [x] Threshold-freeze protocol (one hashed register, freeze-before-run, change=deviation+rerun) +
      evidence manifest/integrity rules (clock proof voids timing claims; canary leak checks; hashes tracked, raw out of git)
- [x] Traceability FSA §8 #1–12 with gaps carried open (#7 encrypted by-design, #10 tenant=no test→RL08,
      #1 comparative only on trigger, RFC 2889 assigned B2) + per-failure-class reopen rules
- [x] Evidence: `validate.py` exit 0 / zero ERROR (doc-level State-A only); ID-inventory + claim audits clean
- [ ] `[!]` Execution — user supplies: target HW/NICs, envelope+THR values frozen, bypass declaration,
      placement/VLAN/symmetry, lab endpoints+traffic gen+calibration, NTP/skew budget, policy/ruleset pack,
      signing custodian, RoE for LT-6, evidence-storage location, drill window. Stack ADR gates Stage 0 stubs;
      ADR-0005 Accepted gates live-auth tests; overload ADR gates L5/R6.
- [ ] NOT RUN: V/B/R/C/L/ST/LT/P3/HW families — every row NOT RUN/Blocked until logs land (R5 sign-off chain)

---

## Stack decision — ADR-0008 gate (between RL07 packet and Phase 3 code)

- [x] ADR-0008 Proposed: Java/Kotlin primary per user inputs (Java strongest, enterprise-grade;
      Go fallback on JVM footprint), Linux-first signed bundle; C++ excluded for Core.
- [x] User answers received: best Python/Java/C++, strongest Java, enterprise-grade target.
- [x] ADR-0008 **Accepted (paper decision, 2026-12-15)**; stack annex filled (Java 21 LTS,
      Maven wrapper, JUnit 5, Spotless, CycloneDX SBOM, OWASP check — versions pinned at skeleton).
- [x] **Go fallback path triggered (user-directed 2026-12-19)** — user decided Go fits the
      project better; ADR-0012 Proposed (supersedes ADR-0008 on acceptance) +
      `docs/go-migration-plan.md` M0–M4; stack annex/ARCHITECTURE moved to Go target with
      Java 21 frozen as legacy reference.
- [x] ADR-0012 **Accepted (paper decision, 2026-12-19 — user “go”)**; ADR-0008 marked
      Superseded; Go migration queue below unblocked.
- [x] Go M0 pins landed (recorded in `docs/stack-annex.md` + M0 below): Go 1.27.5,
      module `aegis-core` (placeholder pending org/holder), modernc.org/sqlite v1.64.0,
      golangci-lint v2.16.0, govulncheck v1.11.0, cyclonedx-gomod v1.12.0.
- [ ] `[!]` Remaining stack/environment inputs: distro/arch, bundle format + signing custody
      at RL06; module path placeholder until org/holder decided (JVM footprint check obsolete).

## Task 8 — Phase-3 stub skeleton (branch `feat/phase3-core-skeleton`) FIRST PRODUCT CODE

- [x] Maven/Java 21 skeleton: pom (JUnit 5.11.3, Surefire 3.5.2, Spotless 2.43.0 googleJavaFormat
      at verify), wrapper (Maven 3.9.9), domain/application/infrastructure-stubs packages
- [x] WorkflowSimulator (S0–S11 legal/illegal transitions + go-live composite), ConfigValidator
      (MTU mismatch, blank fail-mode, mgmt collision, plaintext secret, schema major), HealthEvaluator
      (inspecting only if all signals OK), stub adapters (deny identity, dedupe repo, fake TI)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS — Tests run: 14, Failures: 0, Errors: 0, Spotless clean
      (Temurin JDK 21.0.13.1 + Maven 3.9.9 provisioned in temp; machine default Java 8/no Maven noted)
- [x] Main entrypoint landed Task 9 (below); SBOM plugin verified generating bom (0 runtime comps)
- [ ] NOT RUN / not yet: OWASP audit execution (NVD priming owed), C/ST/LT/P3 full suites,
      any datapath/vendor integration, RL06 install on HW, RL07 lab (all blocked as before)

## Task 9 — Normalization/correlation increment (branch `feat/normalization-correlation`)

- [x] NormalizedEvent v0.1 expanded (times/flowId/assetRef/rule/version/severityRaw), VendorEvent,
      QuarantineException, NormalizationService (deterministic UUID, disposition map, unknown→UNRESOLVED),
      CorrelationService COR-1 flow grouping, presentation Main stub (java -jar exit 0)
- [x] Pom: jar mainClass manifest + jar/cyclonedx/owasp plugin pins (no lifecycle executions added)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 32, Failures: 0 (JDK21/Maven3.9.9 temp);
      SBOM `makeAggregateBom` BUILD SUCCESS target/bom.json+xml (0 runtime components);
      `java -jar` (JDK21 binary) prints stored=1 disposition=PREVENTED exit 0. Spotless clean.
- [x] Policy/threat-intel landed Task 10 (below); OWASP executed once — FAILED NVD key (see below)
- [ ] NOT RUN: OWASP audit passing run (needs user-set NVD_API_KEY env + priming), TEST-C6-full/L/ST/LT suites,
      vendor adapters, datapath, RL06/RL07 (blocked on stack wiring + user HW/lab as before)

## Task 10 — Policy lifecycle + threat-intel cache (branch `feat/policy-threatintel`)

- [x] PolicyLifecycleService: propose (duplicate-id guard added in orchestrator review) → review →
      approve / approveException (justification+expiry enforced, audited) → deploy (supersede) →
      rollback (single-slot swap, documented) / reject; audit trail records actor/action/target/at/detail
- [x] ThreatIntelService cache-aside: refresh upsert by (sourceFeed, sourceRecordId) latest fetchedAt wins;
      lookup FRESH/STALE/EXPIRED/REVOKED precedence (TEST-C5 semantics at stub level)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 46, Failures: 0, Spotless clean (JDK21 temp)
- [x] OWASP dependency-check first run attempted: BUILD FAILURE at NVD update — “Invalid API Key,
      length of 0” + NoDataException (no key set). Plugin now reads env `NVD_API_KEY` via
      nvdApiKeyEnvironmentVariable. Audit = NOT RUN until user sets env key (never paste in chat/git).
- [x] Enrolment lifecycle landed Task 11 (below)
- [ ] NOT RUN: passing audit, vendor TI feed wiring (licences RL05),
      datapath/vendor adapters, RL06/RL07 (user HW/lab)

## Task 11 — Enrolment lifecycle stub (branch `feat/enrolment-lifecycle`) TEST-C7/ST-6/P3-SM-05

- [x] IdentityPort domain port (StubIdentityPort implements, deny-by-default); EnrolmentService:
      discover(idempotent)→pending→enrolling→authenticated→configured→active⇄degraded/stale→revoked→decommissioned,
      reject path, gated heartbeat (ungated overload removed in orchestrator review), AUTH_DENIED audit
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 58, Failures: 0, Spotless clean (JDK21 temp)
- [x] Correlation/promotion landed Task 12 (below)
- [ ] NOT RUN: real enrolment/TLS/manager verification (RL06 lab L6), live auth (ADR-0005 acceptance gate),
      passing OWASP audit (user NVD env key still not set), vendor adapters, RL06/RL07

## Task 12 — Correlation COR-2…4 + promotion (branch `feat/correlation-promotion`)

- [x] NormalizedEvent +srcIp/dstIp/srcPort/dstPort/protocol/indicatorRef (19 fields; normalization passes nulls pending vendor mapping)
- [x] CorrelationService union-find: COR-2 cross-sensor 5-tuple+window, COR-3 asset+window, COR-4 indicator+window
      (COR-1 unchanged, negative merges tested); PromotionService corroboration rules + precedence fallback
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 87, Failures: 0, Spotless clean (JDK21 temp)
- [x] Vendor fixture adapters landed Task 13 (below)
- [x] HTTP fixture adapters landed Task 14 (below)
- [ ] NOT RUN: real vendor shape verification (RL06 logs), L2/L3/L7 lab correlation,
      passing OWASP audit (NVD env still not set), datapath, RL06/RL07

## Task 14 — HTTP fixture adapters Wazuh/OpenSearch/MISP (branch `feat/http-fixture-adapters`)

- [x] HttpTransport seam; WazuhAlertParser (synthetic alert → UNRESOLVED, assetRef=agent.id,
      rule/severity mapping, quarantine); OpenSearchFixtureAdapter (index PUT captured JSON with
      null-omission, search term query + tolerant hits parsing); MispFixtureAdapter (canned attributes
      → Indicators, ThreatIntelService lookup FRESH integration test)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 108, Failures: 0, Spotless clean (JDK21 temp)
- [x] Session/audit stubs landed Task 15 (below)
- [ ] NOT RUN: real Wazuh/OpenSearch/MISP servers or payload shapes (synthetic TBD-verify RL06),
      TLS/auth to components (RL05-gated), passing OWASP audit (NVD env), datapath, RL06/RL07

## Task 15 — Session/token + audit completeness stubs (branch `feat/session-audit-stubs`) ST-2/ST-3

- [x] SessionService: server-generated tokens only (no client-token surface, fixation tested),
      expiry-instant-invalid, revocation/logout idempotent, rotation preserves absolute expiry,
      re-authentication on validate, StubIdentityPort denial; shared AllowAllIdentityPort test fake
- [x] AuditCompletenessTest: enrolment chain + policy exception chain each step audited in exact
      action order; denied enrolment adds AUTH_DENIED with no state change (PolicyLifecycleService
      has no IdentityPort gate yet — flagged separate task, not hidden)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 128, Failures: 0, Spotless clean (JDK21 temp)
- [x] Policy auth gate landed Task 16 (below)
- [ ] NOT RUN: real session/IdP/TLS wiring (RL05 acceptance + RL06), passing OWASP audit (NVD env
      still not set), vendor live adapters, datapath, RL06/RL07

## Task 16 — Policy authorization gate (branch `feat/policy-auth-gate`) ST-1 semantics

- [x] PolicyLifecycleService(IdentityPort) single constructor (null→IAE, no-arg removed);
      requireAuthorized gate first in all mutators (blank actor IAE no-audit; denied → AUTH_DENIED
      audit + IllegalStateException, state unchanged); existing tests migrated to AllowAllIdentityPort
- [x] Tests: denied propose (StubIdentityPort, not stored, exactly one AUTH_DENIED), denied deploy
      by intruder (still APPROVED), blank actor rejected with empty trail
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 131, Failures: 0, Spotless clean (JDK21 temp)
- [ ] NOT RUN: real IdP/role wiring (ADR-0005 acceptance + RL06), role-title bundles (user TBD),
      passing OWASP audit (NVD env), vendor live adapters, datapath, RL06/RL07

## Task 17 — Exposure-scan job port stub (branch `feat/exposure-scan-jobs`)

- [x] ScanKind/ScanJobState/ScanJob + ScanRunnerPort/FakeScanRunner; ExposureScanService gated
      submit (idempotent key + conflict rejection + SUBMIT_DEDUPED audit) / poll (synchronous
      QUEUED→RUNNING→COMPLETED/FAILED stub) / cancel-from-QUEUED; denied actors AUTH_DENIED
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 146, Failures: 0, Spotless clean (JDK21 temp)
- [x] Signed-media verification landed Task 18 (below)
- [ ] NOT RUN: real Amass/Nuclei/Naabu execution (licence/eval + lab authorization RL05/RL07),
      async concurrency/persistence, passing OWASP audit (NVD env), datapath, RL06/RL07

## Task 18 — Signed-media verification stub (branch `feat/media-verification`)

- [x] MediaManifest (defensive signature copy) + MediaVerificationService: signer-id match →
      version parse/downgrade vs minimum → SHA-256 hex → SHA256withRSA verify; every rejection
      QuarantineException, accepted only on full pass; ephemeral RSA test keys (synthetic only)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 157, Failures: 0, Spotless clean (JDK21 temp)
- [x] Log redaction landed Task 19 (below)
- [ ] NOT RUN: real media/signing custody (RL06), install execution on HW, passing OWASP audit
      (NVD env still not set), datapath/vendor live adapters, RL06/RL07

## Task 19 — Log redaction stub (branch `feat/log-redaction`) ST-4

- [x] LogRedactionService: JSON/kv/Bearer sensitive-value patterns → REDACTED (key case preserved),
      structured log(level,message,attrs) into in-memory sink, sensitive attribute keys forced-redacted;
      documented limits (bare prose secrets, compound key names, unbounded sink, no prod destination)
- [x] Canary tests: planted CANARY secrets in message/attrs/JSON/Bearer never appear in any sink line;
      benign text preserved exactly; null handling per spec
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 167, Failures: 0, Spotless clean (JDK21 temp)
- [x] Workflow abort/resume landed Task 20 (below)
- [ ] NOT RUN: production log destination/rotation, live log-leak inspection LT-8 (lab), passing OWASP
      audit (NVD env), datapath/vendor live adapters, RL06/RL07

## Task 20 — Workflow abort/resume fixtures (branch `feat/workflow-resume`) P3-SM-02/03

- [x] WorkflowSimulator: fail(reason) records pre-failure state → FAILED; resume() restores it exactly
      once (double-resume/no-failure rejected); abort(reason) → NOT_GO_LIVE idempotent, resume-after-abort
      rejected, abort-from-FAILED rejected until resumed; snapshot()/restoreFromSnapshot() continuity
      (state-only snapshot: FAILED snapshot loses rollback target — documented limit)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 181, Failures: 0, Spotless clean (JDK21 temp)
- [x] Licence register verified Task 21 (below)
- [ ] NOT RUN: real power-loss/boot sequencing on HW (RL06 HW-09/R7), passing OWASP audit (NVD env),
      datapath/vendor live adapters, RL06/RL07

## Task 21 — Licence verification research (branch `docs/licence-verification`)

- [x] `docs/licence-register.md`: SPDX per component from upstream texts fetched 2026-12-15 —
      OpenSearch/Zeek/Amass/Nuclei(+templates)/Naabu permissive (notice duties);
      Suricata GPL-2.0-only, Wazuh GPL-2.0-only stable (+AGPL engine on main, dual shared libs),
      MISP AGPL-3.0 all ⚠️ legal bundling review before Phase-4 wiring; Nmap NPSL data ⛔ excluded
- [x] Evidence: upstream URLs per component in register; RL05 packet §6 status updated from UNVERIFIED
- [ ] `[!]` Legal review owed (user/counsel): Suricata linking model, Wazuh derivative interpretation,
      MISP AGPL §5/§6/§13 boundary for appliance bundling, NPSL avoidance confirmation, exact-version
      NOTICE/SBOM capture at wiring. Engineering research only — not legal advice.

## Task 13 — Jackson vendor fixture adapters (branch `feat/vendor-adapters`)

- [x] Jackson-databind 2.17.2 runtime dep; VendorEvent +tuple/indicator fields; NormalizationService
      pass-through + protocol lower-casing (COR-2 cross-sensor match fix, orchestrator review)
- [x] SuricataEveParser (blocked→drop→PREVENTED pipeline, nested-alert fallback, quarantine on malformed)
      + ZeekLogParser (passive→UNRESOLVED, epoch ts, quarantine); synthetic fixtures labelled TBD-verify RL06
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 97, Failures: 0, Spotless clean;
      SBOM makeAggregateBom SUCCESS target/bom.json 10965 bytes (runtime comps now >0)
- [ ] NOT RUN: real EVE/Zeek shape verification (no-colon tz, action vocab, community seed — RL06 lab logs),
      passing OWASP audit (NVD key), Wazuh/OpenSearch/MISP adapters, datapath, RL06/RL07

---

## Phase 1 — Planning (RL01 baseline + deferred decisions)

- [x] Product baseline: FSA-RD-001 v1.0 saved + adopted into control plane (Task 1)
- [x] Governing initialization package adopted: Project Initialization Package v1.0
      (`guidelines/FRESHSTART AEGIS.pdf` + reading copy `docs/guidelines-v1-project-initialization.md`);
      readiness assessment in `.orchestration/docs/guidelines-readiness.md` (2026-12-22)
- [x] Core implementation stack decided: Go (ADR-0012 Accepted paper decision 2026-12-19; M0–M4 landed)
- [ ] Data stores + deployment shape decided (ADR) — data stores: ADR-0010 **Proposed** (SQLite
      baseline implemented in Go M3; sizing/residency inputs owed); deployment shape **Unknown-TODO**
      — still **deferred to RL02–RL05 by FSA §4/§8; do not lock early**
- [ ] Auth model and tenancy decided (or stub boundary defined) — **deferred to RL05 (design input RL08)**
- [ ] Engineering-foundation baseline package approved (Guidelines §24: PRD, SRS, architecture,
      threat model, RTM, roadmap, etc.) — **Task 50 below; no new product code until user approves**

### ARCHITECT

- [x] Layer diagram + source-tree sketch (planned modules only) in `ARCHITECTURE.md`
- [~] Data model / API contract sketch — port sketch in `ARCHITECTURE.md`; event schema locks at RL04

### PM

- [~] Backlog prioritized (P0/P1/P2) with acceptance criteria on P0/P1 — queue T2–T9 below
- [!] Milestones mapped to real-world calendar constraints — **no dates invented; user to supply HW/lab availability**

## Phase 2 — Design

- [ ] Contracts locked: entry points, domain operations, data ports (per-RL, see queue)
- [ ] Schema/migration sketch (if persistent data) — after data-store ADR
- [ ] Config/env contract (`.env.example`) finalized — after stack ADR; APP_NAME only confirmed today
- [ ] Threat model for new trust boundaries (RULES `S6`), per boundary as designed (RL02 inline sketch inside RL02; full RL05)

## Phase 3 — Interface build (stubs/mocks first)

- [x] Stub entry point (presentation Main CLI demo) + domain/application stub services:
      simulator, config validator, health evaluator, normalization, correlation/promotion,
      policy/threat-intel, enrolment, session, audit, scan jobs, media verification, log
      redaction, vendor fixture adapters — 181 tests green (`./mvnw -B verify`, 2026-12-15).
      UI/routes not built (no UI stack decided); stubbed packet path never proves
      forwarding/inspection/throughput (DOM-4)

## Phase 4 — Services & integration

- [ ] Repositories/data layer replace stubs — after store ADR
- [ ] Auth live behind adapter; authorization enforced (`S5`) — **gate: not before RL05 exit**
- [ ] Integrations wired through adapters (`A5`); queues acknowledge before discard (`D2`)
- [ ] Migrations + rollback tested (`D4`)

## Phase 5 — QA & validation (RL07 lab evidence lives here)

- [ ] Unit tests for domain logic; integration tests for data/auth paths
- [ ] Error/empty/loading (or failure) states verified — no blank/crash paths (`A6`, management plane)
- [ ] Regression pass on main flows; security checks per `SECURITY.md`
- [ ] QA sign-off recorded (RULES `R5`) with real logs — doc-only claims never pass (DOM-4)

## Phase 6 — Release

- [ ] Release checklist in `.orchestration/docs/engineering-standards.md` completed
- [ ] `CHANGELOG.md` updated; version tagged — only when user authorises release
- [ ] Monitoring/logging/backups verified live; restore tested (`D6`)

---

## Task queue after Task 1 (sequential, one at a time — FSA Research Lines)

| # | Task | Pri | Owner | Acceptance criteria (exit) | User HW/lab evidence / blocker |
| --- | --- | --- | --- | --- | --- |
| T2 | RL02 Inline network architecture + packet-processing design | P0 | ARCHITECT | ADR-0002 **Accepted (paper decision, 2026-12-15)**: alternatives compared, L2+AF_PACKET conditional baseline, failure semantics + health vocabulary, envelope-to-freeze to RL03, labelled "unvalidated until RL07" (V1–V9 NOT RUN). User inputs deferred to RL03/04/07 per Task 2 section. | Paper stage: no HW. Lab proof at T7. |
| T3 | RL03 Appliance HW spec + reliability test plan | P0 | ARCHITECT | ADR-0003 **Proposed/provisional** + hardware-requirements doc: feature requirements, sizing worksheet, threshold register, FMEA, B/R plan. No SKU/threshold/fail-default. Selection provisional pending T7. | `[!]` Provisional selection blocked on user HW/envelope/bypass/lab inputs (Task 3 section). |
| T4 | RL04 Security intelligence architecture + integration plan | P0 | ARCHITECT | ADR-0004 **Proposed** + RL04 packet: candidate placement (co-location TBD), schema v0.1, correlation/TI/enrolment contracts, overload proposal, stub plan; adapters (`A5`). Acceptance `[!]` on user approval/inputs. | Paper stage: no HW. Lab segment/endpoints at T6/T7. |
| T5 | RL05 Product security + compliance architecture/register | P0 | ARCHITECT (REVIEWER gates `S6`) | ADR-0005 **Proposed** + RL05 packet: conditional hybrid auth/SoR, encryption, signed updates, tenancy design-input, register+SBOM gates, STRIDE/FMEA status. **Blocks T6 live auth until Accepted.** | `[!]` User/legal inputs (Task 5 section). No HW. |
| T6 | RL06 Plug-and-play installation workflow | P0 | DEVELOPER (ARCHITECT spec first) | ADR-0006 **Proposed** + RL06 packet: S0–S11 workflow, offline signed media, stub build plan; stubs→wiring per phases. Acceptance `[!]` on user/HW inputs. | `[!]` Cannot complete on mocks: user installs on physical appliance, supplies real install/health logs. Live identity gated on ADR-0005. |
| T7 | RL07 Laboratory validation + performance report | P0 | QA (DEVELOPER fixes) | ADR-0007 **Proposed shell** + master plan (Stages 0–10/G0–G9, alias groups, freeze protocol, manifest): real-log report vs T2/T3; deviations fixed/risk-accepted; `R5` sign-off. Execution `[!]` blocked on user HW/lab/thresholds. Failures reopen T2–T6 per reopen table. | `[!]` Hard blocker: user lab HW + traffic generation + raw logs (hashes in tracked summary; raw logs/pcaps stay out of git). |
| T8 | RL08 Managed SOC + multi-customer ops | P1 | PM + ARCHITECT | ADR-0009 **Proposed** + RL08 packet (paper State A done): (d)+(a) tenancy, outbound SOC channel, incident/response matrix, reporting, pilot P-1…P-5 defined. Exercised access/workflows `[!]` pending user pilot. | User: pilot tenant/analyst constraints + SOP approval; lab/pilot evidence. |
| T9 | Phase 6 release / handover | P1 | PM | Release checklist complete; backup/restore tested (`D6`); docs handover. Release (SOC-feature) vs release-(ops) checklists kept separate. | `[!]` User release authorisation + restore window. |

P2 backlog: empty until T7 results exist — new scope enters here via PM with priority + owner (no silent growth).

## Phase gates (additional to DOM-4/FSA §10 for every item)

- RL01→Task 1: FSA saved+committed; Task 1 evidence above. Phase 1 stack/auth items *baselined*, not closed.
- RL02: ADR-0002 **Accepted (paper decision, 2026-12-15)**; inputs deferred to RL03/04/07.
      Paper decision only — V1–V9 NOT RUN until RL07. Gate to RL03 open.
- RL03: Provisional spec packet done (ADR-0003 Proposed); **Accepted/selection** gate blocked on user
      inputs (Task 3 section); bench validation at RL07 (B1–B5/R1–R7 NOT RUN).
- RL04: Paper packet done (ADR-0004 Proposed, schema v0.1); **Accepted** gate on user approval/inputs;
      TI licence inputs → RL05 register; stub-verified Phase 3, lab-validated RL06/07 (NOT RUN).
- RL05: Paper packet done (ADR-0005 Proposed; owed STRIDE/FMEA rows named); **Accepted** gate blocked
      on user/legal inputs. Blocks Phase 4/T6 live auth until Accepted. Security-validated only after
      ST/LT evidence (NOT RUN).
- RL06: Paper packet done (ADR-0006 Proposed); **Accepted/installed** gates blocked on user/HW inputs
      + ADR-0005 for live identity. Workflow must run end-to-end **on user hardware** with supplied logs. Mock pass = Phase 3 exit only.
- RL07: Plan consolidated (ADR-0007 Proposed, all NOT RUN); **validated** gate requires every
      threshold met from real logs or risk-accepted in writing + QA sign-off, per claim. First gate
      where RL02/RL03 performance claims may be "validated".
- RL08→Release: Paper packet done (ADR-0009 Proposed); SOC exercised in lab/pilot with evidence
      (P-1…P-5) still owed; Phase 6 checklist incl. tested restore.

## Task 22 — RL08 managed SOC paper packet (branch `docs/rl08-managed-soc`)

- [x] ADR-0009 Proposed (ten fields) + `docs/managed-soc-rl08.md`: (d)+(a) hybrid tenancy with
      tenantId reserved now (server-derived), outbound-only store-and-forward + pull policy,
      tenant lifecycle (suspended = local protection continues), incident candidate→confirmed
      workflow, response-authority matrix (proposer≠approver), reporting, STRIDE/failure modes
- [x] Pilot criteria P-1…P-5 + 13 negative isolation tests defined; stub gap recorded honestly:
      no tenant fields/scope exist in code today (CT-T1…T4 specify the closing tests, NOT RUN)
- [x] Evidence: docs validator OK exit 0 (doc-level State-A only)
- [ ] `[!]` ADR-0009 Accepted + pilot — user decisions: pilot tenants/single-tenant confirmation,
      role titles + proposer≠approver freeze, residency/retention legal basis, report cadence,
      response matrix sign-off, support-hours/SLA values, pull interval, SOC hosting region.
      First code follow-up after acceptance: tenantId reservation + scoped ports (before any persistent store).
- [x] TenantId reservation landed Task 23 (below) — CT-T1/T2 subset green at stub level
- [ ] NOT RUN: CT-T3/T4 incident-record/audit extensions, pilot P-1…P-5, live SOC operations (all user/lab gated)

## Task 23 — TenantId reservation + scoped ports (branch `feat/tenant-scoping`)

- [x] tenantId appended to NormalizedEvent/VendorEvent/Policy/EnrolmentRecord/AuditRecord/Indicator/
      ScanJob/SessionRecord (37 construction sites updated); normalization quarantines blank tenant;
      parsers stamp ctor tenant; MISP fixture = global tenant (public-feed classification)
- [x] Tenant-prefixed dedupe (repository + eventId basis), correlation partition-first (null/cross-tenant
      never merge), scoped policy/enrolment getters (indistinguishable mismatch), TI cache
      (tenant,feed,record) key + exact-then-global lookup; legacy unscoped APIs kept flagged
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 193, Failures: 0, Spotless clean (JDK21 temp)
- [x] Incident records landed Task 24 (below) — CT-T3 stub semantics green
- [ ] NOT RUN: persistent store/index tenancy (OpenSearch live), CT-T4 report/export extensions,
      pilot P-1…P-5, passing OWASP audit (NVD env), RL06/RL07 (user HW/lab)

## Task 24 — Incident record service (branch `feat/incident-records`) CT-T3

- [x] IncidentRecord/IncidentState + IncidentService gated per-action (incident.triage/.confirm/
      .propose/.approve/.execute): candidate creation rejects cross-tenant/empty constituents,
      full chain CANDIDATE→…→CLOSED audited, denied confirm leaves TRIAGED unchanged, scoped get/list
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 203, Failures: 0, Spotless clean (JDK21 temp)
- [x] Tenant reports landed Task 25 (below) — CT-T4 report/export stub semantics green
- [ ] NOT RUN: pilot incident lifecycle P-3, persistence/concurrency,
      passing OWASP audit (NVD env), RL06/RL07

## Task 25 — Tenant report generation (branch `feat/tenant-reports`) CT-T4

- [x] ReportService: gated generate (report.export; AUTH_DENIED audited, report-id not consumed on
      denial) over findByTenant events + incidents(tenantId) only; deterministic content
      (all enum counts zero-filled) + SHA-256 hash stable across regenerations; EXPORTED audit
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 210, Failures: 0, Spotless clean (JDK21 temp)
- [x] Component-evaluation plans landed Task 26 (below)
- [x] OpenSearch tenant indexing landed Task 27 (below)
- [x] JDK HTTP transport landed Task 28 (below)
- [x] Tenant lifecycle landed Task 31 (below); OWASP audit executed clean after Jackson 2.21.5 upgrade (Task 29b)
- [ ] NOT RUN: report storage/delivery/expiry links, pilot P-3/P-5, persistence,
      datapath/vendor live adapters, RL06/RL07

## Task 31 — Tenant lifecycle service (branch `feat/tenant-lifecycle`)

- [x] TenantService gated `tenant.manage`: create → bindAppliance (1:1, credentialRef vault-name only) →
      suspend (SOC-side only, local protection continues) → offboarding → exported(manifest hash audited) →
      deleted; revoke/rebind appliance; AUTH_DENIED audited with no state change on denial
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 239, Failures: 0, Spotless clean (JDK 21 on D:)
- [x] SOC outbox landed Task 32 (below)
- [ ] NOT RUN: pilot tenant onboarding P-1/P-5 on live systems, persistence, live SOC channel,
      datapath/vendor live adapters, RL06/RL07 (user HW/lab/pilot decisions)

## Task 32 — SOC outbox store-and-forward stub (branch `feat/soc-outbox`)

- [x] OutboxService: gated enqueue (tenant+eventId dedupe, Jackson payload), flushTenant via
      HttpTransport PUT /tenants/<t>/events/<e> (attempts count failures only; ≥3 → DEAD letter,
      no further retries; lastError retained), pending/deadLetters scoped views, full audit
- [x] Loopback-proven over real JdkHttpTransport + HttpServer (PUT path/payload asserted)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 250, Failures: 0, Spotless clean (JDK21 on D:)
- [x] Signed policy pull landed Task 33 (below)
- [ ] NOT RUN: live SOC endpoint/TLS/auth, persistence/backoff scheduling/concurrency,
      pilot P-4 SOC-disconnect drill, datapath, RL06/RL07 (user HW/lab)

## Task 33 — Signed policy pull (branch `feat/policy-pull`)

- [x] SignedPolicyPullService: gate policy.pull before any fetch (denied = 0 transport calls +
      AUTH_DENIED audit) → envelope parse (malformed/Base64 → quarantine) → tenant binding check →
      MediaVerificationService verify (canonical stub payload policyId|version|action|indicatorRef|tenant;
      manifest/policy version binding documented as RL06 bundle-format gap) → lifecycle
      propose→review→approve→deploy; POLICY_PULLED audit on success only
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 257, Failures: 0, Spotless clean (JDK21 on D:)
- [x] Main composition root landed Task 34 (below)
- [x] Hashed session tokens landed Task 35 (below)
- [x] Persistent-store ADR proposed Task 36 (below)
- [ ] NOT RUN: live SOC bundle endpoint/TLS/signing custody (RL06), real bundle format,
      pilot pull-cycle, datapath, RL06/RL07 (user HW/lab)

## Task 36 — Persistent-store ADR proposal (branch `docs/store-adr`)

- [x] ADR-0010 Proposed-conditional: SQLite appliance-local primary (events + outbox pulled forward),
      PostgreSQL central transactional (RLS), OpenSearch derived-only projection, JSONL archive/spool;
      port-first sequence (EventRepository interface + SaveOutcome replacing count-delta dedupe,
      ingestion-seq ordering, TenantScope fail-closed) + contract suite spec (12 cases incl. fidelity/kill)
- [x] Evidence: docs validator OK exit 0 (doc-level only — State A paper)
- [ ] `[!]` ADR-0010 Accepted — user inputs: hybrid profile confirmation, eps/size envelope,
      retention legal basis + residency, backup cadence/RPO, pilot tenants, per-tenant triggers.
      Liquibase FSL trap and SQLite JDBC licence/native pin flagged TBD-verify at wiring.
- [ ] NOT RUN: any store implementation, contract suite against persistent impls, RL07 store evidence

## Task 35 — Hashed session-token storage (branch `feat/session-token-hashing`)

- [x] SessionService stores SHA-256 hex digests only (hash-keyed map, stored SessionRecord.sessionId
      is digest); create/rotate return raw-token copy exactly once; get/logout return hashed records;
      digest itself is not a usable credential (re-hash misses); duplicate errors show digest not raw
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 258, Failures: 0, Spotless clean (JDK21 on D:)
- [x] EventRepository port extraction landed Task 37 (below)
- [ ] NOT RUN: production token supplier entropy/TLS session wiring (RL06 + ADR-0005 acceptance),
      persistence of session store, RL06/RL07

## Task 37 — EventRepository port extraction (branch `feat/event-repository-port`)

- [x] domain EventRepository + SaveOutcome; InMemoryEventRepository implements it with identical
      validation/dedupe semantics (putIfAbsent, first-wins, insertion order, fail-closed reads);
      IngestionPipelineService dedupe now outcome-driven (count-delta race removed);
      ReportService depends on the port; assertSame→assertEquals replacements (C9-safe)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 259, Failures: 0, Spotless clean (JDK21 on D:)
- [x] SQLite impl landed Task 38 (below) — events persistence cases green at stub level
- [ ] NOT RUN: Postgres/OpenSearch implementations (ADR-0010 pending acceptance + RL03 sizing),
      kill-9/corruption suite, RL06/RL07

## Task 38 — SQLite event repository (branch `feat/sqlite-event-repository`)

- [x] SqliteEventRepository behind EventRepository port: WAL + synchronous FULL + busy_timeout,
      UNIQUE(tenant,source,sensor,vendor) dedupe (null-safe pre-check), ISO-text instants,
      seq ordering, close/reopen persistence; sqlite-jdbc 3.47.1.0 pinned (resolves on Central)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 264, Failures: 0, Spotless clean (JDK21 on D:)
- [x] Main wired to SQLite landed Task 39 (below)
- [ ] NOT RUN: kill-9/corruption/power-loss durability drills (RL07 R-series), backup/restore D6,
      Postgres/OpenSearch impls (ADR-0010 acceptance + RL03 sizing), RL06/RL07

## Task 39 — Main SQLite wiring (branch `feat/main-sqlite-wiring`)

- [x] Main demo now runs over temp-file SqliteEventRepository (try-with-resources close,
      best-effort db/-wal/-shm cleanup in finally; production DB path via config later per ADR-0010)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS (264 tests, Spotless clean);
      `java -jar` (JDK21) prints ingestion/promotion/incident/report lines exit 0,
      report sha256 prefix 72d81724dd0e unchanged through SQLite round-trip
- [x] Durable SQLite outbox landed Task 40 (below)
- [ ] NOT RUN: persistent-path config selection, kill-9/corruption drills, backup/restore D6,
      Postgres/OpenSearch impls, RL06/RL07 (user HW/lab)

## Task 40 — Durable SQLite outbox (branch `feat/sqlite-outbox`)

- [x] domain OutboxStore port (find/insert/update/queries, insertion order, fail-closed blanks);
      InMemoryOutboxStore stub impl; SqliteOutboxStore (WAL, synchronous FULL, UNIQUE(tenant,event),
      seq ordering, idempotent close); OutboxService refactored onto port (counter seeded from store,
      identical audit/signatures, store failure after send propagates)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 271, Failures: 0, Spotless clean (JDK21 on D:);
      service restart-survival test green (enqueue→close→reopen→flush→SENT, payload intact)
- [x] SQLite tenant store landed Task 41 (below)
- [ ] NOT RUN: kill-9/corruption drills on outbox, cross-instance atomicity proof, audit persistence
      (audit remains in-memory), event+outbox single-txn wiring, RL06/RL07 (user HW/lab)

## Task 41 — SQLite tenant store (branch `feat/sqlite-tenant-store`)

- [x] domain TenantStore port (findTenant/saveTenant upsert, findBindingByApplianceId/saveBinding,
      deleteBinding atomic remove, findAllTenants/findAllBindings insertion-ordered); InMemory +
      SqliteTenantStore (WAL, synchronous FULL, TEXT PKs, rowid ordering); TenantService refactored
      with identical signatures/validation/audit (audit still in-memory, documented)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 279, Failures: 0, Spotless clean (JDK21 on D:);
      restart test green (bind, close, reopen, rebind still rejected with original binding intact)
- [x] SQLite session store landed Task 42 (below)
- [ ] NOT RUN: kill-9/corruption drills, cross-process atomicity, audit persistence (ADR-0011 step),
      policy/enrolment/incident persistence, RL06/RL07 (user HW/lab)

## Task 42 — SQLite session store (branch `feat/sqlite-session-store`)

- [x] domain SessionStore port (findBySessionId/save upsert/deleteBySessionId, keys are SHA-256 digests);
      InMemory + SqliteSessionStore (WAL, synchronous FULL); SessionService refactored, signatures/
      messages/rotation semantics unchanged; no expiry-purge loop exists (per-record check in validate)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 286, Failures: 0, Spotless clean (JDK21 on D:);
      restart test green incl. DB-file scan (raw token absent, digest present), digest rejected as credential
- [x] SQLite policy store landed Task 43 (below)
- [ ] NOT RUN: kill-9/corruption drills, token entropy/TLS production wiring (RL06 + ADR-0005),
      enrolment/incident/audit persistence, RL06/RL07 (user HW/lab)

## Task 43 — SQLite policy store (branch `feat/sqlite-policy-store`)

- [x] domain PolicyStore port mirrors REAL service semantics discovered in code (policyId-keyed,
      deployed found by DEPLOYED state scan, single global previousDeployedId rollback pointer —
      no same-id multi-version redesign); InMemory + SqlitePolicyStore (WAL, composite PK
      (tenant,policy,version), singleton rollback-pointer table); service refactored identically
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 294, Failures: 0, Spotless clean (JDK21 on D:);
      restart test green (deploy p2 over p1, close/reopen, deployed intact, rollback swaps both ways)
- [x] SQLite enrolment store landed Task 44 (below)
- [ ] NOT RUN: multi-statement txn across deploy saves (crash mid-deploy could split pointer/state —
      precedent autocommit limitation), kill-9 drills, audit persistence, incident store, RL06/RL07

## Task 44 — SQLite enrolment store (branch `feat/sqlite-enrolment-store`)

- [x] domain EnrolmentStore port derived from actual map usage (get->findByEndpointId, put->save upsert
      incl. heartbeat, values->findAll, tenant filter->findByTenant; no delete ever used); InMemory +
      SqliteEnrolmentStore (WAL, endpoint_id PK, tenant_id indexed column); keying gap persisted as-is
      and documented in port javadoc; service refactored identically, audit still in-memory
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 302, Failures: 0, Spotless clean (JDK21 on D:);
      restart tests green (idempotent re-discovery, DEGRADED transition + heartbeat persisted)
- [x] SQLite incident store landed Task 45 (below)
- [ ] NOT RUN: per-tenant endpoint keying redesign (ADR-0010 gap), kill-9 drills, audit/scan
      persistence, RL06/RL07 (user HW/lab)

## Task 45 — SQLite incident store (branch `feat/sqlite-incident-store`)

- [x] domain IncidentStore port derived from actual usage (findByIncidentId global keying preserved,
      save upsert, findByTenant, countAll seeding inc-N ids like OutboxService); InMemory +
      SqliteIncidentStore (WAL, child tables incident_constituents/incident_reasons with position,
      delete+reinsert in one transaction per save — no stale rows, comma-bearing ids lossless)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 309, Failures: 0, Spotless clean (JDK21 on D:);
      restart tests green (create via PromotionService, transition across restart, inc-2 distinct)
- [x] SQLite scan-job store landed Task 46 (below)
- [ ] NOT RUN: kill-9/corruption drills, audit consolidation/persistence, RL06/RL07

## Task 46 — SQLite scan-job store (branch `feat/sqlite-scanjob-store`)

- [x] domain ScanJobStore port derived from actual usage (findByJobId global keying, save upsert,
      findAll, findByTenant, findByIdempotencyKey first-inserted global match preserving cross-tenant
      conflict semantics, countAll seeding scan-N ids); InMemory + SqliteScanJobStore (WAL, 9 scalar
      fields, no collection so single table); poll now durably saves RUNNING before runner (pre-existing
      stub semantics made durable; crash mid-poll leaves RUNNING — documented)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 316, Failures: 0, Spotless clean (JDK21 on D:);
      restart tests green (COMPLETED+result and QUEUED intact, dedup/conflict after restart, next id scan-3)
- [x] SQLite audit store landed Task 47 (below) — ADR-0010/0011 persistence sequence complete
- [ ] NOT RUN: kill-9/corruption drills, union audit read, quarantine persistence, RL06/RL07

## Task 47 — SQLite audit store (branch `feat/sqlite-audit-store`)

- [x] domain AuditStore append-only port (append/findAll/count; NO update/delete — D5 immutability);
      InMemory + SqliteAuditStore(Path, namespace) with allowlisted audit_<namespace> tables so one
      DB file hosts disjoint per-service trails (no action-name heuristics; future UNION consolidation
      documented, not built); 8 services migrated (Policy, Enrolment, Incident, Tenant, Report, Outbox,
      ExposureScan, SignedPolicyPull) with byte-identical auditTrail() behavior; ReportService report-id
      sequence seeded from auditStore.count() (gaps possible after denied audits; never restarts at 1)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 325, Failures: 0, Spotless clean (JDK21 on D:);
      prior "audit empty after restart" assertions replaced with trail-survives-restart equality
- [x] ADR-0011 proposed Task 48 (below)
- [ ] NOT RUN: kill-9/corruption drills on any store, cross-process atomicity, Main production wiring
      selection (still in-memory audit + temp events DB), Postgres/OpenSearch impls, RL06/RL07

## Task 48 — ADR-0011 transactional classes (branch `docs/adr-0011`)

- [x] ADR-0011 Proposed: nine ports + SQLite impls inventoried (Tasks 40–47); reviewer gaps recorded —
      Critical: event save + outbox enqueue not unified/not called from ingestion; High: action+audit
      non-atomic, policy deploy non-atomic/no single-DEPLOYED index, countAll ID seeding collisions,
      no encryption at rest, no backup/restore (D6), no schema versioning (D4), sqlite-jdbc pin below
      ADR-0010 floor, global keying on Policy/Incident/Enrolment/ScanJob, fragmented tenant-unscoped audit
- [x] Evidence: docs validator OK (doc-level State A); implementation evidence = Task 47 build (325 tests)
- [ ] `[!]` ADR-0011 Accepted — remediation plan/risk acceptance for §7 + ADR-0010 user inputs owed
- [ ] NOT RUN: kill-9 drills, backup/restore drill, migration drill, RL06/RL07 (user HW/lab)

## Task 49 — Go stack decision: ADR-0012 + migration plan (branch `docs/adr-0012-go-stack`)

Docs-only task (no code): records the user's 2026-12-19 Go decision and the port plan.

- [x] ADR-0012 Proposed (all ten FSA §10 fields): Go primary for Aegis Core control plane;
      supersedes ADR-0008 on acceptance; same repository; tests-as-spec; static CGO-free
      signed offline binary + systemd; ADR-0010/0011 store scope unchanged; reference-stack
      items (ClickHouse, NATS JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) explicitly NOT
      decided — each needs its own ADR/evaluation
- [x] `docs/go-migration-plan.md`: target Go layout mapping, slices M0–M4 with exit gates,
      Java freeze tag `archive/java-phase3`, ADR-0011 §7 gaps fixed in Go not ported
- [x] Updated `ARCHITECTURE.md` (stack paragraph, source tree, ADR table/planned list),
      `docs/stack-annex.md` (Go target commands labelled NOT RUN + Java legacy commands),
      ADR-0008 supersession note + ADR index, README status/quick start, CHANGELOG
- [x] Evidence: `python scripts/validate.py` exit 0 / zero ERROR (doc-level; Go scaffold
      evidence is recorded under Go migration M0 below)
- [x] ADR-0012 **Accepted (paper decision, 2026-12-19 — user “go”)**; ADR-0008 marked
      Superseded; M0 below unblocked
- [ ] NOT RUN: RL06/RL07 (user HW/lab)

## Go migration queue (ADR-0012; sequential, one slice at a time — plan in `docs/go-migration-plan.md`)

Baseline spec: 325 Java tests green at `993ab2a` (2026-12-17, ADR-0011 §9).

- [x] **M0** — ADR accepted; tag `archive/java-phase3` at `993ab2a`; Go 1.27.5 installed
      (SHA-256 verified) + `go.mod` (`go 1.27.5`, module `aegis-core`) + `go.sum` + skeleton
      (`cmd/aegis-core`, `internal/{domain,application,infrastructure/{adapters,persistence,stubs}}`);
      `.golangci.yml` + `.github/workflows/ci.yml` + modernc sqlite v1.64.0 smoke test.
      Evidence (2026-12-19, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
      `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
      (cmd/aegis-core + persistence modernc WAL smoke); `golangci-lint run` 0 issues;
      `govulncheck ./...` no vulnerabilities; `cyclonedx-gomod mod -test -json` SBOM
      CycloneDX 1.6 with 10 components; `CGO_ENABLED=0 go build -trimpath` runs exit 0;
      `python scripts/validate.py` OK.
      NOT RUN locally: `go test -race ./...` (needs gcc/cgo; wired in CI only); CI workflow
      not yet executed remotely.
      Open follow-ups: CI run evidence, modernc sqlite closure licence review (`S7`),
      `go mod vendor` decision, replace placeholder module path when org/holder decided
- [x] **M1** — first vertical slice: domain event types/ports → Suricata/Zeek/Wazuh parsers →
      normalization → event repo (in-memory + SQLite) → ingestion pipeline → correlation
      COR-1…4 → promotion + ported tests + golden-path core.
      Evidence (2026-12-19, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
      `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
      (108 top-level tests, 0 failures: cmd/aegis-core, application, adapters,
      persistence, stubs); `golangci-lint run` 0 issues; `govulncheck ./...`
      no vulnerabilities; `go build ./...` exit 0; `python scripts/validate.py` OK.
      NOT RUN locally: `go test -race ./...` (needs gcc/cgo; wired in CI only); CI workflow
      not yet executed remotely.
      Open follow-ups: CI run evidence, modernc sqlite closure licence review (`S7`),
      `go mod vendor` decision, replace placeholder module path when org/holder decided
- [x] **M2** — control services: policy lifecycle, threat intel, session (digest-only),
      incident, report, tenant, enrolment, exposure scan, media verification, log redaction,
      workflow simulator, config validator, health evaluator + ported tests (branch
      `feat/go-m2-control-services`).
      Evidence (2026-12-19, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
      `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
      (265 top-level tests, 0 failures: cmd/aegis-core 1, application 218, adapters 17,
      persistence 10, stubs 19); `golangci-lint run` 0 issues; `govulncheck ./...`
      no vulnerabilities; `go build ./...` exit 0; `python scripts/validate.py` OK.
      Golden path report SHA-256 prefix `72d81724dd0e` verified.
      NOT RUN locally: `go test -race ./...` (needs gcc/cgo; wired in CI only); CI workflow
      not yet executed remotely.
      Open follow-ups: CI run evidence, modernc sqlite closure licence review (`S7`),
      `go mod vendor` decision, replace placeholder module path when org/holder decided
- [x] **M3** — remaining 8 SQLite stores (outbox, tenant/binding, session, policy, enrolment,
      incident, scanjob, audit) + in-memory oracles/restart tests; OutboxService (retries,
      DEAD letter, unified event+outbox writer), SignedPolicyPullService, HTTP transport
      (5s connect/10s request, ≥400 error, trailing-slash join, loopback integration),
      MISP/OpenSearch fixture adapters (Wazuh covered by M1 parser), Main composition demo
      over single-file SQLite + static binary smoke; ADR-0011 §7 remediation in ADR-0011 §11
      (branch `feat/go-m3-persistence-adapters`).
      Evidence (2026-12-22, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
      `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
      (389 top-level tests, 0 failures: cmd/aegis-core 2, application 243, adapters 41,
      persistence 83, stubs 20); `golangci-lint run` 0 issues; `govulncheck ./...`
      no vulnerabilities; `CGO_ENABLED=0 go build -trimpath` binary runs exit 0 printing
      5 demo lines incl. `disposition=INCIDENT`, `state=CLOSED`, report SHA-256 prefix
      `72d81724dd0e`; `python scripts/validate.py` OK.
      Remediation landed: per-component `schema_migrations` (forward-only, newer-version
      refusal, drill test), unified event+outbox txn writer + `EnqueueAndStore`, DB-level
      single-DEPLOYED partial unique index, `VACUUM INTO` backup helper + test, audit
      BEFORE UPDATE/DELETE abort triggers, Main wiring events+incidents+two audit namespaces
      in one file. Residual decisions documented in ADR-0011 §11: per-tenant keying deferred
      to central-locus ADR, no app-level encryption (S8 open), no action+audit unit-of-work,
      ingestion does not auto-enqueue outbox, countAll-seeded id/audit hash-chain/FK/audit
      fragmentation residuals, kill-9/backup-restore/migration offline drills NOT RUN.
      NOT RUN locally: `go test -race ./...` (needs gcc/cgo; wired in CI only); CI workflow
      not yet executed remotely.
      Open follow-ups: CI run evidence, modernc sqlite closure licence review (`S7`),
      `go mod vendor` decision, replace placeholder module path when org/holder decided
- [x] **M4** — parity gate: ported test inventory mapped to 325 baseline, golden-path hash
      parity `72d81724dd0e`, docs Go-only, remove Maven/Java in one commit (tag survives),
      CHANGELOG + validator green (branch `feat/go-m4-parity-gate`).
      Inventory: `.orchestration/docs/go-parity-inventory.md` — 325/325 Java `@Test` methods
      across 42 classes at `archive/java-phase3` (`993ab2a`) map to existing Go tests
      (0 unmapped, 0 dropped, C9); 65 Go-only tests are additive; structural adaptations
      documented (null→zero value, typed errors, defensive copies, value-slice nil-event case).
      Golden-path parity: report SHA-256 prefix `72d81724dd0e` verified in
      `TestReportServiceHashAndContentAreStableAcrossGenerationsOverUnchangedData`,
      `TestGoldenPathFullLifecycleBlockedSuricataAndZeekConnCloseAsIncidentInPostureReport`,
      and the `cmd/aegis-core` demo (`report events=2 sha256=72d81724dd0e`).
      Retirement: `pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, `src/main/java`, `src/test/java`
      removed in one commit; untracked `dependency-reduced-pom.xml`/`target/` deleted
      locally; tag `archive/java-phase3` untouched. Docs updated Go-only
      (ARCHITECTURE source tree/README/stack-annex/docs index/ADR-0012 §9/CHANGELOG).
      Evidence (2026-12-22, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`, AFTER Java
      removal): `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
      (389 top-level tests, 0 failures: cmd/aegis-core 2, application 243, adapters 41,
      persistence 83, stubs 20); `golangci-lint run --timeout 10m` `0 issues.`;
      `govulncheck ./...` no vulnerabilities; CycloneDX 1.6 SBOM 10 components;
      `CGO_ENABLED=0 go build -trimpath` binary runs exit 0 printing 5 demo lines (no JVM);
      `python scripts/validate.py` OK (7 pre-existing placeholder warnings).
      NOT RUN locally: `go test -race ./...` (no gcc/cgo on Windows box; CI-only). CI not
      yet executed remotely, so the race exit gate is pending the remote workflow.
      Open follow-ups remain: CI run evidence, modernc sqlite closure licence review (`S7`),
      `go mod vendor` decision, placeholder module path, ADR-0011 §11 residual acceptance
      inputs (per-tenant keying, encryption at rest, offline drills).
- [ ] `[!]` Post-M4 (NOT in this migration): Postgres/OpenSearch impls, RL05 auth, component
      evaluations, any reference-stack additions each via their own ADR

## Task 34 — Main composition root (branch `feat/main-composition`)

- [x] Main wires parsers→normalization→repository→correlation→promotion→incident→report over
      synthetic fixtures (tenant-a, demo-admin, DemoIdentityPort stub-only); redacted INFO lines
      via LogRedactionService; MainSmokeTest asserts INCIDENT/CLOSED in captured stdout
- [x] Packaging fix (orchestrator review): maven-shade fat jar — plain jar failed at runtime with
      NoClassDefFoundError (Jackson) when Main began using parsers; shade 3.6.0 + manifest transformer
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS (257 tests); `java -jar` (JDK21) prints
      ingestion/promotion/incident/report lines exit 0, sha256=72d81724dd0e…
- [ ] NOT RUN: live SOC/datapath/HW flows (Main is stub demo only), pilot, RL06/RL07

## Task 28 — JDK HTTP transport + loopback integration (branch `feat/jdk-http-transport`)

- [x] JdkHttpTransport: baseUri joining (trailing slash stripped), injectable HttpClient,
      5s connect/10s request timeouts, JSON content-type with body, >=400 -> IllegalStateException,
      interrupt flag restored on InterruptedException
- [x] Loopback tests (127.0.0.1 ephemeral HttpServer): transport GET/PUT/500 handling;
      MISP fetch->refresh->lookup FRESH and OpenSearch index/search over real HTTP
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 220, Failures: 0, Spotless clean (JDK21 temp)
- [x] Ingestion pipeline landed Task 29 (below)
- [x] OWASP audit executed + Jackson CVE fix landed (below) — audit now CLEAN on 2.21.5
- [ ] NOT RUN: live vendor servers/TLS/auth (RL06 wiring + ADR-0005 gate), datapath, RL06/RL07

## Task 29b — OWASP audit first run + Jackson CVE upgrade (branch `fix/jackson-cve-upgrade`)

- [x] First `dependency-check:check` (446,665 NVD records primed): jackson-databind 2.17.2 flagged
      CVE-2026-54512 (High 8.1 PTV bypass; tree-only usage = not exploitable as-is) + 54513/14/15
- [x] Upgraded Jackson 2.17.2 → 2.21.4 (cleared 12/13/14; 54515 Medium remained) → **2.21.5** (patched);
      re-audit **CLEAN** (BUILD SUCCESS, no vulnerabilities), `./mvnw -B verify` green, SBOM regenerated
- [x] Note: first pasted key treated as exposed and rotated by user before use; key lives only in
      User-scope env `NVD_API_KEY`, never in git/pom/logs (plugin reads via nvdApiKeyEnvironmentVariable)

## Task 29 — Ingestion pipeline (branch `feat/ingestion-pipeline`)

- [x] IngestionPipelineService: per-source line ingestion parse→normalize→save with counted
      outcomes (stored/duplicates/quarantined + line indexes, invariant asserted), null/blank
      lines quarantined without escaping, BufferedReader overloads (UncheckedIOException unwrapped)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 226, Failures: 0, Spotless clean (JDK21 temp)
- [x] Golden-path integration test landed Task 30 (below)
- [ ] NOT RUN: real EVE/Zeek/Wazuh file tails at scale, live vendor servers, passing OWASP audit
      (NVD env still not set), datapath, RL06/RL07 (user HW/lab)

## Task 30 — Golden-path integration test (branch `feat/golden-path-test`)

- [x] GoldenPathIntegrationTest (test-only, no production changes): EVE blocked + Zeek same-tuple
      ingest → COR-2 one group → CORROBORATED_PREVENTED incident → full chain to CLOSED with exact
      audit sequence → posture report assertions; tenant-b negative companion (no cross-merge/report leak)
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 228, Failures: 0, Spotless clean (JDK21 temp)
- [ ] NOT RUN: real vendor shapes/servers (synthetic fixtures TBD-verify RL06), lab R7 V1-V9,
      passing OWASP audit (NVD env still not set), RL06/RL07 (user HW/lab)

## Task 27 — OpenSearch tenant-scoped indexing (branch `feat/opensearch-tenancy`)

- [x] indexForTenant sanitization (lowercase, [^a-z0-9-]->-, strip, aegis- prefix; blank/empty IAE);
      indexEvent PUTs /<index>/_doc/<eventId> with tenantId field; searchByFlowId(tenantId, flowId)
      POSTs bool filter (flowId + tenantId terms) to the tenant index; sanitization-collision limit documented
- [x] Evidence: `./mvnw -B verify` BUILD SUCCESS Tests run: 213, Failures: 0, Spotless clean (JDK21 temp)
- [ ] NOT RUN: live OpenSearch keyword mapping/index lifecycle (RL06), server honoring filters
      (TBD-verify at wiring), passing OWASP audit (NVD env), datapath, RL06/RL07

## Task 26 — Component evaluation plans (branch `docs/component-evaluations`)

- [x] `docs/component-evaluations.md`: per-candidate compat/perf/security/maintenance procedures +
      three independent wiring gates (legal/technical/RoE); Suricata mode-trigger bench plan,
      Zeek tap+3rdparty inventory gate, Wazuh split-surface pinning, OpenSearch SoR decision owed,
      MISP sync/tombstone/feed-vetting + AGPL counsel gate, scanner RoE/allow-list/egress-path
      decisions, Naabu zero-NPSL verification hard gate
- [x] Evidence: docs validator OK exit 0 (doc-level only — State A paper)
- [ ] `[!]` Execution blocked on user: target HW + thresholds freeze (G0), lab segment/endpoints,
      feed instances + licences, RoE signature, counsel reviews (Suricata/Wazuh/MISP bundling),
      ADR-0005 acceptance + overload ADR for live wiring. All E-* lab procedures NOT RUN.

## Task 50 — Guidelines v1.0 readiness + Engineering Foundation baseline (branches `docs/guidelines-framework-readiness` merged; `docs/task-50-foundation-baseline` drafts)

Milestone: make the LLM development framework, personas and skills able to carry the
Project Initialization Package v1.0 scope, then complete the Guidelines §24 foundation
baseline before more product code. Assessment + gap table: `docs/guidelines-readiness.md`.

- [x] Framework readiness audit vs Guidelines v1.0: understanding, confirmed requirements,
      unresolved §26 decisions, assumptions, doc/repo structure, dependency map, risks,
      recommended next objective recorded in `docs/guidelines-readiness.md`
- [x] Guidelines package preserved: `guidelines/FRESHSTART AEGIS.pdf` + text reading copy
      `docs/guidelines-v1-project-initialization.md`; referenced by AGENTS/README/ARCHITECTURE/TODO
- [x] Six project skills installed, registered and hash-pinned: `requirements-gate`,
      `adr-authoring`, `threat-model-fmea`, `go-core-dev`, `verification-evidence`,
      `release-licensing` (`.orchestration/skills/` + `skills-registry.md` + `skills-lock.json`)
- [x] Agent wiring updated: AGENTS.md, personas, engineering-standards, Cursor rule, PR template,
      `opencode.json` skills discovery (`./.orchestration/skills`)
- [x] Stale "stack not locked" statements corrected (Core stack = Go per ADR-0012; components
      remain unselected); Task 8 Go pin item refreshed
- [x] ADR template updated to the 13 Guidelines §2.3 fields; DOM-8 evidence statuses and
      DOM-9 no-invented-decisions added to RULES §0
- [x] Foundation seed artifacts created: `risk-register.md`, `requirements-traceability-matrix.md`,
      `test-evidence-template.md`, `prd-template.md`, `srs-template.md`
- [x] Evidence for the framework slice: `python scripts/validate.py` exit 0 (7 pre-existing
      warnings, 0 errors) after adding skill registry/lock/hash/discovery checks; skill lock hashes
      verified; docs-only slice — no Go code changed, Go M4 gate evidence remains below
- [~] PRD drafted from confirmed sources only (`docs/prd.md`, Draft/Proposed) — user approval pending
- [~] Initial SRS drafted with requirement IDs/verification (`docs/srs.md`, Draft/Proposed) — user approval pending
- [~] Baseline system/boundary threat model + FMEA drafted (`docs/system-threat-model.md`,
      Draft/Proposed; NOT accepted; owed boundary rows remain before live wiring)
- [~] Requirements traceability matrix expanded with PRD rows and SRS-F-001…019 /
      SRS-NFR-001…010 trace rows (`docs/requirements-traceability-matrix.md`);
      remaining RL/vendor/lab verification rows still open
- [~] Consolidated implementation roadmap/dependency map drafted (`docs/implementation-roadmap.md`,
      no invented dates; RL01–RL08, phases, gates) — user approval pending; architecture baseline
      remains `docs/ARCHITECTURE.md` pending approval snapshot
- [ ] Engineering Foundation acceptance review with user (all 13 Guidelines §24 items);
      `[!]` blocked on user approval + inputs listed in `guidelines-readiness.md` §3/§5
- [x] Remote CI race evidence observed for framework slice (2026-12-22: PR #1 run
      50957317345 and merged main push run 50957642909, `verify` success incl.
      `go test -race ./...`, govulncheck, SBOM, validator)
- [ ] NOT RUN: any hardware/lab evidence (RL06/RL07); local race run still unavailable (no gcc)

## Open unknowns / blocked items (never guess)

| Item | Why unknown | Unblocked by |
| --- | --- | --- |
| Security contact, owner handle, copyright holder, project licence intent | User-supplied facts; not in FSA-RD-001 | User input |
| ADR-0001 approval (validator identity) | Proposed on branch, pending user approval | User approves merge |
| OS distro/arch, bundle format, signing custody | ADR-0012 Accepted (Go target supersedes ADR-0008); RL03 HW inputs pending; JVM footprint check obsolete | M0 pins landed; RL03 worksheet + RL06 media design |
| Shortcut reference-stack items (ClickHouse, NATS JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) | Not in this repo's ADRs yet; screenshot suggestion only — Go decision does not adopt them | Separate ADR/evaluation each (DOM-5) + user decision |
| Auth model, identity system of record, roles/RBAC | No FSA decision; topics only (§8 #5) | RL05 ADR (tenant ops RL08) |
| Data stores, event schema, retention, conflict policy, asset system of record | FSA silent / candidate-only | RL04 + ADRs |
| L2 vs L3, inline mode, HW, bypass/watchdog/HA, fail-mode default | Research questions (§8 #1–4) | RL02/RL03 ADR + RL07 lab logs |
| Event-pipeline overload/backpressure/loss policy | Undefined in FSA (§8 #2) | ADR + overload test evidence |
| Policy/ruleset distribution, signing, keep-last-good on bad load | Undefined; `.env` insufficient | RL06 design + ADR |
| Evidence-storage convention (raw logs/pcaps outside git; `.gitignore` has no pcap rule) | Convention must be agreed before RL02 | Small decision task pre-T2 |
| ~~ADR template lacks FSA §10 fields~~ | Resolved 2026-12-22: ADR template now carries the 13 Guidelines §2.3 fields (superset of FSA §10); ADRs 0001–0012 grandfathered until touched | Done (Task 50) |
| Engineering-foundation artifacts missing/partial (PRD, SRS, baseline threat model, full RTM, consolidated roadmap) | Guidelines §24 acceptance items; see `docs/guidelines-readiness.md` §5 | Task 50 + user approval |
| Milestone dates, HW SKUs, numeric thresholds | Not stated in FSA; user calendar/HW | User input |

## Open bugs

| Bug ID | Severity | Description | Status |
| --- | --- | --- | --- |
| — | — | None yet | — |

## Decisions log

| Date | Decision | Persona | Rationale |
| --- | --- | --- | --- |
| 2026-12-15 | Adopt `universal-dev` template in place as FreshStart Aegis control plane; preserve FSA-RD-001 at `docs/FSA-RD-001.md` | PM/Orchestrator | User direction: modify the dev template from FSA-RD-001 scope/research |
| 2026-12-15 | ADR-0001 (Proposed): narrowly allow project identity + candidate names in validator | ARCHITECT/PLANNER → Orchestrator | Only reconciliation of "fill placeholders" + "zero ERRORs"; branch pending user approval |
| 2026-12-15 | Two-plane architecture (data packet path vs management/control layers); RULES §0 scopes S3/A6/D1 | ARCHITECT | Template linear web flow cannot describe inline verdict path |
| 2026-12-15 | ADR-0002 Proposed: L2 + AF_PACKET as RL07 evaluation baseline only; no fail-mode default, HW, or threshold selected | ARCHITECT (REVIEWER+QA reviewed) | Plug-and-play/topology fit; conditional triggers + V1–V9 NOT RUN pending user inputs + lab |
| 2026-12-15 | ADR-0002 Accepted (paper decision only, unvalidated); inputs deferred to RL03/04/07 | User (Architect proposal) | "accept, and lets move forward" — acceptance changes paper status, not evidence status (DOM-4) |
| 2026-12-15 | ADR-0003 Proposed/provisional: HW classes + requirements/sizing/threshold/FMEA/B-R plan; no SKU/threshold/fail-default | ARCHITECT (REVIEWER+QA reviewed) | RL03 paper packet State A; selection blocked on user HW/envelope inputs + RL07 bench |
| 2026-12-15 | ADR-0004 Proposed: candidate placement, schema v0.1, deterministic correlation, cache-aside TI, stub enrolment, overload proposal | ARCHITECT (REVIEWER+QA reviewed) | RL04 paper packet State A; no vendor selected, live auth gated RL05, all C/L tests NOT RUN |
| 2026-12-15 | ADR-0005 Proposed: hybrid auth (conditional), Core identity SoR, encryption/signed-update designs, compliance register + SBOM gates | ARCHITECT (REVIEWER+QA reviewed) | RL05 paper packet State A; ⚠ proprietary-vs-MIT licence conflict flagged for legal; live auth blocked until Accepted |
| 2026-12-15 | Initial Product Security Decisions recorded: both segments, local+Entra/Google SSO, offline-first local auth, proprietary intent, 365d retention, exception authority, vault breakglass | User | Resolves ADR-0005 segment/IdP/offline/licence-intent/retention [U-DECISION]s; holder/contact/org names still TBD |
| 2026-12-15 | ADR-0006 Proposed: S0–S11 plug-and-play workflow, signed offline media primary, no default policy/fail-mode, factory-reset proposal | ARCHITECT (REVIEWER+QA reviewed) | RL06 paper packet State A; completion blocked on user HW install logs + ADR-0005 acceptance for live identity |
| 2026-12-15 | ADR-0007 Proposed shell + RL07 master plan: 69 IDs consolidated Stages 0–10/G0–G9, freeze+manifest protocols, reopen rules | QA (ARCHITECT+REVIEWER reviewed) | RL07 plan State A; all tests NOT RUN pending user HW/lab/thresholds; gaps #7/#10 carried open |
| 2026-12-15 | ADR-0008 Proposed: Go primary conditional / Rust flip on proven team depth / C++ excluded for Core; signed Linux bundle | ARCHITECT+DEVELOPER+REVIEWER/QA | FSA §4 is candidates-only (no locked stack); acceptance blocked on user team/asset/hiring answers |
| 2026-12-15 | Stack inputs: Java strongest + enterprise-grade → ADR-0008 primary flipped to Java/Kotlin (Go fallback) | User | Flip rule executed per ADR-0008 §10; explicit acceptance + RL03 footprint check remain |
| 2026-12-15 | ADR-0008 Accepted (paper): Java 21 LTS/Maven stack locked, annex commands filled, Go fallback recorded | User (“go accept”) | Phase-3 stub build unblocked; skeleton pins exact versions next |
| 2026-12-15 | ADR-0009 Proposed: (d)+(a) hybrid tenancy, tenantId reserved now, outbound-only SOC, candidate→confirmed incidents | ARCHITECT+PM/QA+REVIEWER | RL08 paper packet State A (last research line); acceptance blocked on pilot/role/residency decisions |
| 2026-12-19 | **User directs Core stack switch Java 21 → Go** (reference stack shown: Go backend, TypeScript web UI, Suricata/Zeek/Wazuh/MISP, NATS JetStream, PostgreSQL, ClickHouse, OCSF, OpenTelemetry, Docker+systemd; only Go adopted now) | User + ARCHITECT | Go better fits appliance footprint, concurrency and static signed bundle; Go was ADR-0008's recorded fallback |
| 2026-12-19 | ADR-0012 Proposed: Go primary, same-repo clean rewrite, tests-as-spec, slices M0–M4; ADR-0008 superseded on acceptance; stack-annex/ARCHITECTURE/README updated; no code written | ARCHITECT | User chose “ADR-0012 + migration plan”; reference-stack additions deferred to their own ADRs; Go commands NOT RUN until M0 |
| 2026-12-19 | ADR-0012 **Accepted (paper decision, 2026-12-19)** — user “go”; ADR-0008 Superseded; M0 scaffold unblocked | User | Paper acceptance only; Go code/tooling evidence still owed via M0–M4 |
| 2026-12-19 | M0–M4 migration queue added; Java 21 skeleton frozen as legacy reference (tag `archive/java-phase3` at M0) | PM/ARCHITECT | Preserve 325-test behavioural oracle + history; remove Java only after parity gate (C9/DOM-4) |
| 2026-12-19 | Go M0 pins: Go 1.27.5, module `aegis-core` (placeholder), modernc.org/sqlite v1.64.0, golangci-lint v2.16.0, govulncheck v1.11.0, cyclonedx-gomod v1.12.0; `archive/java-phase3` tag created; scaffold + CI workflow landed | DEVELOPER+ARCHITECT | Local gates green on Windows; `go test -race` CI-only (no gcc locally); M1 not started |
| 2026-12-22 | Go M0–M4 landed (M1 event slice, M2 control services, M3 persistence/adapters/demo, M4 parity gate); Java 21 skeleton retired in one commit, tag `archive/java-phase3` kept | DEVELOPER | Local gates green: 389 Go tests 0 failures, 325/325 Java tests mapped, golden-path SHA-256 `72d81724dd0e`, static CGO-free binary runs without JVM; `go test -race` CI-only, CI not yet executed remotely |
| 2026-12-22 | Adopt Project Initialization Package v1.0 as governing scope input alongside FSA-RD-001; framework readiness audit + six project skills + 13-field ADR template + DOM-8/DOM-9 + validator skill checks (Task 50) | ARCHITECT/PM (user “go”) | Closes framework usability gaps; product capability claims unchanged; no new §26 decision locked (Go Core remains ADR-0012); Task 50 foundation documents still need user approval |
| 2026-12-22 | Add risk register + RTM seeds and PRD/SRS/test-evidence templates; no invented thresholds/owners/scores | PM/QA | Guidelines §24 items 8/10 seeded with sources; open items stay `[!]`/Unknown-TODO |
| 2026-12-22 | Task 50 foundation drafts: PRD, SRS, baseline threat model + FMEA, implementation roadmap; RTM expanded; remote PR CI race evidence recorded | ARCHITECT/PM/QA | Draft/Proposed only — user approval still required; no product capability claim; no invented dates/thresholds |
