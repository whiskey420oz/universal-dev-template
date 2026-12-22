# Docs Index — FreshStart Aegis

```text
PURPOSE: Everything that outgrows ARCHITECTURE.md lives here.
READ WHEN: Writing standards, decisions, templates, or runbooks.
```

| Doc | Use |
| --- | --- |
| `guidelines-readiness.md` | Framework/readiness assessment vs Project Initialization Package v1.0: confirmed requirements, unresolved decisions, dependency map, foundation gaps, skill routing. **Read after `docs/FSA-RD-001.md`.** |
| `prd.md` | Product Requirements Document (Task 50 draft/Proposed; pending user approval) — vision, confirmed requirements PRD-001…019, modules, open decisions. |
| `srs.md` | Initial Software Requirements Specification (Task 50 draft/Proposed; pending user approval) — functional SRS-F-001…019, NFRs, interfaces, verification. |
| `system-threat-model.md` | Baseline system/boundary threat model + FMEA (Task 50 draft/Proposed; not accepted; owed rows before live wiring). |
| `implementation-roadmap.md` | Consolidated stage sequence, dependency map, gates and workstream entry/exit criteria (no invented dates; pending approval). |
| `engineering-standards.md` | Git, requirements/tasks, testing categories + evidence fields, logging/errors, config, CI, release standards (binding via RULES). |
| `stack-annex.md` | Stack commands/conventions — Go per ADR-0012 (Accepted); Java 21 skeleton retired at M4. Copy `stack-annex-template.md` if restarting. |
| `go-migration-plan.md` | ADR-0012 execution plan: Go layout, slices M0–M4, gates, Java retirement. M0–M4 verified (race gate CI-only, not yet run remotely). |
| `go-parity-inventory.md` | Java 21 baseline (325 tests at `archive/java-phase3`) mapped 1:1 to Go tests; lists Go-only additions and adaptations (`C9`, M4 evidence). |
| `skills-registry.md` | Skills inventory: registered/pinned project skills, source/licence/pin, when to load, task→skill routing. |
| `requirements-traceability-matrix.md` | Requirement → decision/ADR → task/implementation → verification → status (seed; Task 50 completes it). |
| `risk-register.md` | Live technical/security/reliability/licensing risks with mitigations and review triggers (seed). |
| `test-evidence-template.md` | Copy per verification run: preconditions, environment, procedure, expected/actual, evidence, pass/fail (Guidelines §22). |
| `prd-template.md` | Copy to draft the approved PRD (Guidelines §24 item 1; Task 50). |
| `srs-template.md` | Copy to draft the approved initial SRS (Guidelines §24 item 2; Task 50). |
| `adr/README.md` | Architecture Decision Records — 13-field template, statuses, index. |
| `threat-model-template.md` | Short threat model for new trust boundaries (RULES `S6`); use with skill `threat-model-fmea`. |
| `project-readme-template.md` | Copy to repo root as the project README on adoption. |
| `component-evaluations.md`, `licence-register.md` | Component evaluation plan / licence register (paper; reviews open). |
| `security-intelligence-rl04.md`, `product-security-rl05.md`, `installation-workflow-rl06.md`, `lab-validation-plan-rl07.md`, `managed-soc-rl08.md`, `hardware-requirements-rl03.md` | Research-line packets (state: paper/Proposed; lab tests NOT RUN). |

Rules of the road:

- One topic per file; link, don't duplicate. `RULES.md` is law;
  these docs explain how to comply.
- Templates in this folder are copied and filled — filled copies drop the
  `-template` suffix (except ADRs, which are numbered).
- Delete stale docs in the same PR that obsoletes them.
