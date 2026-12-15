# TODO — {{PROJECT_NAME}} Live Task Tracker

```text
PURPOSE: Live task list owned by PM. Agents check this before coding and tick items when done.
READ WHEN: Start of work. Update when a task finishes or blocks.
SEQUENCING: Interface/contract (stubs/mocks) first. Services/integrations second.
```

Legend: `[ ]` not started · `[~]` in progress · `[x]` done · `[!]` blocked (note why)

Priority: P0 critical · P1 important · P2 later
Layer: Interface · Service

---

## Template bootstrap (delete section when adoption is complete)

- [ ] Replace every `{{PLACEHOLDER}}` (search repo for `{{`)
- [ ] Fill `RULES.md` §0 (domain rules) — or record why deferred
- [ ] Fill `ARCHITECTURE.md` (stack, auth, data, deployment, source tree)
- [ ] Copy `docs/stack-annex-template.md` to `docs/stack-annex.md` and fill stack commands
- [ ] Create `.env` from `.env.example`; confirm `.gitignore` covers secrets/logs/build output
- [ ] Replace root `README.md` with the project README (`docs/project-readme-template.md`)
- [ ] Run `python scripts/validate.py` — zero ERRORs
- [ ] Delete unused `.gitignore` stack sections and irrelevant issue templates

---

## Phase 1 — Planning

- [ ] Product one-pager (name, users, problem, success metrics)
- [ ] Stack + data stores + deployment shape decided (ADR if significant)
- [ ] Auth model and tenancy decided (or stub boundary defined)

### ARCHITECT

- [ ] Layer diagram + source tree sketch in `ARCHITECTURE.md`
- [ ] Data model / API contract sketch (interfaces and error modes)

### PM

- [ ] Backlog prioritized (P0/P1/P2) with acceptance criteria on P0/P1
- [ ] Milestones mapped to real-world calendar constraints

## Phase 2 — Design

- [ ] Contracts locked: entry points, domain operations, data ports
- [ ] Schema/migration sketch (if persistent data)
- [ ] Config/env contract (`.env.example`) finalized
- [ ] Threat model for new trust boundaries (RULES `S6`), if any

## Phase 3 — Interface build (stubs/mocks first)

- [ ] Entry points (UI/routes/CLI/jobs) built against stub services
- [ ] Shared components/utilities extracted only when reused
- [ ] Navigation/flows work end-to-end on stubs

## Phase 4 — Services & integration

- [ ] Repositories/data layer replace stubs
- [ ] Auth live behind adapter; authorization enforced server-side (`S5`)
- [ ] Integrations wired through adapters (`A5`); queues acknowledge before discard (`D2`)
- [ ] Migrations + rollback tested (`D4`)

## Phase 5 — QA & validation

- [ ] Unit tests for domain logic; integration tests for data/auth paths
- [ ] Error/empty/loading (or failure) states verified — no blank/crash paths
- [ ] Regression pass on main flows; security checks per `SECURITY.md`
- [ ] QA sign-off recorded (RULES `R5`)

## Phase 6 — Release

- [ ] Release checklist in `docs/engineering-standards.md` completed
- [ ] `CHANGELOG.md` updated; version tagged
- [ ] Monitoring/logging/backups verified live

---

## Open bugs

| Bug ID | Severity | Description | Status |
| --- | --- | --- | --- |
| — | — | None yet | — |

## Decisions log

| Date | Decision | Persona | Rationale |
| --- | --- | --- | --- |
| — | — | — | — |
