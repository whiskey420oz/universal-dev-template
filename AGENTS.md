# AGENTS.md — {{PROJECT_NAME}}

> **For coding agents (OpenCode, Cursor, Codex, and any AGENTS.md reader).**
> Read this file first in every new session. Then follow the load order.
> Do not skip to writing code.

## What this project is

**{{PROJECT_NAME}}** — {{ONE_LINE_PURPOSE}}

- Users: {{USERS}}
- Stack: {{STACK}} (see `.orchestration/docs/stack-annex.md`)
- Auth model: {{AUTH_MODEL}}
- Data stores: {{DATA_STORES}}
- Deployment: {{DEPLOYMENT_MODEL}}

Files under `.orchestration/agents/` are **role instructions for you**
(how to architect, build, review, test). They are not user-facing bots.
This project is **only** what the filled fields above say. If they still
contain `{{…}}`, the domain is unknown: ask, stub, or leave a TODO —
never invent a product or copy another project's content.

## Load order (mandatory)

1. This file (`AGENTS.md`)
2. `.orchestration/README.md` — map of the control plane
3. `.orchestration/RULES.md` — numbered laws; cite IDs (`S1`, `A2`, `C3`) in reviews
4. **One** persona file for the current task (table below)
5. `.orchestration/ARCHITECTURE.md` — before any layer, folder, schema, auth, or API change
6. `.orchestration/TODO.md` — do not invent priorities; tick boxes when work finishes

Tool wiring: Cursor loads `.cursor/rules/orchestration.mdc` (always-on shim
to this order). OpenCode loads this file and `RULES.md` via `opencode.json`.
Codex reads `AGENTS.md` natively. All three converge here — this file wins
on conflict; fix shims, don't fork instructions per tool.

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

## Sequencing law

**Interface/contract first, services second.** Build against stubs/mocks
with agreed contracts until the interface is reviewed; then wire real
repositories, auth, and integrations. Do not start by wiring production
backends, databases, or third-party SDKs into UI/flow code.

## Hard stops

- No secrets, API keys, tokens, or credentials in source or VCS — environment only (RULES `S1`).
- No UI/presentation code calling storage, databases, or vendor SDKs directly (`A1`).
- No new architecture style, datastore, or framework unless `ARCHITECTURE.md`
  is updated first **and** the user asked for it.
- No silent data loss, no fire-and-forget writes for records that matter (`D1`–`D3`).
- Unfilled `{{PLACEHOLDER}}` means "unknown — ask or stub", never "guess a domain".

## Placeholders (fill on adoption, then delete this list)

`{{PROJECT_NAME}}` · `{{ONE_LINE_PURPOSE}}` · `{{USERS}}` · `{{STACK}}` ·
`{{AUTH_MODEL}}` · `{{DATA_STORES}}` · `{{DEPLOYMENT_MODEL}}` ·
`{{DOMAIN_RULES}}` · `{{CONFLICT_POLICY}}` · `{{SOURCE_TREE}}` ·
`{{COPYRIGHT_HOLDER}}` · `{{SECURITY_CONTACT}}` · `{{OWNER_HANDLE}}`

Search the repo for `{{` to find every occurrence.
