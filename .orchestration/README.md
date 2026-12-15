# .orchestration — {{PROJECT_NAME}}

```text
PURPOSE: Project control plane for coding agents and humans.
NOT: An in-app chatbot. NOT: product documentation (that's the repo README).
READ WHEN: Start of every session, after AGENTS.md.
```

## One-line product

{{ONE_LINE_PURPOSE}}

| Field | Value |
| --- | --- |
| Project | {{PROJECT_NAME}} |
| Users | {{USERS}} |
| Stack | {{STACK}} |
| Auth | {{AUTH_MODEL}} |
| Data stores | {{DATA_STORES}} |
| Deployment | {{DEPLOYMENT_MODEL}} |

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
├── docs/                  # standards, templates, ADRs, skills registry
└── skills/                # optional project skills (see skills/README.md)
```

Repo root also has `AGENTS.md` (load first),
`.cursor/rules/orchestration.mdc` (Cursor always-on shim), and
`opencode.json` (OpenCode instructions). Codex reads `AGENTS.md` natively.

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
   (`D1`–`D3`).
6. **Document as you build** — keep `ARCHITECTURE.md`, `RULES.md`, and
   `TODO.md` current; significant decisions become ADRs.
7. **{{DOMAIN_RULES}}** — replace with this product's highest law.

## Getting started (new session)

1. Read root `AGENTS.md`, then this file.
2. Read `RULES.md` — memorize the Quick Reference Card.
3. Read your active persona file in `agents/`.
4. Read `ARCHITECTURE.md` for structure/data/auth context.
5. Check `TODO.md` for current phase and tasks.
