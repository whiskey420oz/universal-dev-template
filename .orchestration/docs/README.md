# Docs Index — FreshStart Aegis

```text
PURPOSE: Everything that outgrows ARCHITECTURE.md lives here.
READ WHEN: Writing standards, decisions, templates, or runbooks.
```

| Doc | Use |
| --- | --- |
| `engineering-standards.md` | Git, testing, logging/errors, config, CI, release standards (binding via RULES). |
| `stack-annex.md` | Stack commands/conventions (currently NOT locked — TBD fields name deciding RL/ADR). Copy `stack-annex-template.md` if restarting. |
| `skills-registry.md` | How agent skills are registered, pinned, and mapped to phases. |
| `adr/README.md` | Architecture Decision Records — when and how to write one. |
| `threat-model-template.md` | Short threat model for new trust boundaries (RULES `S6`). |
| `project-readme-template.md` | Copy to repo root as the project README on adoption. |

Rules of the road:

- One topic per file; link, don't duplicate. `RULES.md` is law;
  these docs explain how to comply.
- Templates in this folder are copied and filled — filled copies drop the
  `-template` suffix (except ADRs, which are numbered).
- Delete stale docs in the same PR that obsoletes them.
