# Engineering Standards — FreshStart Aegis

```text
PURPOSE: How the RULES are satisfied in practice. RULES.md is law; this doc is method.
READ WHEN: Setting up CI, writing tests/logs, preparing a release, reviewing infra changes.
```

## Git & version control

- `main` is always releasable. Work on `feat/fix/docs/chore/hotfix/<slug>` branches.
- Conventional Commits (`type(scope): summary`). One logical change per PR.
- Protect `main`: required review + green checks (RULES `R1`–`R5`).
- Lockfiles are committed; build output, logs, local DBs, and secrets never are (`.gitignore`).
- Tags: SemVer (`vMAJOR.MINOR.PATCH`). Breaking changes bump MAJOR and are called out in `CHANGELOG.md`.

## Testing & validation

Pyramid (adapt tools per stack annex; intent is mandatory, tooling is local):

| Layer | Covers | Gate |
| --- | --- | --- |
| Unit | Domain logic, pure functions | Every PR |
| Integration | Data layer, auth, adapters vs fakes/stubs | Every PR touching those paths |
| End-to-end | Main journeys, failure/degraded modes | Release candidate + nightly if available |
| Security | Validation, authorization, secret-leak scans | Release; `S7` dependency audit before release |

Rules: tests ship with the feature (`C9`); flaky tests are bugs — fix or
quarantine with a linked issue same sprint; never weaken a test to merge.

## Error handling & logging

- Expected failures: typed/domain errors mapped at entry points to safe,
  actionable messages. Unexpected failures: logged with context
  (correlation ID, operation, codes) and surfaced generically (`A6`, `C10`).
- Structured logs; levels: `error` (act now), `warn` (degraded), `info`
  (normal milestones), `debug` (off in production by default).
- Never log secrets/PII beyond strict necessity (`S4`). Redact at the logger.
- No naked `catch-all → return success`. Fail closed on auth/validation (`S3`, `S5`).

## Configuration & secrets

- Environment/secret-manager only (`S1`, `A4`); validate at startup, fail fast.
- `.env.example` documents every key (purpose, required?, example shape — never real values).
- Separate configs per environment; production secrets never share dev defaults.
- Suspected leak = rotate first, investigate second (`SECURITY.md`).

## CI expectations (tool-agnostic minimum)

Every stack annex should wire CI (or an equivalent pre-merge gate) to run:
build → lint/format-check → tests → dependency/security audit → artifact scan
where applicable. Minimal illustrative shape (adapt; do not copy blindly):

```yaml
# jobs: checkout → install (locked deps) → lint → test → audit → build
# Keep runs hermetic: no production secrets in CI; use scoped CI tokens only.
# A red gate blocks merge (R2). Cache deps, never cache trust.
```

## Documentation & change management

- `ARCHITECTURE.md` = current truth; ADRs = why it became truth.
- `CHANGELOG.md` [Unreleased] updated in the same PR as behavior changes.
- Breaking changes: migration note + version bump + comms in release notes.

## Release checklist

- [ ] Full test suite + regression on main journeys green
- [ ] Dependency/security audit clean or waivers recorded (`S7`)
- [ ] Migrations tested with rollback; backup restored once (`D4`, `D6`)
- [ ] Config/secrets verified per environment; debug flags off (`S8`)
- [ ] Health/readiness + error reporting live (`A9`)
- [ ] `CHANGELOG.md` finalized; version tagged; rollback plan stated

## Scalability notes

Design for the next order of magnitude, build for the current one:
keep hot paths stateless where possible, paginate/stream unbounded data,
make queues/backpressure explicit (`A7`), and record capacity assumptions
in `ARCHITECTURE.md` when they become load-bearing (then ADR them).
