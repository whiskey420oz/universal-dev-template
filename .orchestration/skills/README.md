# Skills Convention — FreshStart Aegis

```text
PURPOSE: Where project agent skills live and how they're structured, pinned and loaded.
READ WHEN: Adding, auditing, or loading a skill.
```

## Layout

```text
.orchestration/skills/
└── <skill-name>/
    └── SKILL.md        # required: frontmatter (name, description) + instructions
```

- One folder per skill, kebab-case names; the folder name is the skill ID.
- `SKILL.md` frontmatter: `name` (matches folder) and `description`
  (when to use it — triggers matter more than detail).
- Keep skills thin: procedure + pointers. Long references go in a
  `references/` subfolders, loaded on demand.
- Bundled scripts/assets are allowed only with provenance recorded in
  `../docs/skills-registry.md` (source + license + pin).

## Rules

1. Register every skill in `../docs/skills-registry.md` and pin it in
   `../skills-lock.json` (the only lockfile: `version`, `skills.<id>` with
   `path`, `sha256`, `source`, `version`).
2. Verify paths resolve and hashes match (`python scripts/validate.py` from
   repo root).
3. Prefer platform/marketplace installs with hashes over anonymous copies;
   project-authored skills record source `project-authored`.
4. Skills are agent instructions, not product features — never ship
   skill content to end users unless the product explicitly requires it.
5. Remove skills unused for a full phase; note removals in `CHANGELOG.md`.

## Loading

- OpenCode discovers `.orchestration/skills` via the `skills` array in
  `opencode.json`.
- Cursor (`.cursor/rules/orchestration.mdc`) and Codex/AGENTS readers load the
  matching `SKILL.md` on demand per `AGENTS.md` and
  `../docs/skills-registry.md`.
- Current project skills: `requirements-gate`, `adr-authoring`,
  `threat-model-fmea`, `go-core-dev`, `verification-evidence`,
  `release-licensing` (see the registry for when to load each).
