# Skills Registry — FreshStart Aegis

```text
PURPOSE: Single inventory of agent skills: what exists, where, pinned how, when to load.
READ WHEN: Installing/auditing skills, or deciding which skill fits a phase.
SOURCE OF TRUTH: This file + .orchestration/skills-lock.json (pin hashes).
```

## Governance rules (learned from prior projects — do not repeat their defects)

1. **One lockfile.** Pins live only in `.orchestration/skills-lock.json`.
   A root-level second lockfile is a defect; the validator flags duplicates.
2. **Verified paths.** Registry paths are repo-relative and must resolve.
   (Prior defect: registry listed `.agents/<name>` while files lived in
   `.agents/skills/<name>` — every link broken.)
3. **No anonymous vendoring.** Every skill records source, license, and pin.
   Unknown provenance = do not install.
4. **Load by phase, not by hoarding.** Install the minimum skill set for
   the current phase; see the phase map below. Unused skill trees rot.
5. **Template ships no vendored skills.** Copy skills in per project,
   register them here, then delete this note's template rows.

## Registry (fill on adoption)

| Skill | Category | Path | Source (repo/URL) | License | Pin (lockfile key) | When to use |
| --- | --- | --- | --- | --- | --- | --- |
| *(example)* `example-skill` | Testing | `.orchestration/skills/example-skill/` | *(fill)* | *(fill)* | `example-skill` | E2E browser checks before release |

## Phase → skill map (generalized)

| Phase | Typical skill categories |
| --- | --- |
| Planning / Design | Threat modeling, architecture review, documentation templates |
| Interface build | UI/design-system, accessibility, component patterns |
| Services integration | Security best-practices (per stack), API/docs lookup |
| QA / Release | E2E testing, browser automation, CI fixing, PR-comment handling |
| Ops (as needed) | Observability/error tracking, deployment for the chosen platform |

Rule of thumb: security + testing skills before merges; design skills at
interface phase; deployment skills only when a platform is actually chosen.

## Adding / updating a skill

1. Vendor or link it under `.orchestration/skills/<name>/` (see `../skills/README.md`).
2. Add a registry row above (source + license mandatory).
3. Pin it in `.orchestration/skills-lock.json` (hash or version per tooling).
4. Run `python scripts/validate.py` from repo root; fix errors.
5. Note the change in `CHANGELOG.md` [Unreleased].
