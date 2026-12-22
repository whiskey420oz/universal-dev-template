# AGENTS.md — FreshStart Aegis

> **For coding agents (OpenCode, Cursor, Codex, and any AGENTS.md reader).**
> Read this file first in every new session. Then follow the load order.
> Do not skip to writing code.

## What this project is

**FreshStart Aegis** — proposed integrated network defense and SOC platform:
a dedicated inline security appliance between the existing firewall and the
internal network (`INTERNET → EXISTING FIREWALL → AEGIS → INTERNAL NETWORK`),
providing inspection, silent threat discard, internal security visibility,
and unified management. Sources of truth for scope: `docs/FSA-RD-001.md`
(FSA-RD-001 v1.0, 2026-12-15) and the Project Initialization Package v1.0
(`guidelines/FRESHSTART AEGIS.pdf`; text reading copy
`docs/guidelines-v1-project-initialization.md`). Forwarding architecture is a
*concept* pending Research Line 02 + laboratory testing — do not claim
built/validated capability. Framework readiness assessment:
`.orchestration/docs/guidelines-readiness.md`.

- Users: authorized appliance operators/admins and SOC personnel
  (exact roles/RBAC: **Unknown-TODO**, Research Lines 05/08). Internal-network
  users/systems are traffic subjects, not necessarily system users.
- Stack: **Core implementation = Go (ADR-0012 Accepted, supersedes ADR-0008);
  components NOT locked** — see `.orchestration/docs/stack-annex.md`.
  Candidate technologies only (Wazuh, OpenSearch, Suricata, Zeek, MISP,
  OWASP Amass, Nuclei, Naabu), pending compatibility / performance /
  security / maintenance / licensing evaluation (FSA-RD-001 §4).
  Proprietary development is Aegis Core (orchestration/management).
- Auth model: **Unknown-TODO** — stub identity behind an interface/port with
  a mock adapter until decided (Research Line 05). Never hardcode credentials;
  never trust client-supplied role flags (RULES `S5`).
- Data stores: **Proposed hybrid (ADR-0010, not Accepted)** — SQLite
  appliance-local primary, PostgreSQL central transactional, OpenSearch
  derived projection only, JSONL archive. Requirement locked (record security
  events and packet/flow metadata where configured; distinguish detected /
  prevented / allowed / unresolved / incident); ADR acceptance and
  sizing/residency inputs owed. Core baseline SQLite stores exist (Go M3).
- Deployment: initial concept is a physical inline appliance alongside the
  existing firewall (not a firewall replacement), plug-and-play objective.
  Hardware, L2-bridge vs L3-routing, inline mode, fail-open/closed default:
  **Unknown-TODO** pending Research Lines 02/03 + lab testing.

Files under `.orchestration/agents/` are **role instructions for you**
(how to architect, build, review, test). They are not user-facing bots.
Research Lines 02–08 must not be pre-empted: where FSA-RD-001 says
candidate/subject-to-research, record Unknown-TODO + the deciding research
line — never invent a locked decision.

## Load order (mandatory)

1. This file (`AGENTS.md`)
2. `.orchestration/README.md` — map of the control plane
3. `.orchestration/RULES.md` — numbered laws; cite IDs (`S1`, `A2`, `C3`) in reviews
4. **One** persona file for the current task (table below)
5. `.orchestration/ARCHITECTURE.md` — before any layer, folder, schema, auth, or API change
6. `.orchestration/TODO.md` — do not invent priorities; tick boxes when work finishes
7. The matching **skill** in `.orchestration/skills/<name>/SKILL.md` per
   `.orchestration/docs/skills-registry.md` (load only what the task needs)

Tool wiring: Cursor loads `.cursor/rules/orchestration.mdc` (always-on shim
to this order). OpenCode loads this file and `RULES.md` via `opencode.json`
and discovers `.orchestration/skills` via its `skills` array. Codex/other
AGENTS readers read `AGENTS.md` natively and open `SKILL.md` files directly.
All converge here — this file wins on conflict; fix shims, don't fork
instructions per tool.

## Which persona to open

| User is asking to… | Read |
| --- | --- |
| Build a feature, fix a bug, add a test | `.orchestration/agents/DEVELOPER.md` |
| Decide folders, layers, APIs, schemas, dependencies | `.orchestration/agents/ARCHITECT.md` |
| Review a diff / PR / "is this mergeable" | `.orchestration/agents/REVIEWER.md` |
| Test plan, edge cases, "is this done" | `.orchestration/agents/QA.md` |
| Priority, scope, sprint, "what next" | `.orchestration/agents/PM.md` |
| Roadmap, phases, dependencies, deadlines | `.orchestration/agents/PROJECT_PLANNER.md` |

Spanning roles? Architect spec first, then Developer, then Reviewer, then QA.

## Which skill to load

| Task | Skill (`.orchestration/skills/<name>/SKILL.md`) |
| --- | --- |
| Intake / task card / requirement check | `requirements-gate` |
| Architecture decision / ADR / supersession | `adr-authoring` |
| Trust boundary / STRIDE / FMEA / reliability | `threat-model-fmea` |
| Go Core implementation or review | `go-core-dev` |
| Test plan, evidence, QA sign-off, NOT RUN honesty | `verification-evidence` |
| Dependency, SBOM, licence, release | `release-licensing` |

## How to behave (LLM operating rules — Guidelines v1.0 §2–§4)

- **Challenge weak assumptions; don't agree automatically.** If a request
  conflicts with requirements, evidence, accepted ADRs, or §26 unresolved
  decisions, say so and cite the source; propose the smallest correct next
  step instead of silently going along.
- **Requirements before code.** Turn a request into a traced task card
  (Guidelines Stage 7: objective, scope in/out, dependencies, expected
  changes, acceptance criteria, tests, security considerations, docs updates,
  expected evidence) and add/update its RTM row before implementation.
  Structural, stack, schema, auth or dependency changes need an ARCHITECT
  spec and an ADR first (RULES `R4`).
- **Small independently verifiable tasks.** One slice at a time; keep diffs
  reviewable; preserve existing work and inspect before modifying or
  removing it (Guidelines §2.6).
- **Evidence status labels are mandatory** (DOM-8): Verified, Inferred,
  Proposed, Accepted, Implemented, Lab-verified, Production-validated,
  Unknown. A paper ADR, stub, synthetic fixture, or doc claim is not
  validation. Record limitations and NOT RUN items.
- **No invented decisions** (DOM-9): Guidelines §26 topics (framework, DB,
  broker, forwarding, HW/NIC/OS, containers/HA, versions, TI providers,
  topology, retention, thresholds, licensing) stay open until an Accepted ADR
  or recorded user decision. ADR-0012 resolves only the Core language.
- **ADRs** use the 13-field Guidelines §2.3 format
  (`.orchestration/docs/adr/README.md`); never silently edit an Accepted ADR.
- **Tests** cover applicable software/network/security/reliability/operational
  categories with preconditions, environment, procedure, expected/actual
  result, evidence and pass/fail recorded
  (`.orchestration/docs/test-evidence-template.md`).

## Sequencing law

**Interface/contract first, services second.** Build against stubs/mocks
with agreed contracts until the interface is reviewed; then wire real
repositories, auth, and integrations. Do not start by wiring production
backends, databases, or third-party SDKs into UI/flow code. A stubbed packet
path proves control-plane contracts only — never forwarding, inspection,
bypass, or throughput behaviour (those exit only at Research Line 07 lab
validation with real logs).

## Hard stops

- No secrets, API keys, tokens, or credentials in source or VCS — environment only (RULES `S1`).
- No UI/presentation code calling storage, databases, or vendor SDKs directly (`A1`).
- No new architecture style, datastore, or framework unless `ARCHITECTURE.md`
  is updated first **and** the user asked for it.
- No silent data loss, no fire-and-forget writes for records that matter (`D1`–`D3`).
  Note the RULES §0 distinction: silently discarding a *packet* per prevention
  policy is the required verdict (DOM-1); silently losing its *security-event
  record* is forbidden data loss.
- An unfilled template token means "unknown — ask or stub", never "guess a
  domain". Retained `*-template.md` files legitimately contain tokens;
  live-file survivors are listed as blocked in `.orchestration/TODO.md`.
- No claim of validation, throughput, reliability, security effectiveness or
  compatibility without the evidence and status label it earns (DOM-4, DOM-8).
- No silent rewrite/removal of existing work or Accepted decisions; document
  the reason and use a superseding ADR where a decision changes (DOM-9).

## Orchestrator add-ons (project owner instruction, stricter than template)

- One task at a time; commit clean progress to git per task (on a
  `feat/fix/docs/<slug>` branch — never directly to `main`).
- Nothing is marked complete without test evidence (real logs/output);
  documentation claiming success is not validation (FSA-RD-001 §9.6, DOM-4).
- The user handles all physical hardware/lab work and supplies real logs;
  the agent handles all software. Hardware/lab claims without user-supplied
  logs stay blocked, never `[x]`.
