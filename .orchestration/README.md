# .orchestration — FreshStart Aegis

```text
PURPOSE: Project control plane for coding agents and humans.
NOT: An in-app chatbot. NOT: product documentation (that's the repo README).
READ WHEN: Start of every session, after AGENTS.md.
```

## One-line product

Proposed integrated network defense + SOC platform: dedicated inline
appliance between the existing firewall and the internal network; plug-and-play
objective; forwarding architecture pending Research Line 02 + lab testing.

| Field | Value |
| --- | --- |
| Project | FreshStart Aegis |
| Users | Authorized appliance operators/admins + SOC personnel (roles/RBAC Unknown-TODO, RL05/RL08) |
| Stack | **Core implementation: Go** (ADR-0012 Accepted, 2026-12-19; M0–M4 landed). **Components: candidates only, not selected** — see `docs/stack-annex.md` + `ARCHITECTURE.md` |
| Auth | Unknown-TODO — stub identity port until RL05 decides (ADR-0005 Proposed) |
| Data stores | ADR-0010 **Proposed** (SQLite local / PostgreSQL central / OpenSearch derived / JSONL archive), not Accepted; SQLite stores implemented for Core baseline, sizing/residency inputs owed |
| Deployment | Physical inline appliance concept alongside existing firewall; HW/L2-vs-L3/fail-mode Unknown-TODO (RL02/RL03) |

Product scope sources: repo-root `docs/FSA-RD-001.md` (FSA-RD-001 v1.0) and
`guidelines/FRESHSTART AEGIS.pdf` (Project Initialization Package v1.0; text
reading copy `docs/guidelines-v1-project-initialization.md`). Framework
readiness assessment and next foundation objective: `docs/guidelines-readiness.md`.

## How this kit works

There is no separate human per role. Each `agents/*.md` is a **persona**:
mindset, authority, and Definition of Done. Open **one** persona per task
so architecture, sprint chatter, and implementation do not mix in one reply.

```text
New feature / bugfix            →  agents/DEVELOPER.md
Architecture / schema / deps    →  agents/ARCHITECT.md
PR / merge quality              →  agents/REVIEWER.md
Test plan / sign-off            →  agents/QA.md
Priority / sprint / scope       →  agents/PM.md
Phases / roadmap / dependencies →  agents/PROJECT_PLANNER.md
```

## Folder map

```text
.orchestration/
├── README.md              # this file — map of the kit
├── RULES.md               # numbered non-negotiables (S/A/C/D/R + §0 domain)
├── ARCHITECTURE.md        # layers, source tree, data flow, auth, config
├── TODO.md                # live tasks by phase and persona
├── skills-lock.json       # single pinned skills lockfile (only location)
├── agents/                # six persona role files
├── docs/                  # standards, templates, ADRs, skills registry, RTM, risk register
└── skills/                # project skills (see skills/README.md + docs/skills-registry.md)
```

After picking one persona, load the matching skill from `.orchestration/skills/`
(registry: `docs/skills-registry.md`; OpenCode discovers the folder via
`opencode.json`; Cursor/Codex read `SKILL.md` directly). Typical flow:
`requirements-gate` → `adr-authoring` / `threat-model-fmea` → `go-core-dev` →
`verification-evidence` → `release-licensing`.

Repo root also has `AGENTS.md` (load first),
`.cursor/rules/orchestration.mdc` (Cursor always-on shim), and
`opencode.json` (OpenCode instructions). Codex reads `AGENTS.md` natively.
Product research baseline: `docs/FSA-RD-001.md` at repo root (not under
`.orchestration/` — it is a product document, not control-plane method).

## Collaboration flow

```text
PROJECT_PLANNER ──(phase gates)──► PM
                                    │
              ARCHITECT ───► DEVELOPER ──────► REVIEWER
                    │              │               │
                    └──────────► QA ──────► PM (sprint report)
```

Per feature: Planner/PM task → Architect spec if structural → Developer
(interface with stubs, then services) → Reviewer → QA → TODO updated.

## Core principles (generic)

1. **Dependencies point inward** — presentation/UI never touches storage
   or vendor SDKs directly (RULES `A1`).
2. **Contract before services** — stubs/mocks until the interface is
   agreed, then real wiring. Works for UIs, APIs, CLIs, and pipelines.
3. **Rules beat preference** — `RULES.md` wins over speed; cite IDs.
4. **Security by default** — secrets via environment, least privilege,
   validate at boundaries, nothing sensitive in logs (`S1`–`S7`).
5. **No silent data loss** — acknowledge before discarding queued work
   (`D1`–`D3`). Packet discard per prevention policy is DOM-1, not loss.
6. **Document as you build** — keep `ARCHITECTURE.md`, `RULES.md`, and
   `TODO.md` current; significant decisions become ADRs.
7. **Domain law first** — RULES §0 (DOM-1…DOM-9, from FSA-RD-001 §§6/9.6/10
   and Guidelines v1.0 §2.5/§26) is the highest precedence; template web-app
   rules are scoped to the management/control plane where they conflict with
   the inline packet path.
8. **Evidence labels, no invention** — every claim carries a DOM-8 evidence
   status label; unresolved §26 decisions stay open until an Accepted ADR or
   recorded user decision (DOM-9). Challenge weak assumptions; do not agree
   automatically.

## Getting started (new session)

1. Read root `AGENTS.md`, then this file.
2. Read `RULES.md` — memorize the Quick Reference Card (incl. DOM-8/DOM-9).
3. Read your active persona file in `agents/`.
4. Read `ARCHITECTURE.md` for structure/data/auth context.
5. Check `TODO.md` for current phase and tasks.
6. Load the matching skill(s) per `docs/skills-registry.md` (e.g.
   `requirements-gate` before starting a task; `verification-evidence` before
   claiming done).
