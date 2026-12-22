# Software Requirements Specification (SRS) — FreshStart Aegis

```text
PURPOSE: Initial SRS candidate for the Aegis Core/control-plane and appliance software scope
         (Guidelines v1.0 §24 item 2).
STATUS:  Draft / Proposed — requires user approval; not an approved baseline yet.
SOURCE:  docs/FSA-RD-001.md; Guidelines v1.0; PRD docs/prd.md; Accepted ADRs; recorded user decisions.
TRACE:   Every requirement names its source, decision/ADR, implementation/task and verification.
NOTE:    Testable requirements only. Thresholds/versions/topology remain Unknown-TODO until
         RL03/RL07 freeze them; do not invent values (RULES DOM-9).
```

## 1. Scope and system context

Aegis is a two-plane system (`ARCHITECTURE.md`):

- **Data plane:** untrusted inline traffic; forwarding, inspection and silent-discard verdicts
  (candidate Suricata; L2+AF_PACKET is an evaluation baseline only). No UI or request/response
  flow in this plane.
- **Management/control plane:** operator/SOC APIs and workflows, Core services, persistence,
  adapters and future UI. Template layering applies here.

External interfaces are candidates until selected: Wazuh, OpenSearch, Suricata, Zeek, MISP,
Amass, Nuclei, Naabu. Core adapters use project-owned ports (RULES A5) and must not treat
synthetic fixtures as vendor validation.

## 2. Functional requirements

| Req ID | Requirement (shall…) | Source | Decision / ADR | Implementation / task | Verification | Status |
| --- | --- | --- | --- | --- | --- | --- |
| SRS-F-001 | Normalize supported vendor events into a versioned `NormalizedEvent` schema, preserving source identity and disposition semantics. | FSA §8 #6; PRD-001/006 | ADR-0004 Proposed | Go normalization + parser adapters | Unit/golden-path tests (`go test`); vendor-shape TBD-verify RL06 | Implemented (control plane); unit-tested |
| SRS-F-002 | Deduplicate and quarantine malformed events without crashing the collector; malformed input is rejected/quarantined, never silently converted to success. | FSA §8 #6; RULES D1/S3 | ADR-0004 Proposed | Go ingestion/quarantine services | Unit tests + failure fixtures | Implemented (control plane); unit-tested |
| SRS-F-003 | Correlate events deterministically into flow/correlation groups with a documented key, and promote confirmed incidents with auditable transitions. | FSA §8 #6; PRD-006 | ADR-0004 Proposed | Go correlation/promotion services | Unit/golden-path tests; COR-1…4 | Implemented (control plane); unit-tested |
| SRS-F-004 | Support policy lifecycle: propose → review → exception → deploy → verify-loaded → rollback, with authorization and audit. | FSA §6.1; PRD-005/013 | ADR-0004/0005 Proposed | Go policy service/store; workflow simulator | Unit tests; lab policy lifecycle RL07 | Implemented (control-plane stubs); lab NOT RUN |
| SRS-F-005 | Evaluate policy to allow / silently discard / detect-only; when the sensor is unavailable, surface `sensorUnavailable` distinctly and let the configured fail-mode decide. | FSA §6.1/§6.3; PRD-005/007 | ADR-0002/0003/0004 | Domain decision types + health evaluator | Unit tests; V2/V8/R1–R5 lab | Implemented (control-plane types/stubs); lab NOT RUN |
| SRS-F-006 | Record internal events for discarded traffic, including configured packet/flow metadata, and notify authorized SOC personnel; no external RST/ICMP for silent-drop policy. | FSA §6.1; PRD-005 | ADR-0002/0004 | Event/audit stores + notification contract | V2/V3/V4 lab; audit tests | Partial — control-plane records; data plane NOT RUN |
| SRS-F-007 | Distinguish detected / prevented / allowed / unresolved-suspicious / confirmed-incident activity in stored and reported data. | FSA §6.2; PRD-006 | ADR-0004 | Domain dispositions + reporting | Unit/golden-path tests; RL07 V3 | Implemented (control plane); unit-tested |
| SRS-F-008 | Fetch/cache threat intelligence with provenance, timestamps, TTL/staleness flags and tenant/feed scope; feeds cannot directly authorise a verdict. | FSA §2.7/§8 #8; PRD-010 | ADR-0004 Proposed | Go TI service + fixture adapter | Unit tests; feed/licence evidence RL04/RL05 | Implemented (fixture/control plane); providers NOT selected |
| SRS-F-009 | Provide an enrolment contract for endpoint agents with identity verification, lifecycle states and duplicate-conflict handling. | FSA §8 #5; PRD-012 | ADR-0004/0006 Proposed | Go enrolment service/store | Contract tests; RL06 lab enrolment | Implemented (control plane); lab NOT RUN |
| SRS-F-010 | Submit authorized exposure scans asynchronously and expose idempotent status/results; enforce rules-of-engagement/allow-lists. | FSA §4/§8 #9; PRD-011 | ADR-0004/0005 Proposed | Go scan-job service/store | Unit tests; RoE/live scan NOT RUN | Implemented (control plane); live scanning NOT RUN |
| SRS-F-011 | Record security-relevant actions in an append-only audit trail with actor, action, target, time and outcome; audit must not be silently lost. | FSA §9.4/§10; PRD-017 | ADR-0011 | Go audit store + DB triggers | Unit tests; RL07 LT-7/ST-3 | Implemented (SQLite); lab/offline drills NOT RUN |
| SRS-F-012 | Provide tenant-scope parameters on records/ports so future multi-tenant operation does not require a schema break; single-tenant value initially unless confirmed otherwise. | FSA §11; PRD-016 | ADR-0009/0010 Proposed | Go tenant-scoped services/stores | Unit/tenant-negative tests; RL08 pilot NOT RUN | Implemented (control-plane baseline); operation future |
| SRS-F-013 | Provide an identity port with authenticate/authorize operations; deny by default with a stub adapter until ADR-0005 is accepted. | FSA §9.4; PRD-018 | ADR-0005 Proposed | Stub identity port/adapters | ST-1…ST-6; LT-1/2/3 lab | Stub implemented; live auth NOT RUN |
| SRS-F-014 | Validate configuration at startup (MTU/mode/collision/secret/schema checks) and fail fast with actionable, non-secret error messages. | FSA §3.3/§6.3; PRD-003/007 | ADR-0006 Proposed | Go config validator/health evaluator | Unit tests; RL06 P3/HW-01…10 | Implemented (control plane); HW NOT RUN |
| SRS-F-015 | Verify signed policy/media/update artefacts before activation; reject tamper, downgrade and tenant mismatch; preserve rollback. | FSA §7.5/§9.4; PRD-013/019 | ADR-0005/0006 Proposed | Go signed-policy/media services | Unit tests; LT-4 lab | Implemented (verification stubs); lab NOT RUN |
| SRS-F-016 | Expose health/readiness signals for management plane, forwarding, inspection, ruleset version, event pipeline, bypass/watchdog and thermal state where available; `process up` is not “inspecting”. | FSA §6.3/§8 #4; PRD-007/013 | ADR-0002/0003/0006 | Go health evaluator/status types | Unit tests; RL03/RL07 B/R/HW | Implemented (evaluator); HW signals NOT RUN |
| SRS-F-017 | Adapt candidate vendor sources behind ports without making the domain depend on vendor SDKs; unsupported/malformed shapes are quarantined and flagged. | FSA §4.1; PRD-008 | ADR-0004/0012 | Fixture adapters + ports | Unit/contract tests; vendor-live TBD-verify | Implemented (synthetic fixtures); live NOT RUN |
| SRS-F-018 | Support backup/restore of the local store with integrity verification and documented restore procedure. | FSA §9.4; PRD-013 | ADR-0011 | SQLite `VACUUM INTO` backup + tests | Unit tests; offline restore drill NOT RUN | Implemented (backup API); drill NOT RUN |
| SRS-F-019 | Support containment/response actions only through authorized, audited workflows with a defined rollback/expiry path; no unreviewed automated action on production traffic. | FSA §2.9/§5; PRD-014 | ADR-0004/0005 Proposed | Response/audit contracts; no live action path | Unit/contract tests; lab/pilot NOT RUN | Proposed — contracts only |

## 3. Non-functional requirements

| Req ID | Category | Requirement / acceptance | Source / threshold status | Verification |
| --- | --- | --- | --- | --- |
| SRS-NFR-001 | Performance | Inline forwarding/inspection must meet the frozen envelope for the named hardware, NIC, MTU, VLAN and traffic mix; no claim before RL07. | FSA §8 #1–3; thresholds **Unknown-TODO** (RL03/RL07 freeze) | B/R/V tests on target HW |
| SRS-NFR-002 | Reliability | Failure behaviour is configurable (no default); power/link/crash/bypass/watchdog/HA/recovery are tested; degraded state is visible, never green. | FSA §6.3; DOM-3; ADR-0003 Proposed | R1–R7/V8/V9; HW tests |
| SRS-NFR-003 | Security | Authenticate/authorize server-side; least privilege; validate at boundaries; encrypt management/enrolment/ingestion/feed/index paths and at rest where required; signed updates; no secrets in VCS/logs. | FSA §9.4; RULES S1–S8; ADR-0005 Proposed | ST/LT tests; threat model + FMEA |
| SRS-NFR-004 | Operability | Installation, first boot, configuration, health checks and update/rollback are repeatable and observable; offline operation supported. | FSA §3.3/§11; ADR-0006 Proposed | RL06 P3/HW-01…10 |
| SRS-NFR-005 | Retention | 365-day target (90 days searchable + archival, configurable); legal basis per jurisdiction TBD. | User decision 2026-12-15 | Retention tests; legal review |
| SRS-NFR-006 | Tenancy | Design records/ports for tenant scope without breaking single-tenant operation; cross-tenant correlation prohibited unless RL08 authorizes. | FSA §11; DOM-7; ADR-0009 Proposed | Tenant-negative tests; RL08 pilot |
| SRS-NFR-007 | Licensing | SBOM maintained; dependency/component licences and redistribution obligations reviewed; proprietary intent for original code. | FSA §7.5; RULES S7 | SBOM/govulncheck/licence review |
| SRS-NFR-008 | Compatibility | Supported OS/NIC/topology/versions are explicit per release; no blanket compatibility claim. | FSA §8 #1–3; Unknown-TODO | RL03/RL06/RL07 evidence |
| SRS-NFR-009 | Availability/HA | HA/failover requirements and mechanism are undecided; no availability target is claimed. | FSA §6.3/§11; ADR-0003 Proposed | RL03/RL07 |
| SRS-NFR-010 | Maintainability | Domain is framework-free; dependencies point inward; contracts are versioned; tests ship with changes; evidence recorded. | RULES A1–A5/C9; PRD-017 | Review + CI gates |

## 4. External interfaces and data

- **Event schema:** `NormalizedEvent` v0.1 (ADR-0004, Proposed); vendor mappings TBD-verify.
- **Ports:** policy, event, indicator, audit, identity, enrolment, scan, health, outbox. Names
  are contracts; storage choices remain ADR-0010 Proposed.
- **Trust boundaries:** see `system-threat-model.md`; live-boundary implementation requires an
  accepted boundary threat model + FMEA (RULES S6).
- **Failure/degradation:** DOM-3 configurable; control-plane invalid input fails closed (S3);
  no silent event loss (D1/D2).
- **Encrypted traffic:** metadata/endpoint/authorized selective inspection only; no TLS
  interception/MITM proposed (DOM-6).

## 5. Verification approach

Test categories (Guidelines §22): software, network, security, reliability, operational. Every
record states preconditions, environment, procedure, expected result (with threshold source),
actual result, evidence and pass/fail (`test-evidence-template.md`). Evidence status uses
RULES DOM-8; hardware/lab claims require user-supplied logs (RL07).

Current evidence: Go Core M0–M4 local gates and remote CI (`go test -race`) passed on
2026-12-22; 325/325 Java baseline behaviours mapped. Data-plane, vendor-live, hardware,
installation, failure-injection, performance and SOC pilot tests remain **NOT RUN**.

## 6. Approval and change control

- **Status:** Draft / Proposed. Approved by: TBD. Date: TBD.
- **Change rule:** update PRD/SRS/RTM + CHANGELOG; significant changes need an ADR and user
  approval. Do not mark an SRS requirement Implemented/Verified beyond its evidence.
