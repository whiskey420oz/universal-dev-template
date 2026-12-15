# Universal Development Template

A clean, reusable, **language-agnostic** project foundation for LLM-assisted
development: an orchestration control plane, enterprise engineering standards,
and repository hygiene — with nothing tied to a specific language, framework,
or product.

Copy this folder into any new repository (web app, API, desktop app, CLI,
automation tool, cybersecurity platform, …), fill the `{{PLACEHOLDER}}`
tokens, add a stack annex for your language, and every coding agent starts
from the same constraints.

> This file describes the **template**. When you adopt it, replace it with
> your project README (see `.orchestration/docs/project-readme-template.md`).

## Quick start (new project)

1. Copy this whole folder into the new repository root
   (same level as your future `package.json` / `pyproject.toml` / `go.mod` …).
2. Search the repo for `{{` and fill every placeholder.
   The canonical token list is in `AGENTS.md`.
3. Fill `.orchestration/RULES.md` §0 (domain rules) and
   `.orchestration/ARCHITECTURE.md`. Do not invent a domain to fill them —
   leave `{{…}}` until the product exists.
4. Copy `.orchestration/docs/stack-annex-template.md` to
   `.orchestration/docs/stack-annex.md` and fill it for your language
   (build / test / lint / run commands and conventions).
5. Create `.env` from `.env.example`. Never commit secrets.
6. Delete stack sections you do not use from `.gitignore`.
7. Run the validator: `python scripts/validate.py`
   (fix every **ERROR**; warnings are advisory).
8. Replace this README with your project README.

## What is inside

| Path | Job |
| --- | --- |
| `AGENTS.md` | Root router every agent reads first (OpenCode, Cursor, Codex). Load order + persona routing. |
| `.orchestration/` | The control plane: `README`, numbered `RULES`, `ARCHITECTURE`, live `TODO`, six agent personas, docs, skills convention. |
| `.cursor/rules/orchestration.mdc` | Always-on Cursor shim that forces the load order. |
| `opencode.json` | OpenCode config that loads `AGENTS.md` + `RULES.md` as instructions. |
| `.github/` | PR template, issue templates, `CODEOWNERS` template. |
| `.env.example` | Configuration contract — placeholders only, never real secrets. |
| `.gitignore`, `.gitattributes`, `.editorconfig` | Repository hygiene for any stack. |
| `SECURITY.md`, `CONTRIBUTING.md` | Security policy and contribution / Git conventions. |
| `scripts/validate.py` | Checks placeholders, broken links, hardcoded product names, JSON validity, duplicate skills locks. |

## How the orchestration works

```
AGENTS.md → .orchestration/README → .orchestration/RULES
          → ONE persona in .orchestration/agents/ for the task
          → .orchestration/ARCHITECTURE (structure/data/auth changes)
          → .orchestration/TODO (priorities; tick boxes when done)
```

Personas are **role instructions for the coding agent**, not user-facing
chatbots. One human + one agent wear all six hats:

`PROJECT_PLANNER → PM → ARCHITECT → DEVELOPER → REVIEWER → QA → PM`

Per feature: spec (if structural) → implement interface-first with stubs →
wire services → review against numbered RULES → QA sign-off → update TODO.

See `.orchestration/README.md` for the full map once copied.

## Design principles

1. **Language-agnostic core.** The core assumes no language or framework.
   Stack specifics live only in the project's stack annex and `RULES.md` §0.
2. **Security first.** Secrets via environment only; least privilege;
   validate at trust boundaries; threat-model new trust boundaries.
3. **Dependencies point inward.** UI never talks to storage/SDKs directly;
   third parties sit behind adapters.
4. **Interface before services.** Stubs/mocks first, real wiring second.
5. **Rules beat preference.** Numbered rules with IDs (`S1`, `A2`, `C3`…)
   that reviews cite — checklists, not vibes.
6. **No hardcoded product identity in the core.** A validator fails the
   build if a past project's name leaks into `.orchestration/`.

## Provenance

Generalized from a prior Flutter project's orchestration kit
(six-persona control plane, numbered rules, load-order wiring) and a
cybersecurity SOC project's skills governance (registry + phase mapping),
with stack-specific content stripped to placeholders/annexes and known
defects fixed (broken registry paths, duplicate lockfiles, committed
secrets/logs, hardcoded absolute paths). Source projects are not copied;
only the reusable concepts are.

## Extending the template

- **Project rules:** edit `.orchestration/RULES.md` §0 only.
- **Stack rules:** fill `.orchestration/docs/stack-annex.md`.
- **Structure:** keep `ARCHITECTURE.md` as the single source of truth;
  record significant decisions as ADRs in `.orchestration/docs/adr/`.
- **Skills:** follow `.orchestration/skills/README.md`; register every
  skill in `.orchestration/docs/skills-registry.md` with the single
  lockfile at `.orchestration/skills-lock.json`.

## Validation

```bash
python scripts/validate.py            # full check
python scripts/validate.py --strict   # warnings also fail
```

Requires Python 3.9+ (standard library only). On machines without Python,
follow `docs` checklists manually — the validator mirrors them.
