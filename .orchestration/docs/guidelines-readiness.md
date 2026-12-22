# Guidelines v1.0 — Framework Readiness Assessment

```text
PURPOSE: Check that the LLM development framework, personas and skills can carry the
         FreshStart Aegis scope in the Project Initialization Package v1.0 ("Guidelines"),
         and record what was fixed before further development.
READ WHEN: Starting development with an LLM agent, planning the next foundation task,
           or reviewing whether the framework still matches the scope.
SOURCES: guidelines/FRESHSTART AEGIS.pdf (v1.0, 38 pages; reading copy
         docs/guidelines-v1-project-initialization.md) + docs/FSA-RD-001.md (v1.0).
STATUS:  Framework readiness reviewed 2026-12-22; foundation content items remain open (Task 50).
```

## 1. Understanding of FreshStart Aegis

FreshStart Aegis is a commercial enterprise cybersecurity platform delivered as a
dedicated physical inline appliance between the existing firewall and the internal
network (not a firewall replacement), supported by a unified management/SOC software
platform. Its proprietary value is integration and orchestration, not re-implementing
mature engines: Aegis Core coordinates candidate open-source components (Suricata,
Zeek, Wazuh, OpenSearch, MISP, OWASP Amass, Nuclei, Naabu — all candidates pending
evaluation). Product scope spans eight modules (Core, Network Intelligence, Threat
Defense, Threat Intelligence, Exposure Intelligence, Security Operations, Response,
Management), with Silent Threat Discard and internal visibility, configurable inline
failure handling, plug-and-play installation, threat modelling/evidence discipline,
and future managed-SOC/multi-customer support as long-term direction. Engineering
must follow the Guidelines Stage 1-7 workflow, evidence-based technology selection,
13-field ADRs, small verifiable tasks, licensing/SBOM hygiene, and honest evidence
status labels (never claim proposed/unvalidated capability as proven).

## 2. Confirmed product requirements

Source: `docs/FSA-RD-001.md` and Guidelines Part II/III; reflected in `RULES.md` §0,
`ARCHITECTURE.md` and the RTM seed.

- **Confirmed product decisions (Guidelines §25, FSA-001…FSA-011):** product name;
  unified network defense + SOC platform; dedicated physical appliance; placed behind
  the existing firewall before the internal network; not a firewall replacement;
  plug-and-play deployment objective; Silent Threat Discard is a key enforcement
  requirement; internal security logging remains available when traffic is silently
  discarded; future managed SOC support is long-term direction; reuse proven
  open-source technology; proprietary integration/orchestration are central value.
- **Core deployment/security requirements:** inline inspection with forwarding;
  Silent Threat Discard (`FSA-NET-STD-001`: no deliberate TCP RST/ICMP rejection,
  traffic must not reach protected network, internal event/SOC visibility, metadata
  retention, exceptions, rollback, no guaranteed-invisibility claim); internal
  visibility across detected/prevented/allowed/unresolved/incident; configurable
  failure handling (`FSA-REL-001`, no default fail-mode); encrypted-traffic honesty;
  endpoint/SOC telemetry correlation; multi-customer design that does not assume a
  tenant ID alone provides isolation.
- **Engineering constraints:** requirements before implementation; evidence-based
  selection with alternatives; ADR for every significant decision; repository
  integrity (inspect before changing; no casual rewrites); small independently
  verifiable tasks; SBOM/licensing review; testing beyond unit tests (software,
  network, security, reliability, operational); every test defines preconditions,
  environment, procedure, expected/actual result, evidence and pass/fail; every
  requirement traces to decision, task and verification.

## 3. Unresolved engineering decisions (not assumed)

Guidelines §26 items checked against the repo. Accepted ADRs remain in force unless
superseded by a new ADR (`Guidelines §2.3`); nothing below is silently defaulted.

| Guidelines §26 topic | Repo status | Where tracked |
| --- | --- | --- |
| Primary backend programming language | **Accepted:** Go (user-directed 2026-12-19, ADR-0012 Accepted paper decision; supersedes ADR-0008; M0-M4 landed with evidence). If Guidelines intend reopening this, it needs explicit user direction + superseding ADR. | ADR-0012, `go-migration-plan.md` |
| Backend framework | No framework selected; Go standard library + `modernc.org/sqlite` pinned at M0; module path `aegis-core` is a placeholder | ADR-0012, `stack-annex.md` |
| Frontend framework | Unknown-TODO; no UI code exists | TODO / ADR register |
| Database architecture | ADR-0010 **Proposed** (SQLite-local primary, PostgreSQL central, OpenSearch derived-only, JSONL archive); not Accepted; sizing/residency inputs owed | ADR-0010, TODO Task 36/RL03 |
| Event/message broker | Not selected; no broker introduced (NATS/Kafka/Redis need demonstrated requirement + ADR) | Guidelines §13, ARCHITECTURE Planned ADRs |
| Event normalization implementation | `NormalizedEvent` schema v0.1 proposed in ADR-0004; OCSF is a candidate only, not adopted | ADR-0004, `security-intelligence-rl04.md` |
| Final packet-forwarding mechanism / L2-vs-L3 | ADR-0002 Accepted only as paper **evaluation baseline** (L2 + AF_PACKET); unvalidated until RL07 lab | ADR-0002, TODO Task 2/7 |
| NIC and hardware selection | Unknown-TODO; ADR-0003 Proposed/provisional; user HW inputs owed | ADR-0003, `hardware-requirements-rl03.md` |
| Appliance OS | Unknown-TODO (Linux direction only; distro/version/signing custody at RL06) | TODO, ADR-0006 |
| Containerization / service orchestration / HA | Unknown-TODO | ARCHITECTURE, ADR-0003/0006 |
| Final component versions | Unselected; component evaluation plans only | `component-evaluations.md`, `licence-register.md` |
| Commercial threat-intelligence providers | Unknown-TODO; per-feed licence/API/privacy evaluation required | RL04/RL05 packets, `licence-register.md` |
| Customer deployment topology | Unknown-TODO; candidate placement/co-location TBD | ADR-0004, TODO |
| Final retention periods | User decision 2026-12-15: 365d (90d searchable + archival, configurable); legal basis still open | ADR-0005, TODO Task 5 |
| Performance targets | Unknown / unfrozen; threshold register TBD until RL03/RL07 freeze | `hardware-requirements-rl03.md`, `lab-validation-plan-rl07.md` |
| Final licensing strategy | Proprietary intent for original code; root `LICENSE` still MIT template, copyright holder TBD; dependency/component licences unreviewed (`S7`) | `licence-register.md`, TODO Task 21, risk R-10 |

## 4. Assumptions requiring verification

1. Candidate components can be integrated with acceptable performance, footprint and
   licence obligations on the target appliance (DOM-5; evaluation pending).
2. The L2 + AF_PACKET direction is viable at the eventual envelope (ADR-0002
   baseline; RL07 NOT RUN).
3. Fail-open/fail-closed and hardware bypass behaviours can be made configurable
   per customer without violating DOM-3 (ADR-0003; lab pending).
4. The Go Core control-plane contracts (event schema v0.1, correlation, policy
   lifecycle) remain compatible with real vendor shapes (synthetic fixtures are
   TBD-verify RL06, not proof).
5. User-supplied auth, retention, hardware and lab inputs will arrive before live
   wiring or performance claims.
6. modernc SQLite closure and candidate components have commercially compatible
   licences; the proprietary LICENSE/holder can be finalized before distribution.
7. CI on Linux confirms `go test -race ./...`; the local Windows box has no C compiler,
   so local race runs stay NOT RUN. Remote PR CI passed 2026-12-22 (PR #1, run
   50957317345) and the merged main push CI also passed (run 50957642909).

## 5. Document and repository structure vs Guidelines §24

Guidelines §24 requires 13 foundation artifacts before full product implementation.
Current state (full traceability in `requirements-traceability-matrix.md`):

| # | Guidelines §24 artifact | Current artifact / home | Status | Action |
| ---: | --- | --- | --- | --- |
| 1 | Approved PRD | `prd.md` (Draft/Proposed) | **Draft — approval pending** | User review/approval; update RTM/CHANGELOG |
| 2 | Approved initial SRS | `srs.md` (Draft/Proposed) | **Draft — approval pending** | User review/approval; complete remaining verification rows |
| 3 | Documented system architecture | `ARCHITECTURE.md` (two-plane model, modules, layers, decisions) | Present (living); baseline approval pending | Add approval snapshot when user signs off |
| 4 | Network architecture research baseline | ADR-0002 (Accepted paper decision) + RL02 paper packet | Present (paper baseline, unvalidated) | Lab validation in RL07; never claim validated forwarding |
| 5 | Technology evaluation report | `component-evaluations.md` + `licence-register.md` | Partial (paper plan; no component evaluated) | Complete per-component evaluations with real evidence |
| 6 | Initial hardware requirements document | `hardware-requirements-rl03.md` + ADR-0003 | Partial (provisional; user inputs owed) | User inputs + acceptance; bench at RL07 |
| 7 | Threat model | `system-threat-model.md` (Draft/Proposed) + RL05 boundary status | **Draft — not accepted** | User/architect/reviewer sign-off; complete owed boundary rows before live wiring |
| 8 | Risk register | `risk-register.md` (seeded 2026-12-22) | **Created — seed** | Review owners/acceptance with user; keep live |
| 9 | ADR register | `adr/README.md` + `ARCHITECTURE.md` Decisions table (ADR-0001…0012) | Present | 13-field template for new ADRs (done) |
| 10 | Requirements traceability matrix | `requirements-traceability-matrix.md` (seed + PRD + SRS-F/NFR rows, 2026-12-22) | **Partial — expanded** | Link remaining RL/vendor/lab evidence rows as evidence lands |
| 11 | Laboratory testing plan | `lab-validation-plan-rl07.md` + ADR-0007 | Present (all NOT RUN) | Execute only with user HW/logs; freeze thresholds first |
| 12 | Development and repository structure | `AGENTS.md`, `README.md`, `.orchestration/`, `opencode.json`, Go tree | Present | Maintained |
| 13 | Documented implementation roadmap | `implementation-roadmap.md` (Draft/Proposed) | **Draft — approval pending** | User review/approval; add dates only when supplied |

## 6. Dependency map (research lines and gates)

```text
RL01 baseline (FSA-RD-001 + Guidelines v1.0)
  ├─► Engineering Foundation baseline (Guidelines Stage 2/§24) — Task 50 [NEXT]
  ├─► RL02 inline architecture (ADR-0002 paper baseline) ─► RL07 lab validation
  │        └─► RL03 hardware + reliability (ADR-0003 provisional; needs user HW inputs) ─► RL07
  ├─► RL04 security intelligence (ADR-0004 Proposed; overload policy acceptance required)
  ├─► RL05 product security + compliance (ADR-0005 Proposed; blocks live auth / T6)
  ├─► RL06 installation workflow (ADR-0006 Proposed; live identity gated on ADR-0005; on-HW completion needs user logs)
  ├─► RL07 lab validation + performance (ADR-0007 shell; needs RL02/RL03 + HW/thresholds; reopens upstream on failure)
  └─► RL08 managed SOC / multi-tenancy (ADR-0009 Proposed; pilot gated on user decisions)
         └─► Release / handover (Phase 6 checklist, tested restore, user authorisation)

Implementation slices (Go Core control plane) sit behind Accepted ADRs; lab/HW claims
never derive from these slices (DOM-4). Reference-stack additions each need own ADR.
```

## 7. Technical risks

See `risk-register.md` (seed). Highest current exposures: unvalidated inline datapath
and hardware envelope (R-01/R-02), undecided fail-mode and overload policy (R-03/R-04),
gated auth/encryption/tenancy acceptance inputs (R-05…R-08), NOT RUN durability/lab
drills and unverified remote CI race gate (R-09/R-12), licensing/SBOM review owed
(R-10), and incomplete engineering-foundation documents (R-13).

## 8. Recommended next research objective

**Approve the Engineering Foundation baseline package (Guidelines §24; Task 50):**
review `prd.md`, `srs.md`, `system-threat-model.md`, `implementation-roadmap.md` and
the expanded `requirements-traceability-matrix.md`, then record user approval or
requested changes. Do not start new product code before this baseline is approved;
do not reopen ADR-0012 without explicit user direction and a superseding ADR. After
approval, proceed with the next user-gated inputs (hardware/envelope, auth/legal
inputs, licence review, lab availability).

## 9. Framework coverage matrix (Guidelines → enforcement)

| Guidelines requirement | Where enforced / supported | Status after this slice |
| --- | --- | --- |
| Use this template as governing framework; Stage 1-7 workflow | `AGENTS.md` load order + principles, `.orchestration/README.md`, `engineering-standards.md`, skill `requirements-gate` | Covered |
| Requirements before implementation; approval before structural work | `AGENTS.md` hard stops, `requirements-gate` skill, `RULES.md` R4, personas | Covered |
| Evidence-based technology selection; alternatives compared | `RULES.md` DOM-5, `adr-authoring` + `release-licensing` skills, ADR 13-field template | Covered (evidence still owed per component) |
| ADR for every significant decision, 13 fields, no silent change | `docs/adr/README.md` updated template/statuses; `adr-authoring` skill; DOM-4/DOM-9 | Covered for new ADRs; existing ADRs 0001-0012 grandfathered until touched |
| Reuse proven tech; licence/security/redistribution review | `RULES.md` S7, DOM-5, `release-licensing` skill, `licence-register.md`, `component-evaluations.md` | Process covered; reviews open (R-10) |
| Evidence status labels (Verified/Inferred/Proposed/Accepted/Implemented/Lab-verified/Production-validated/Unknown) | New `RULES.md` DOM-8; `AGENTS.md`; personas; skills; PR template | Covered |
| Repository integrity; no casual rewrite | `AGENTS.md` hard stops; `requirements-gate`; ADR rollback note for Java retirement | Covered |
| Small independently verifiable tasks | Task card in `requirements-gate`; `engineering-standards.md`; PM rules | Covered |
| Testing categories + per-test evidence fields | `verification-evidence` skill; `test-evidence-template.md`; `QA.md`; `engineering-standards.md` | Covered; execution remains gated on HW/lab |
| Every test defines preconditions/environment/procedure/expected/actual/evidence/pass-fail | Same as above | Covered |
| Unresolved decisions explicitly listed | DOM-9; `requirements-gate`; this doc §3; TODO/ADR register | Covered |
| LLM behavior: challenge assumptions, no blind agreement, preserve accepted decisions | `AGENTS.md` "How to behave"; persona duties; `requirements-gate`/`adr-authoring` | Covered |
| Product modules/two-plane architecture | `ARCHITECTURE.md`; `RULES.md` §0; `TODO.md` phases | Covered structurally |
| Skills capable of the scope | Six project skills installed/registered/pinned + OpenCode `/skills` wiring (see §10) | Covered |
| Foundation artifacts §24 | `risk-register.md`, `requirements-traceability-matrix.md`, templates, Task 50 | Partial — content items open (R-13) |

## 10. Agent and skill utilization (for a developer using an LLM)

**Tool wiring**

- **OpenCode:** `opencode.json` loads `AGENTS.md` + `RULES.md` as instructions and
  adds `./.orchestration/skills` to the `skills` discovery array; the matching skill
  is advertised to the model and loaded with the skill tool (or via `@skill-id`).
- **Cursor:** `.cursor/rules/orchestration.mdc` is always-on and points to the
  load order, guidelines scope, evidence rule and skills registry.
- **Codex/other AGENTS readers:** root `AGENTS.md` carries the same load order and
  points to `.orchestration/docs/skills-registry.md`; skills are read directly from
  `.orchestration/skills/<name>/SKILL.md`.

**Personas (`agents/`) and skills (`.orchestration/skills/`)**

| Task | Persona | Load skill(s) |
| --- | --- | --- |
| New feature/bugfix task intake | PM / DEVELOPER | `requirements-gate`, then `go-core-dev` |
| Architecture/stack/schema decision | ARCHITECT | `adr-authoring`, `requirements-gate` |
| New trust boundary / failure analysis | ARCHITECT / REVIEWER | `threat-model-fmea` |
| Go implementation/review | DEVELOPER / REVIEWER | `go-core-dev`, `verification-evidence` |
| Test plan / QA sign-off / lab evidence | QA | `verification-evidence` |
| Dependency/SBOM/licence/release | ARCHITECT / PM | `release-licensing`, `verification-evidence` |
| Roadmap/dependency/gates | PROJECT_PLANNER | `requirements-gate`, `adr-authoring` |

**Per-task flow:** load order → choose one persona → load matching skill →
`requirements-gate` card + RTM row → implement/decision with tests → PR template
evidence/RULES IDs → REVIEWER/QA gate → update TODO/RTM/CHANGELOG/risk register.

## 11. Gaps fixed in this slice and remaining actions

**Fixed (framework-level):**

- Guidelines package committed with a text reading copy; referenced from
  `AGENTS.md`, `README.md`, `ARCHITECTURE.md`, `TODO.md`, this doc.
- New skills installed, registered in `skills-registry.md`, hash-pinned in
  `skills-lock.json`; `opencode.json` `skills` array wired; persona/skill routing
  documented; validator now verifies registry/lock hashes and wiring.
- Stale "stack not locked" statements fixed (Core stack = Go per ADR-0012;
  components/candidates remain unselected); stale Task 8 M0-pin item updated.
- ADR 13-field template/status vocabulary; evidence-status rule DOM-8; no-invention
  rule DOM-9; PR template updated.
- Risk register, RTM seed, test-evidence/PRD/SRS templates added; Task 50 queued.
- Task 50 foundation drafts added: `prd.md`, `srs.md`, `system-threat-model.md`,
  `implementation-roadmap.md`; RTM expanded with product/SRS rows (user approval
  still required before treating them as the approved baseline).
- RTM trace completed for the draft SRS: SRS-F-001…019 and SRS-NFR-001…010 rows
  link PRD, decision/ADR, implementation, verification procedure and status.

**Remaining (content/inputs, not framework blockers):**

- Task 50: user review/approval of `prd.md`, `srs.md`, `system-threat-model.md`,
  `implementation-roadmap.md`, and completion of remaining RTM verification rows.
- ADR acceptance inputs: ADR-0004 overload policy, ADR-0005 user/legal inputs,
  ADR-0010 sizing/residency, ADR-0003 hardware, component/OS licensing.
- Offline durability drills; hardware/lab RL06/RL07. Remote PR CI race evidence is
  now recorded (2026-12-22); keep observing main CI for the merged docs slice.

## 12. Verification evidence

Framework checks run after this change: see `CHANGELOG.md` [Unreleased] and the
commit message for the recorded `python scripts/validate.py` output and skill
lock-hash verification. Go code was not modified by this documentation/skills slice;
the Go gate evidence from M4 remains recorded in `TODO.md` / `go-migration-plan.md`.
Remote PR CI (PR #1, run 50957317345) and the merged main push CI (run 50957642909),
both including `go test -race ./...`, passed on 2026-12-22; local race runs remain
NOT RUN (no C compiler). Task 50 drafts are documentation-only and are not a
validation of any product capability.
