# Requirements Traceability Matrix — FreshStart Aegis

```text
PURPOSE: Connect every product requirement to an architectural decision, implementation/task, verification and evidence status (FSA-RD-001 s9.1; Guidelines v1.0 s24 item 10).
READ WHEN: Planning, design, implementation, QA sign-off, release review, or scope change.
STATUS:  SEED ONLY (2026-12-22). Covers confirmed baseline requirements and major RL contracts.
         Task 50 expands this to every requirement; an incomplete RTM is itself an open gap (R-13).
LEGEND:  Status uses RULES DOM-8 labels; "Lab NOT RUN" means no hardware/lab evidence exists.
```

## Core product requirements

| Req ID | Requirement (source) | Decision / ADR | Implementation / task | Verification procedure | Status / evidence |
| --- | --- | --- | --- | --- | --- |
| FSA-NET-STD-001 / DOM-1 | Silent Threat Discard: no deliberate TCP RST/ICMP rejection; packet must not reach protected network; event remains visible; exceptions/rollback; no undetectability claim (FSA s6.1; Guidelines s9) | ADR-0002 (evaluation baseline, paper); ADR-0004 (event contracts, Proposed) | Data plane not implemented; control-plane types/tests exist | RL07 V1-V9; policy lifecycle tests; lab silent-discard test | Proposed / Lab NOT RUN |
| DOM-2 | Internal visibility: distinguish detected/prevented/allowed/unresolved/incident; no internal evidence loss (FSA s6.2) | ADR-0004 Proposed; `NormalizedEvent` schema v0.1 | Go domain disposition + normalization/correlation/promotion services (`internal/application`) | Go unit/golden-path tests (`go test -count=1 ./...`) | Implemented (control-plane stubs) / unit verified; lab NOT RUN |
| DOM-3 / FSA-REL-001 | Failure policy configurable (no default); investigate bypass, watchdog, power/link/crash, HA, recovery (FSA s6.3; Guidelines s11) | ADR-0002, ADR-0003 Proposed | Health evaluator/workflow simulator stubs in Go; data-plane/failover not built | RL03 B1-B5/R1-R7; RL07 subset; final fail-mode ADR | Proposed / Lab NOT RUN |
| DOM-4 | Evidence gate: no completion without real test evidence, limitations and ADR (FSA s10; Guidelines s2.5/s22/s24) | RULES s0; engineering-standards; ADR template | Skills `verification-evidence`, `requirements-gate`; test-evidence template; TODO evidence rule | `python scripts/validate.py`; QA sign-off R5; TODO logs | Implemented in framework; per-task evidence required |
| DOM-5 | Candidates are not selected; evaluate compatibility/performance/security/maintenance/licensing (FSA s4/s8; Guidelines s18) | ADR-0001; component-evaluations; licence-register | Go parsers/fixture adapters are A5 adapters, synthetic shapes only | Per-component evaluation plan; user lab logs; licence review | Proposed; components NOT evaluated/unwired |
| DOM-6 | Encrypted traffic: never claim full payload inspection; evaluate metadata/endpoint/authorized inspection (FSA s8 #7) | ADR-0005 Proposed; RL05 packet | No implementation; open research input | RL05 documentation; architecture decision when inputs supplied | Unknown / NOT RUN |
| DOM-7 | Future managed SOC/multi-customer not assumed as current scope (FSA s11; Guidelines s16) | ADR-0009 Proposed; RL08 packet | Go tenant lifecycle/report/outbox services (baseline parity); no live multi-tenant store | CT-T3/T4 + pilot P-1..P-5 when authorised | Proposed / pilot NOT RUN |
| DOM-8 | Evidence status labels used for every claim (Guidelines s2.5) | RULES s0; engineering-standards | AGENTS, personas, skills, PR template; validator checks | Review gate; skill `verification-evidence` | Implemented in framework |
| DOM-9 | No invented accepted decisions; Guidelines s26 items stay open unless accepted by ADR | RULES s0; ARCHITECTURE.md; TODO | requirements-gate skill; ADR 13-field template | Review against Guidelines s26 and ADR register | Implemented in framework |
| FSA-RD-001 s2 / s5 | Product objectives and eight Aegis modules (Core, Network Intelligence, Threat Defense, Threat Intelligence, Exposure Intelligence, Security Operations, Response, Management) | ARCHITECTURE two-plane model; ADR-0002/0004/0009 Proposed | Only Aegis Core control-plane skeleton exists (Go M0-M4); no datapath/UI/vendor live wiring | Roadmap + component evaluations; never claim modules delivered from Core stubs | Partial — Core control plane implemented (stubs) |
| Guidelines s25 FSA-001..011 | Confirmed product decisions (name, unified platform, physical appliance, placement, not firewall replacement, plug-and-play objective, STD, internal logging, managed SOC future, reuse OSS, proprietary integration) | FSA-RD-001; ARCHITECTURE.md; ADR-0001..0012 | Framework governance/docs; Go control-plane skeleton | Readiness audit `docs/guidelines-readiness.md` | Accepted (product baseline); implementation partial |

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
| ADR-0012 | Go Core stack + migration M0-M4 | ADR-0012 Accepted (paper decision 2026-12-19) | Go-only tree; 130 Go files; Java retired to tag `archive/java-phase3` | 389 Go tests pass 2026-12-22; parity inventory 325/325; static binary runs; race gate CI-only NOT RUN locally | Accepted / implemented; race evidence pending |
| Guidelines s24 | Engineering-foundation baseline package (PRD, SRS, architecture, network baseline, tech evaluation report, HW requirements, threat model, risk register, ADR register, RTM, lab plan, repo structure, roadmap) | This readiness audit; Task 50 | Partial artifacts exist (see `guidelines-readiness.md` s5); missing items tracked in Task 50 | User approval of baseline artifacts per Guidelines s24 | Partial — Task 50 |

## Updating this matrix

1. Add a row when a requirement enters scope; cite the source and do not merge
   distinct requirements into one vague row.
2. Link the decision (Accepted ADR where one exists) and the task/implementation.
3. Verification must name a procedure or evidence record, not "tests pass".
4. Update Status only with real evidence using RULES DOM-8 labels; keep
   Not-Run/Blocked visible.
5. Review this file in every PR touching requirements, ADRs or test evidence.
