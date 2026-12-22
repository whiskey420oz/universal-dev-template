# Engineering Standards — FreshStart Aegis

```text
PURPOSE: How the RULES are satisfied in practice. RULES.md is law; this doc is method.
READ WHEN: Setting up CI, writing tests/logs, preparing a release, reviewing infra changes.
SCOPE:   Includes Project Initialization Package v1.0 (guidelines/FRESHSTART AEGIS.pdf;
         reading copy docs/guidelines-v1-project-initialization.md) engineering
         principles and testing evidence requirements; see docs/guidelines-readiness.md.
```

## Git & version control

- `main` is always releasable. Work on `feat/fix/docs/chore/hotfix/<slug>` branches.
- Conventional Commits (`type(scope): summary`). One logical change per PR.
- Protect `main`: required review + green checks (RULES `R1`–`R5`).
- Lockfiles are committed; build output, logs, local DBs, and secrets never are (`.gitignore`).
- Tags: SemVer (`vMAJOR.MINOR.PATCH`). Breaking changes bump MAJOR and are called out in `CHANGELOG.md`.

## Requirements, decisions and task sizing (Guidelines v1.0 §2–§3)

- Requirements before implementation: a task needs a traced task card
  (Guidelines Stage 7 fields — objective, scope in/out, dependencies, expected
  changes, acceptance criteria, tests, security considerations, docs updates,
  expected evidence) and an RTM row. Use skill `requirements-gate`.
- Evidence-based technology selection: compare alternatives against the same
  criteria; record evidence sources/status. No component/version/threshold
  selection without evaluation and, where significant, an ADR.
- ADRs: 13-field Guidelines §2.3 format (`.orchestration/docs/adr/README.md`);
  never silently edit an Accepted ADR — supersede it.
- Keep tasks small and independently verifiable; inspect before modifying or
  removing existing work and document the reason (repository integrity).
- Label claims with DOM-8 evidence statuses (Verified, Inferred, Proposed,
  Accepted, Implemented, Lab-verified, Production-validated, Unknown) and
  never invent unresolved decisions (DOM-9).

## Testing & validation

Pyramid (adapt tools per stack annex; intent is mandatory, tooling is local):

| Layer | Covers | Gate |
| --- | --- | --- |
| Unit | Domain logic, pure functions | Every PR |
| Integration | Data layer, auth, adapters vs fakes/stubs | Every PR touching those paths |
| End-to-end | Main journeys, failure/degraded modes | Release candidate + nightly if available |
| Security | Validation, authorization, secret-leak scans | Release; `S7` dependency audit before release |
| Network | Forwarding, VLAN, protocol inspection, loss/throughput/latency, sessions, IPv4/IPv6 | Lab only (RL07, user logs; NOT RUN until then) |
| Reliability | Power failure, process crash, interface/storage failure, update rollback, recovery, fail-open/closed | Lab only (RL03/RL07, user logs) |
| Operational | Installation, provisioning, config change, monitoring, retention, SOC workflow, tenant isolation | Lab/pilot with user evidence where hardware/SOC is involved |

Rules: tests ship with the feature (`C9`); flaky tests are bugs — fix or
quarantine with a linked issue same sprint; never weaken a test to merge.

**Every test record** defines: preconditions; test environment (hardware/OS/tool
versions/topology where relevant); procedure; expected result with threshold
source (thresholds frozen before runs); actual result; evidence (command/log
excerpt, test names, hashes/manifest; raw logs/pcaps out of git, no secrets);
and pass/fail verdict. Use `test-evidence-template.md`; synthetic fixtures or
unit tests never count as network/lab/reliability validation (DOM-4).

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

- `ARCHITECTURE.md` = current truth; ADRs = why it became truth; ADR register
  in `docs/adr/README.md`.
- Requirements traceability: `requirements-traceability-matrix.md`; live risks:
  `risk-register.md` (Guidelines §24 items 8 and 10).
- `CHANGELOG.md` [Unreleased] updated in the same PR as behavior changes.
- Breaking changes: migration note + version bump + comms in release notes.
- Never invent versions, dates, SKUs, thresholds or accepted decisions; record
  Unknown-TODO with the deciding owner/RL/ADR.

## Release checklist

- [ ] Full test suite + regression on main journeys green (actual output recorded)
- [ ] Evidence records and status labels complete; NOT RUN items explicit (`DOM-4`, `DOM-8`)
- [ ] Dependency/security audit, licence review and SBOM recorded (`S7`; skill `release-licensing`)
- [ ] Migrations tested with rollback; backup restored once (`D4`, `D6`)
- [ ] Config/secrets verified per environment; debug flags off (`S8`)
- [ ] Health/readiness + error reporting live (`A9`)
- [ ] `CHANGELOG.md` finalized; version tagged; rollback plan stated

## Scalability notes

Design for the next order of magnitude, build for the current one:
keep hot paths stateless where possible, paginate/stream unbounded data,
make queues/backpressure explicit (`A7`), and record capacity assumptions
in `ARCHITECTURE.md` when they become load-bearing (then ADR them).
