# Stack Annex — {{PROJECT_NAME}} (template: copy to `stack-annex.md`)

```text
PURPOSE: The ONLY place stack-specific commands and conventions live.
READ WHEN: Building, testing, linting, or running anything.
RULE: Core .orchestration stays language-agnostic. If it's Python/TS/Java/Go/
      Rust/C++/PHP-specific, it belongs here (or in RULES §0), never in core files.
```

## Language & framework

- Language / runtime: *(fill — e.g. the value of `{{STACK}}` once chosen)*
- Framework(s): *(fill)*
- Package manager + lockfile: *(fill — lockfile is committed)*

## Commands (copy-paste exact; keep current)

| Task | Command |
| --- | --- |
| Install deps | *(fill)* |
| Run (dev) | *(fill)* |
| Build | *(fill)* |
| Test (unit) | *(fill)* |
| Test (integration/e2e) | *(fill)* |
| Lint / format-check | *(fill)* |
| Format (write) | *(fill)* |
| Dependency audit | *(fill)* |
| Database migrations | *(fill, if any)* |

## Conventions for this stack

- Naming, module layout, error types, logging calls: *(fill, link linter/formatter config)*
- Layer mapping: how `ARCHITECTURE.md` layers map to real packages/folders: *(fill)*
- Entry points: *(fill — binary, server, UI shell, job runner…)*

## Stack-specific RULES additions

Add numbered rules here only if universal RULES cannot express them.
Otherwise reference universal IDs (`S1`, `A2`, `C9`…) directly.

| ID | Rule |
| --- | --- |
| — | — |

## Environment variables used by this stack

Mirror `.env.example`. List keys added for this stack only.

## CI wiring

Point to the workflow/pipeline file and list gates (see
`engineering-standards.md` → CI expectations). No production secrets in CI.
