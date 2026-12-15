# Skills Convention — {{PROJECT_NAME}}

```text
PURPOSE: Where project agent skills live and how they're structured.
READ WHEN: Adding, auditing, or loading a skill.
```

## Layout

```text
.orchestration/skills/
└── <skill-name>/
    └── SKILL.md        # required: frontmatter (name, description) + instructions
```

- One folder per skill, kebab-case names.
- `SKILL.md` frontmatter: `name` (matches folder) and `description`
  (when to use it — triggers matter more than detail).
- Keep skills thin: procedure + pointers. Long references go in
  `references/` subfolders, loaded on demand.
- Bundled scripts/assets are allowed only with provenance recorded in
  `../docs/skills-registry.md` (source + license + pin).

## Rules

1. Register every skill in `../docs/skills-registry.md` and pin it in
   `../skills-lock.json` (the only lockfile).
2. Verify paths resolve (`python scripts/validate.py` from repo root).
3. Prefer platform/marketplace installs with hashes over anonymous copies.
4. Skills are agent instructions, not product features — never ship
   skill content to end users unless the product explicitly requires it.
5. Remove skills unused for a full phase; note removals in `CHANGELOG.md`.
