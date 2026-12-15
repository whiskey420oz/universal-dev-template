# ADR-0001: Validator allows this project's own identity and candidate-stack names

<!-- FSA-RD-001 §10 fields are included in full; the adr/README.md template
     omits some of them (standards, verification, test results, approval).
     Amending that template is a separate task — see TODO blocked items. -->

- **Decision ID:** ADR-0001
- **Status:** Proposed (implemented on branch `docs/fsa-bootstrap-task1`; not merged to `main` pending user approval)
- **Date:** 2026-12-15
- **Deciders:** Orchestrator (per ARCHITECT + PROJECT_PLANNER recommendations; REVIEWER + QA consulted)

## 1. Problem being solved

`scripts/validate.py` (`FORBIDDEN`, core-hygiene check) rejected the strings
`freshstart`, `wazuh`, and `opensearch` (case-insensitive) in every core file
(`AGENTS.md`, `.orchestration/`, `.cursor/`, `.github/`, `opencode.json`).
That list exists so a *generic template* does not leak a prior project's
identity. On adoption by FreshStart Aegis those three strings are this
project's own name and FSA-RD-001 §4 candidate technologies, so filling the
template placeholders as `.orchestration/TODO.md` requires ("zero ERRORs",
bootstrap item) was impossible without either leaving core files as
codename-only stubs — contradicting `ARCHITECTURE.md` as single source of
truth — or changing the validator.

## 2. Available alternatives

- **(a) Narrowly remove** `freshstart`, `wazuh`, `opensearch` from
  `FORBIDDEN`; keep all other prior-project tokens forbidden. *(Selected)*
- **(b) Keep the validator unchanged** and use codenames/short names in core
  files. Rejected: `AGENTS.md`/`ARCHITECTURE.md` could not name the project
  or its candidate stack, defeating their router/source-of-truth role.
- **(c) Exclude specific files** (e.g. `ARCHITECTURE.md`) from the hygiene
  check. Rejected: broader carve-out than (a), weaker leak protection.

## 3. Selected approach

Option (a), scoped to exactly those three tokens, with the rationale recorded
in a comment at the `FORBIDDEN` list in `scripts/validate.py`.

## 4. Technical justification

The forbidden list guards against *other* projects' identities leaking into
this repo's core. FreshStart Aegis / Wazuh / OpenSearch are not other
projects here — they are the adopting project's identity and candidates
(FSA-RD-001 §§1, 4). All remaining tokens in `FORBIDDEN` (see
`scripts/validate.py` — deliberately not enumerated here, because the
core-hygiene check scans this file too) stay forbidden and are covered by
a negative test (§8).

## 5. Applicable standards

- `.orchestration/RULES.md`: `R4` (architect acknowledgment for contract
  changes), `C7` (tool-enforced style/validation).
- FSA-RD-001 §10 (ADR contents), §9.6 (evidence-based engineering).
- `.orchestration/ARCHITECTURE.md` rule: code and this file must not
  contradict — the validator is tooling that enforces this file, so it is
  adapted in the same change.

## 6. Risks and limitations

- Leak protection for the three removed tokens is intentionally gone; a
  future *different* project copying this repo must re-add its own list.
- Wazuh/OpenSearch remain **candidates**, not selected stack (FSA-RD-001
  §4: pending compatibility/performance/security/maintenance/licensing
  evaluation). Allowing the names does not imply selection.

## 7. Verification procedure

1. `python scripts/validate.py` — expect exit 0, zero ERROR lines.
2. Negative test: place a still-forbidden token (any remaining `FORBIDDEN`
   entry in `scripts/validate.py`, not enumerated here) in a core file,
   re-run validator — expect an ERROR naming that file; remove it.
3. `python scripts/validate.py --strict` — recorded; expected to fail while
   approved-unknown placeholders remain (that output is the remaining-work
   list, not a Task 1 failure).

## 8. Test results

Recorded in the Task 1 commit message / orchestrator report for
`docs/fsa-bootstrap-task1` (validator exit codes and ERROR/WARN counts from
the runs in §7, executed 2026-12-15). Raw logs are not committed
(`.gitignore` excludes `*.log`); the tracked summary is this ADR plus the
commit message.

## 9. Approval status

Proposed. Awaits explicit user approval before merge to `main`.
