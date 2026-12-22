# Skills Registry — FreshStart Aegis

```text
PURPOSE: Single inventory of agent skills: what exists, where, pinned how, when to load.
READ WHEN: Installing/auditing skills, or deciding which skill fits a phase/task.
SOURCE OF TRUTH: This file + .orchestration/skills-lock.json (pin hashes).
```

## Governance rules

1. **One lockfile.** Pins live only in `.orchestration/skills-lock.json`.
   A root-level second lockfile is a defect; the validator flags duplicates.
2. **Verified paths and hashes.** Registry paths are repo-relative and must
   resolve; `scripts/validate.py` checks every registered skill has a lock
   entry whose SHA-256 matches the `SKILL.md` file. (Prior defect: registry
   listed paths that did not exist.)
3. **No anonymous vendoring.** Every skill records source, license, and pin.
   Unknown provenance = do not install.
4. **Load by phase, not by hoarding.** Install the minimum skill set needed;
   unused skill trees rot. Update this registry + lockfile together.
5. **Project-authored skills** are marked `project-authored` in the lockfile;
   their licence follows the repository `LICENSE` until the holder/licence is
   finalized (see TODO Task 21). No third-party skill content is vendored here.

## Registry

| Skill | Category | Path | Source | License | Pin (lockfile key) | When to use |
| --- | --- | --- | --- | --- | --- | --- |
| `requirements-gate` | Planning / Governance | `.orchestration/skills/requirements-gate/` | project-authored | repository `LICENSE` (holder TBD) | `requirements-gate` | Before starting/accepting any task: requirement source, unresolved decisions, acceptance criteria, RTM row |
| `adr-authoring` | Architecture / Governance | `.orchestration/skills/adr-authoring/` | project-authored | repository `LICENSE` (holder TBD) | `adr-authoring` | Writing/reviewing/superseding an ADR with the 13 Guidelines fields and verification |
| `threat-model-fmea` | Security / Reliability | `.orchestration/skills/threat-model-fmea/` | project-authored | repository `LICENSE` (holder TBD) | `threat-model-fmea` | New trust boundary (`S6`), auth/API/ingestion/tenancy changes, FMEA/reliability analysis |
| `go-core-dev` | Implementation | `.orchestration/skills/go-core-dev/` | project-authored | repository `LICENSE` (holder TBD) | `go-core-dev` | Any Go Core code/test change: layering, persistence guarantees, gates and evidence |
| `verification-evidence` | QA / Evidence | `.orchestration/skills/verification-evidence/` | project-authored | repository `LICENSE` (holder TBD) | `verification-evidence` | Test plans/records, TODO evidence, QA sign-off, claim honesty, lab/NOT RUN handling |
| `release-licensing` | Release / Compliance | `.orchestration/skills/release-licensing/` | project-authored | repository `LICENSE` (holder TBD) | `release-licensing` | Adding/upgrading dependencies, SBOM/govulncheck, licence/redistribution review, release checklist |

## Task/phase → skill map

| Phase / task | Typical skill categories | Concrete skills |
| --- | --- | --- |
| Planning / design | Requirements, governance, ADR | `requirements-gate`, `adr-authoring` |
| Security / threat modelling | Threat model, FMEA | `threat-model-fmea` |
| Interface build / implementation | Stack conventions, testing | `go-core-dev`, `verification-evidence` |
| QA / release | Evidence, SBOM, licensing | `verification-evidence`, `release-licensing` |
| Ops (as needed) | Deployment/observability — add only when a platform is chosen | *(none yet; add an ADR first)* |

Rule of thumb: `requirements-gate` before implementation; `threat-model-fmea`
before merging a new boundary; `verification-evidence` before claiming done;
`release-licensing` before adding dependencies or releasing.

## How agents load skills

- **OpenCode:** `opencode.json` lists `./.orchestration/skills` in `skills`, so
  `SKILL.md` files are discovered/advertised and loaded by ID.
- **Cursor:** `.cursor/rules/orchestration.mdc` (always-on) tells the agent to
  consult this registry and read the matching `SKILL.md`.
- **Codex / other AGENTS readers:** root `AGENTS.md` carries the same step.

## Adding / updating a skill

1. Create/update `.orchestration/skills/<skill-name>/SKILL.md` with YAML
   frontmatter `name` (matches folder) and `description` (when to use it).
2. Add a registry row above (source + licence mandatory).
3. Add/update the entry in `.orchestration/skills-lock.json` with `path`,
   `sha256` of `SKILL.md`, `source`, and `version`.
4. Run `python scripts/validate.py` from repo root; fix errors.
5. Note the change in `CHANGELOG.md` [Unreleased].
