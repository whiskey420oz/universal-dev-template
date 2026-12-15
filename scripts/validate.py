#!/usr/bin/env python3
"""Validate the Universal Development Template.

Checks (ERROR = fail, WARN = advisory unless --strict):
  1. Required template files exist.
  2. Markdown relative links resolve to existing files.
  3. Core files contain no hardcoded prior-project identities or absolute paths.
  4. JSON files parse (opencode.json, skills lockfile).
  5. Exactly one skills lockfile, at .orchestration/skills-lock.json.
  6. Cursor rule frontmatter declares alwaysApply.
  7. Lists remaining {{PLACEHOLDER}} tokens (template is unfilled = WARN).

Usage: python scripts/validate.py [--strict]
Exit code 0 = clean (or warnings only, unless --strict), 1 = errors.
Standard library only; Python 3.9+.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
STRICT = "--strict" in sys.argv

REQUIRED = [
    "README.md",
    "AGENTS.md",
    "opencode.json",
    "SECURITY.md",
    "CONTRIBUTING.md",
    "CHANGELOG.md",
    ".env.example",
    ".gitignore",
    ".cursor/rules/orchestration.mdc",
    ".github/pull_request_template.md",
    ".github/CODEOWNERS",
    ".orchestration/README.md",
    ".orchestration/RULES.md",
    ".orchestration/ARCHITECTURE.md",
    ".orchestration/TODO.md",
    ".orchestration/skills-lock.json",
    ".orchestration/docs/README.md",
    ".orchestration/docs/engineering-standards.md",
    ".orchestration/docs/skills-registry.md",
    ".orchestration/docs/stack-annex-template.md",
    ".orchestration/docs/adr/README.md",
    ".orchestration/docs/threat-model-template.md",
    ".orchestration/docs/project-readme-template.md",
    ".orchestration/skills/README.md",
    "scripts/validate.py",
] + [f".orchestration/agents/{n}.md" for n in
     ("ARCHITECT", "DEVELOPER", "REVIEWER", "QA", "PM", "PROJECT_PLANNER")]

# Prior-project / stack identities that must never leak into the core.
# Scoped to core paths below; root README provenance stays generic too.
# Adoption note (ADR-0001): this repo IS FreshStart Aegis, so its own name
# and its FSA-RD-001 candidate-stack names (wazuh, opensearch) are legitimate
# in core files and are no longer forbidden. Every other prior-project
# identity below remains forbidden.
FORBIDDEN = [
    r"\bbasa\b", r"marungko", r"\bbibo\b",
    r"\bhive\b", r"firestore", r"riverpod", r"gorouter",
    r"drizzle", r"next\.js", r"depEd", r"phil-iri", r"\blrn\b",
]

CORE_FILES = ["AGENTS.md", "opencode.json"]
CORE_DIRS = [".orchestration", ".cursor", ".github"]

errors: list[str] = []
warnings: list[str] = []


def rel(p: Path) -> str:
    return str(p.relative_to(ROOT)).replace("\\", "/")


def read(p: Path) -> str:
    return p.read_text(encoding="utf-8", errors="replace")


def core_text_files() -> list[Path]:
    files = [ROOT / f for f in CORE_FILES if (ROOT / f).exists()]
    for d in CORE_DIRS:
        base = ROOT / d
        if base.exists():
            files += [p for p in base.rglob("*") if p.is_file()]
    return files


def check_required() -> None:
    for r in REQUIRED:
        if not (ROOT / r).exists():
            errors.append(f"missing required file: {r}")


LINK_RE = re.compile(r"\[[^\]]*\]\(([^)]+)\)")


def check_links() -> None:
    for md in ROOT.rglob("*.md"):
        if ".git" in md.parts:
            continue
        for m in LINK_RE.finditer(read(md)):
            target = m.group(1).strip().strip("<>").split()[0]
            if target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            target = target.split("#")[0]
            if not target:
                continue
            resolved = (md.parent / target).resolve()
            if not resolved.exists():
                errors.append(f"broken link in {rel(md)}: {m.group(1).strip()}")


def check_core_hygiene() -> None:
    pats = [re.compile(p, re.IGNORECASE) for p in FORBIDDEN]
    abs_win = re.compile(r"[A-Za-z]:\\")
    for f in core_text_files():
        try:
            text = read(f)
        except OSError:
            continue
        for pat in pats:
            m = pat.search(text)
            if m:
                errors.append(f"hardcoded identity '{m.group(0)}' in core file {rel(f)}")
        if abs_win.search(text):
            errors.append(f"absolute Windows path in core file {rel(f)}")


def check_json() -> None:
    for j in ["opencode.json", ".orchestration/skills-lock.json"]:
        p = ROOT / j
        if p.exists():
            try:
                json.loads(read(p))
            except json.JSONDecodeError as exc:
                errors.append(f"invalid JSON in {j}: {exc}")


def check_single_lockfile() -> None:
    found = [str(p.relative_to(ROOT)) for p in ROOT.rglob("skills-lock.json")
             if ".git" not in p.parts]
    # Also catch the common misspelling variant used by some tools.
    found += [str(p.relative_to(ROOT)) for p in ROOT.rglob("skills_lock.json")
              if ".git" not in p.parts]
    if len(found) > 1:
        errors.append(f"multiple skills lockfiles (keep exactly one): {found}")
    elif found and found[0].replace("\\", "/") != ".orchestration/skills-lock.json":
        errors.append(f"skills lockfile in wrong location (want .orchestration/skills-lock.json): {found[0]}")


def check_cursor_rule() -> None:
    p = ROOT / ".cursor/rules/orchestration.mdc"
    if p.exists() and "alwaysApply: true" not in read(p):
        errors.append("Cursor rule missing 'alwaysApply: true' frontmatter")


PLACEHOLDER_RE = re.compile(r"\{\{[A-Z_]+\}\}")


def check_placeholders() -> None:
    hits: dict[str, list[str]] = {}
    for p in ROOT.rglob("*"):
        if not p.is_file() or ".git" in p.parts or p.name == "validate.py":
            continue
        try:
            text = read(p)
        except (OSError, UnicodeDecodeError):
            continue
        for tok in set(PLACEHOLDER_RE.findall(text)):
            hits.setdefault(tok, []).append(rel(p))
    if hits:
        warnings.append("unfilled placeholders (fill on adoption):")
        for tok in sorted(hits):
            warnings.append(f"  {tok}: {', '.join(sorted(set(hits[tok])))}")


def main() -> int:
    check_required()
    check_links()
    check_core_hygiene()
    check_json()
    check_single_lockfile()
    check_cursor_rule()
    check_placeholders()

    for w in warnings:
        print(f"WARN  {w}")
    for e in errors:
        print(f"ERROR {e}")
    if errors or (STRICT and warnings):
        print(f"\nFAIL: {len(errors)} error(s), {len(warnings)} warning line(s).")
        return 1
    print(f"\nOK: template structure valid ({len(warnings)} warning line(s)).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
