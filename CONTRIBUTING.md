# Contributing — FreshStart Aegis

> The binding rules live in `.orchestration/RULES.md`. This file is the
> short human version: how work flows, branch/PR conventions, and quality
> gates. On conflict, RULES wins — then fix this file.

## Workflow

```
PROJECT_PLANNER (phases) → PM (sprint / TODO) → ARCHITECT (spec if structural)
→ DEVELOPER (interface-first, then services) → REVIEWER (gate) → QA (sign-off)
```

Read `AGENTS.md` first, then `.orchestration/README.md`, `RULES.md`, the one
persona file for your task, `ARCHITECTURE.md` (if structural), and `TODO.md`.

## Branches & commits

- Branch from `main`: `feat/<slug>`, `fix/<slug>`, `docs/<slug>`,
  `chore/<slug>`, `hotfix/<slug>`.
- Conventional Commits: `type(scope): summary` — e.g.
  `feat(auth): add session refresh`, `fix(api): reject oversized payloads`.
  Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `security`.
- One logical change per PR. Keep diffs reviewable; split large work.
- Never commit secrets, logs, local databases, or build output
  (see `.gitignore`). Rotate anything committed by accident immediately.

## Pull requests

Use `.github/pull_request_template.md`. Every PR states **what changed and
why**, lists tests run, and self-checks the applicable RULES IDs.
Merges require REVIEWER approval and QA sign-off for Done; no merge with
open Critical/High bugs (RULES `R1`–`R5`). Hotfixes are expedited,
never unreviewed.

## Quality gates (before requesting review)

- Build, lint, and tests pass via the stack annex commands.
- No debug prints / ad-hoc console logging in committed code — use the
  project logger (RULES `C6`).
- No commented-out code, no magic numbers without named constants (`C5`, `C7`).
- Authorization and input-validation paths covered by tests when touched.
- `ARCHITECTURE.md` / `RULES.md` / `TODO.md` updated if structure, rules,
  or priorities changed. Significant decisions recorded as ADRs.

## Documentation

- Public APIs: document contracts, inputs, errors, and examples.
- Behavior changes: update `CHANGELOG.md` [Unreleased] in the same PR.
- Keep docs close to code they describe; delete stale docs aggressively.

## Releases

Follow the release checklist in `.orchestration/docs/engineering-standards.md`.
Tag versions semantically (`vMAJOR.MINOR.PATCH`); note breaking changes.
