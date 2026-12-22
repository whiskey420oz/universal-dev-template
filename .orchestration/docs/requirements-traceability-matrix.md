# Requirements Traceability Matrix — FreshStart Aegis

```text
PURPOSE: Connect every product requirement to an architectural decision, implementation/task, verification and evidence status (FSA-RD-001 s9.1; Guidelines v1.0 s24 item 10).
READ WHEN: Planning, design, implementation, QA sign-off, release review, or scope change.
STATUS:  SEED + Task 50 product/SRS rows (2026-12-22). Covers confirmed baseline requirements,
         major RL contracts, the draft PRD requirement set and the SRS-F/NFR trace rows.
         Some RL/vendor/lab verification rows remain open; an incomplete RTM is itself an
         open gap (R-13). PRD/SRS remain Draft/Proposed pending user approval.
LEGEND:  Status uses RULES DOM-8 labels; "Lab NOT RUN" means no hardware/lab evidence exists.
```

## Core product requirements

| Req ID | Requirement (source) | Decision / ADR | Implementation / task | Verification procedure | Status / evidence |
| --- | --- | --- | --- | --- | --- |
| FSA-NET-STD-001 / DOM-1 | Silent Threat Discard: no deliberate TCP RST/ICMP rejection; packet must not reach protected network; event remains visible; exceptions/rollback; no undetectability claim (FSA s6.1; Guidelines s9) | ADR-0002 (evaluation baseline, paper); ADR-0004 (event contracts, Proposed) | Data plane not implemented; control-plane types/tests exist | RL07 V1-V9; policy lifecycle tests; lab silent-discard test | Proposed / Lab NOT RUN |
| DOM-2 | Internal visibility: distinguish detected/prevented/allowed/unresolved/incident; no internal evidence loss (FSA s6.2) | ADR-0004 Proposed; `NormalizedEvent` schema v0.1 | Go domain disposition + normalization/correlation/promotion services (`internal/application`) | Go unit/golden-path tests (`go test -count=1 ./...`) | Implemented (control-plane stubs) / unit verified; lab NOT RUN |
| DOM-3 / FSA-REL-001 | Failure policy configurable (no default); investigate bypass, watchdog, power/link/crash, HA, recovery (FSA s6.3; Guidelines s11) | ADR-0002 Accepted (paper, unvalidated); ADR-0003 Proposed | Health evaluator/workflow simulator stubs in Go; data-plane/failover not built | RL03 B1-B5/R1-R7; RL07 subset; final fail-mode ADR | Proposed / Lab NOT RUN |
| DOM-4 | Evidence gate: no completion without real test evidence, limitations and ADR (FSA s10; Guidelines s2.5/s22/s24) | RULES s0; engineering-standards; ADR template | Skills `verification-evidence`, `requirements-gate`; test-evidence template; TODO evidence rule | `python scripts/validate.py`; QA sign-off R5; TODO logs | Implemented in framework; per-task evidence required |
| DOM-5 | Candidates are not selected; evaluate compatibility/performance/security/maintenance/licensing (FSA s4/s8; Guidelines s18) | ADR-0001; component-evaluations; licence-register | Go parsers/fixture adapters are A5 adapters, synthetic shapes only | Per-component evaluation plan; user lab logs; licence review | Proposed; components NOT evaluated/unwired |
| DOM-6 | Encrypted traffic: never claim full payload inspection; evaluate metadata/endpoint/authorized inspection (FSA s8 #7) | ADR-0005 Proposed; RL05 packet | No implementation; open research input | RL05 documentation; architecture decision when inputs supplied | Unknown / NOT RUN |
| DOM-7 | Future managed SOC/multi-customer not assumed as current scope (FSA s11; Guidelines s16) | ADR-0009 Proposed; RL08 packet | Go tenant lifecycle/report/outbox services (baseline parity); no live multi-tenant store | CT-T3/T4 + pilot P-1..P-5 when authorised | Proposed / pilot NOT RUN |
| DOM-8 | Evidence status labels used for every claim (Guidelines s2.5) | RULES s0; engineering-standards | AGENTS, personas, skills, PR template; validator checks | Review gate; skill `verification-evidence` | Implemented in framework |
| DOM-9 | No invented accepted decisions; Guidelines s26 items stay open unless accepted by ADR | RULES s0; ARCHITECTURE.md; TODO | requirements-gate skill; ADR 13-field template | Review against Guidelines s26 and ADR register | Implemented in framework |
| FSA-RD-001 s2 / s5 | Product objectives and eight Aegis modules (Core, Network Intelligence, Threat Defense, Threat Intelligence, Exposure Intelligence, Security Operations, Response, Management) | ARCHITECTURE two-plane model; ADR-0002 Accepted (paper); ADR-0004/0009 Proposed | Only Aegis Core control-plane skeleton exists (Go M0-M4); no datapath/UI/vendor live wiring | Roadmap + component evaluations; never claim modules delivered from Core stubs | Partial — Core control plane implemented (stubs) |
| Guidelines s25 FSA-001..011 | Confirmed product decisions (name, unified platform, physical appliance, placement, not firewall replacement, plug-and-play objective, STD, internal logging, managed SOC future, reuse OSS, proprietary integration) | FSA-RD-001; ARCHITECTURE.md; ADR-0001..0012 | Framework governance/docs; Go control-plane skeleton | Readiness audit `docs/guidelines-readiness.md` | Accepted (Guidelines §25); implementation partial |

## Product requirements (PRD/SRS baseline drafts)

PRD source: `prd.md`; SRS source: `srs.md`. Status remains Draft/Proposed until user approval.

| Req ID | Requirement (short) | SRS | Decision / ADR | Verification | Status / evidence |
| --- | --- | --- | --- | --- | --- |
| PRD-001 | One integrated network-defense + SOC platform | SRS-F-001..019, NFR-010 | ARCHITECTURE two-plane; ADR-0004/0012 | Architecture review; module coverage | Accepted (Guidelines §25 FSA-002); Core control plane only |
| PRD-002 | Physical inline appliance, behind firewall, not replacement | SRS-F-005/006, NFR-001/008 | ADR-0002 Accepted (paper, unvalidated)/ADR-0003 Proposed | RL07 V/B + HW tests | Accepted requirement (Guidelines §25 FSA-003/004/005); hardware/topology Unknown-TODO |
| PRD-003 | Plug-and-play deployment objective | SRS-F-014/015, NFR-004 | ADR-0006 Proposed | P3/HW-01…10 | Accepted requirement (Guidelines §25 FSA-006); HW NOT RUN |
| PRD-004 | Inline inspection/forwarding | SRS-F-005, NFR-001 | ADR-0002 Accepted (paper, unvalidated) | V1/V4/V7/HW-04 | Proposed paper baseline / NOT RUN |
| PRD-005 | Silent Threat Discard + internal record/exceptions | SRS-F-005/006 | ADR-0002 Accepted (paper); ADR-0004 Proposed; DOM-1 | V2/V3/V4 + policy lifecycle | Accepted requirement (Guidelines §25 FSA-007); lab NOT RUN |
| PRD-006 | Internal visibility dispositions | SRS-F-007 | ADR-0004 Proposed | Unit/golden-path; V3/L tests | Accepted requirement (Guidelines §25 FSA-008); Implemented (control plane); lab NOT RUN |
| PRD-007 | Configurable failure handling (no default) | SRS-F-005/016, NFR-002/009 | ADR-0003 Proposed; DOM-3 | R1–R7/V8/V9 | Accepted requirement (FSA §6.3); decision/lab NOT RUN |
| PRD-008 | Reuse OSS; proprietary integration | SRS-F-017 | DOM-5; component-evaluations | Per-component evaluation + licence review | Accepted principle (Guidelines §25 FSA-010/011); evaluations NOT RUN |
| PRD-009 | Eight product modules | Module table in `prd.md` | ARCHITECTURE; ADR-0004/0009 Proposed | Roadmap/architecture review | Accepted scope (FSA §5); partial — Core control plane only |
| PRD-010 | Threat intelligence with provenance/staleness | SRS-F-008 | ADR-0004 Proposed | Unit/feed tests; provider/licence review | Implemented (fixture); providers open |
| PRD-011 | Authorized exposure intelligence | SRS-F-010 | ADR-0004/0005 Proposed | Unit tests; RoE/live scan NOT RUN | Implemented (stub); live NOT RUN |
| PRD-012 | Endpoint telemetry/enrolment | SRS-F-009 | ADR-0004/0006 Proposed | ST-6/LT-2/RL06 | Implemented (contract); lab NOT RUN |
| PRD-013 | Unified management/config/updates | SRS-F-014/015/018 | ADR-0005/0006 Proposed | Unit tests; P3/HW/LT-4 | Implemented (stubs); lab NOT RUN |
| PRD-014 | Authorized automated response | SRS-F-019 | ADR-0004/0005 Proposed | Contract/unit tests; pilot NOT RUN | Proposed — contracts only |
| PRD-015 | 365-day retention target (90d searchable + archive, configurable) | SRS-NFR-005 | User decision 2026-12-15 | Retention tests; legal review | Accepted (recorded user decision); enforcement/legal open |
| PRD-016 | Future managed SOC/multi-customer (not current operation) | SRS-F-012, NFR-006 | ADR-0009 Proposed; DOM-7 | RL08 pilot P-1…P-5 | Proposed / NOT RUN |
| PRD-017 | Evidence-based engineering + 13-field ADRs + test records | SRS-NFR-010 | RULES DOM-4/DOM-8; ADR template | Validator, CI, QA gate, RTM | Implemented in framework |
| PRD-018 | Local + optional SSO auth; offline local auth | SRS-F-013 | ADR-0005 Proposed | ST-1…ST-6/LT-1…LT-3 | Stub only; live NOT RUN |
| PRD-019 | Proprietary original code + OSS licence/SBOM review | SRS-NFR-007 | RULES S7; ADR-0005/RL05 | SBOM/govulncheck/licence review | Accepted intent (Guidelines §27/user decision); review owed (R-10) |

### SRS functional requirements (draft baseline)

SRS source: `srs.md`. Evidence status uses RULES DOM-8; "unit-tested" means the Go
control-plane unit/golden-path tests only, never vendor, data-plane or lab validation.

| Req ID | Requirement (short) | PRD | Decision / ADR | Implementation / task | Verification procedure | Status / evidence |
| --- | --- | --- | --- | --- | --- | --- |
| SRS-F-001 | Normalize vendor events into versioned `NormalizedEvent` preserving source/disposition | PRD-001, PRD-006, PRD-008 | ADR-0004 Proposed | Go normalization + parser adapters | Go unit/golden-path tests; vendor shapes TBD-verify RL06 | Implemented (control plane); unit-tested; vendor-live NOT RUN |
| SRS-F-002 | Dedupe and quarantine malformed events; never silently succeed | PRD-006, PRD-008 | ADR-0004 Proposed; RULES D1/S3 | Go ingestion/quarantine services | Unit tests + failure fixtures | Implemented (control plane); unit-tested |
| SRS-F-003 | Deterministic correlation and auditable incident promotion | PRD-006 | ADR-0004 Proposed | Go correlation/promotion services | Unit/golden-path tests; COR-1…4 | Implemented (control plane); unit-tested |
| SRS-F-004 | Policy lifecycle propose → review → exception → deploy → verify-loaded → rollback with auth/audit | PRD-005, PRD-013 | ADR-0004/0005 Proposed | Go policy service/store; workflow simulator | Unit tests; lab policy lifecycle RL07 | Implemented (control-plane stubs); lab NOT RUN |
| SRS-F-005 | Evaluate allow/silent-discard/detect-only; surface `sensorUnavailable`; configured fail-mode decides | PRD-005, PRD-007 | ADR-0002 Accepted (paper, unvalidated); ADR-0003/0004 Proposed | Domain decision types + health evaluator | Unit tests; V2/V8/R1–R5 lab | Implemented (control-plane types/stubs); lab NOT RUN |
| SRS-F-006 | Record internal events/metadata for discarded traffic and notify SOC; no RST/ICMP for silent-drop | PRD-005 | ADR-0002 Accepted (paper); ADR-0004 Proposed | Event/audit stores + notification contract | V2/V3/V4 lab; audit tests | Partial — control-plane records; data plane NOT RUN |
| SRS-F-007 | Distinguish detected/prevented/allowed/unresolved-suspicious/confirmed-incident | PRD-006 | ADR-0004 Proposed | Domain dispositions + reporting | Unit/golden-path tests; RL07 V3 | Implemented (control plane); unit-tested; lab NOT RUN |
| SRS-F-008 | Fetch/cache TI with provenance, TTL/staleness, tenant/feed scope; no direct verdict authority | PRD-010 | ADR-0004 Proposed | Go TI service + fixture adapter | Unit tests; feed/licence evidence RL04/RL05 | Implemented (fixture/control plane); providers NOT selected |
| SRS-F-009 | Enrolment contract: identity verification, lifecycle states, duplicate-conflict handling | PRD-012 | ADR-0004/0006 Proposed | Go enrolment service/store | Contract tests; RL06 lab enrolment | Implemented (control plane); lab NOT RUN |
| SRS-F-010 | Authorized exposure scans: async, idempotent status/results, RoE/allow-lists | PRD-011 | ADR-0004/0005 Proposed | Go scan-job service/store | Unit tests; RoE/live scan NOT RUN | Implemented (control plane); live scanning NOT RUN |
| SRS-F-011 | Append-only audit trail with actor/action/target/time/outcome; no silent loss | PRD-017 | ADR-0011 Proposed | Go audit store + DB triggers | Unit tests; RL07 LT-7/ST-3 | Implemented (SQLite); lab/offline drills NOT RUN |
| SRS-F-012 | Tenant-scope parameters on records/ports; single-tenant initially | PRD-016 | ADR-0009/0010 Proposed | Go tenant-scoped services/stores | Unit/tenant-negative tests; RL08 pilot NOT RUN | Implemented (control-plane baseline); multi-tenant operation future |
| SRS-F-013 | Identity port authenticate/authorize; deny by default via stub until ADR-0005 accepted | PRD-018 | ADR-0005 Proposed | Stub identity port/adapters | ST-1…ST-6; LT-1/2/3 lab | Stub implemented; live auth NOT RUN |
| SRS-F-014 | Startup config validation (MTU/mode/collision/secret/schema); fail fast without secret leakage | PRD-003, PRD-007 | ADR-0006 Proposed | Go config validator/health evaluator | Unit tests; RL06 P3/HW-01…10 | Implemented (control plane); HW NOT RUN |
| SRS-F-015 | Verify signed policy/media/update artefacts pre-activation; reject tamper/downgrade/mismatch; rollback | PRD-013, PRD-019 | ADR-0005/0006 Proposed | Go signed-policy/media services | Unit tests; LT-4 lab | Implemented (verification stubs); lab NOT RUN |
| SRS-F-016 | Health/readiness signals; `process up` is not inspecting | PRD-007, PRD-013 | ADR-0002 Accepted (paper); ADR-0003/0006 Proposed | Go health evaluator/status types | Unit tests; RL03/RL07 B/R/HW | Implemented (evaluator); HW signals NOT RUN |
| SRS-F-017 | Vendor sources behind ports; no domain SDK dependency; malformed shapes quarantined | PRD-008 | ADR-0004 Proposed; ADR-0012 Accepted | Fixture adapters + ports | Unit/contract tests; vendor-live TBD-verify | Implemented (synthetic fixtures); live NOT RUN |
| SRS-F-018 | Backup/restore local store with integrity verification and documented procedure | PRD-013 | ADR-0011 Proposed | SQLite `VACUUM INTO` backup + tests | Unit tests; offline restore drill NOT RUN | Implemented (backup API); drill NOT RUN |
| SRS-F-019 | Containment/response only via authorized, audited workflows with rollback/expiry | PRD-014 | ADR-0004/0005 Proposed | Response/audit contracts; no live action path | Unit/contract tests; lab/pilot NOT RUN | Proposed — contracts only |

### SRS non-functional requirements (draft baseline)

| Req ID | Category (short) | PRD | Decision / ADR / source | Verification procedure | Status / evidence |
| --- | --- | --- | --- | --- | --- |
| SRS-NFR-001 | Performance envelope for named HW/NIC/MTU/VLAN/mix | PRD-002, PRD-004 | FSA §8 #1–3; thresholds Unknown-TODO (RL03/RL07) | B/R/V tests on target HW | Unknown / NOT RUN; no throughput claim |
| SRS-NFR-002 | Configurable failure behaviour; degraded never green | PRD-007 | RULES DOM-3; ADR-0002 Accepted (paper); ADR-0003 Proposed | R1–R7/V8/V9; HW tests | Proposed / NOT RUN |
| SRS-NFR-003 | AuthN/Z least privilege, boundary validation, encryption paths, signed updates, no secrets | PRD-017, PRD-018 | RULES S1–S8; ADR-0005 Proposed | ST/LT tests; threat model + FMEA | Partial — stubs/threat-model draft; live NOT RUN |
| SRS-NFR-004 | Repeatable observable install/first boot/config/health/update; offline support | PRD-003, PRD-013 | ADR-0006 Proposed | RL06 P3/HW-01…10 | Proposed / HW NOT RUN |
| SRS-NFR-005 | 365-day retention (90d searchable + archive, configurable); legal basis TBD | PRD-015 | Recorded user decision 2026-12-15 | Retention tests; legal review | Accepted target; enforcement/legal open |
| SRS-NFR-006 | Tenant-scoped design without breaking single-tenant; no cross-tenant correlation | PRD-016 | RULES DOM-7; ADR-0009/0010 Proposed | Tenant-negative tests; RL08 pilot | Implemented baseline scope params; pilot NOT RUN |
| SRS-NFR-007 | SBOM; dependency/component licences reviewed; proprietary original code | PRD-019 | RULES S7; licence-register; Guidelines §27 | SBOM/govulncheck/licence review | Partial — review owed (R-10) |
| SRS-NFR-008 | Explicit supported OS/NIC/topology/versions per release | PRD-002, PRD-004 | FSA §8 #1–3; Unknown-TODO | RL03/RL06/RL07 evidence | Unknown / NOT RUN |
| SRS-NFR-009 | HA/failover requirements and mechanism | PRD-007 | ADR-0003 Proposed; FSA §6.3/§11 | RL03/RL07 | Unknown / NOT RUN |
| SRS-NFR-010 | Framework-free domain, inward dependencies, versioned contracts, tests/evidence | PRD-017 | RULES A1–A5/C9; PRD-017 | Review + CI gates | Implemented in framework; CI passing 2026-12-22 |

## Research-line contracts and enabling work

| Req ID | Requirement (source) | Decision / ADR | Implementation / task | Verification procedure | Status / evidence |
| --- | --- | --- | --- | --- | --- |
| RL04-COR-1..4 | Event normalization, dedupe/quarantine, deterministic correlation, promotion (RL04 packet) | ADR-0004 Proposed | Go normalization/correlation/promotion services + parsers | Go application/adapters tests (389 top-level tests total, 0 failures, local 2026-12-22) | Implemented (control-plane) / unit verified; ADR acceptance open |
| RL05-AUTH | Hybrid local + Entra/Google SSO, offline local auth, RBAC, breakglass, Core-mediated component access (RL05 packet) | ADR-0005 Proposed | Stub identity port in Go; live auth gated | ST-1..ST-6/LT-1..LT-8 NOT RUN; ADR-0005 acceptance owed | Proposed / NOT RUN |
| RL05-LIC | Licence/SBOM process, dependency audit, proprietary intent (RL05 packet; Guidelines s27) | RULES S7; licence-register; component-evaluations | SBOM via cyclonedx-gomod, govulncheck, licence register | Local SBOM (CycloneDX 1.6, 10 components) + govulncheck clean 2026-12-22; licence review open | Partial — review owed (R-10) |
| RL06-S | Plug-and-play installation workflow S0-S11, offline signed media (RL06 packet) | ADR-0006 Proposed | Go workflow simulator/config validator/health evaluator stubs | P3 fixtures; HW-01..HW-10 on user HW | Proposed / stub only; HW NOT RUN |
| RL07 | Lab validation/performance/reliability master plan Stages 0-10 (RL07 packet) | ADR-0007 Proposed (all NOT RUN) | Plan exists; thresholds unfrozen | B/R/V/C/L/ST/LT/P3/HW families with user logs | NOT RUN — blocked on HW/lab |
| RL08 | Managed SOC/multi-customer pilot, tenant separation (RL08 packet) | ADR-0009 Proposed | Go tenant lifecycle/report/outbox baseline services | Pilot P-1..P-5; tenant-scoped persistent tests when authorised | Proposed / NOT RUN |
| ADR-0010 | Persistent store hybrid SQLite-local/PostgreSQL-central/OpenSearch-derived/JSONL (Proposed) | ADR-0010 Proposed | Go SQLite stores + migrations (M3); PostgreSQL/OpenSearch not implemented | SQLite persistence tests (83 top-level); contract suites against real Postgres/OpenSearch when accepted | Partial — SQLite implemented; ADR acceptance/sizing owed |
| ADR-0011 | Transactional record classes + Go remediation s11 (migrations, unified event+outbox txn, single DEPLOYED, audit triggers, backup) | ADR-0011 Proposed (s11) | Go persistence stores + `SQLiteEventOutboxWriter` + `BackupSQLiteDatabase` | Go persistence tests; offline kill-9/backup/restore drills NOT RUN | Implemented (Go port) / residual acceptance inputs open |
| ADR-0012 | Go Core stack + migration M0-M4 | ADR-0012 Accepted (paper decision 2026-12-19) | Go-only tree; 130 Go files; Java retired to tag `archive/java-phase3` | 389 Go tests pass 2026-12-22; parity inventory 325/325; static binary runs; remote PR CI (incl. `go test -race`) passed 2026-12-22 | Accepted / implemented; local race NOT RUN (no gcc), remote CI evidence recorded |
| Guidelines s24 | Engineering-foundation baseline package (PRD, SRS, architecture, network baseline, tech evaluation report, HW requirements, threat model, risk register, ADR register, RTM, lab plan, repo structure, roadmap) | This readiness audit; Task 50 | Drafts created: `prd.md`, `srs.md`, `system-threat-model.md`, `implementation-roadmap.md`; RTM expanded; other artifacts partial | User approval of baseline artifacts per Guidelines s24 | Draft/Proposed — approval pending (Task 50) |

## Updating this matrix

1. Add a row when a requirement enters scope; cite the source and do not merge
   distinct requirements into one vague row.
2. Link the decision (Accepted ADR where one exists) and the task/implementation.
3. Verification must name a procedure or evidence record, not "tests pass".
4. Update Status only with real evidence using RULES DOM-8 labels; keep
   Not-Run/Blocked visible.
5. Review this file in every PR touching requirements, ADRs or test evidence.
