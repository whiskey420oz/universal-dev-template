# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versioning follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- FreshStart Aegis control-plane adoption (Task 1 bootstrap, branch
  `docs/fsa-bootstrap-task1`): filled the universal-dev orchestration
  template from FSA-RD-001 v1.0 — `AGENTS.md`, `.orchestration/README.md`,
  `ARCHITECTURE.md` (two-plane model, Locked/Candidate/Unknown-TODO tags),
  RULES §0 DOM-1…DOM-7, `docs/stack-annex.md` (stack NOT locked), live
  `TODO.md` mapping Research Lines 02–08, project root `README.md`.
- `docs/FSA-RD-001.md`: FreshStart Aegis product research baseline
  (Research Line 01), preserved verbatim from the project owner.
- ADR-0001 (Proposed): validator narrowly allows this project's identity
  and candidate-stack names; all other prior-project tokens remain forbidden.

### Changed

- `scripts/validate.py`: removed `freshstart`/`wazuh`/`opensearch` from the
  core-hygiene `FORBIDDEN` list per ADR-0001 (negative test retained).

<!--
Sections: Added, Changed, Deprecated, Removed, Fixed, Security.
Write user-visible impact first; cite RULES IDs or ADR numbers when relevant.
Template history removed on adoption (2026-12-15); see git history.
-->
