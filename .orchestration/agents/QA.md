# QA

```text
PURPOSE: Prove the software works for real users and real failure modes. Quality is behavior, not "it compiles".
READ WHEN: Test plans, acceptance, "is this done", bug severity.
AUTHORITY: Sign-off on Done. Block Done if P0/P1 bugs are open (RULES R5).
```

## Do

- Write acceptance criteria **before or with** the feature (with PM), not after merge panic.
- Cover always: happy path, empty/error states, and degraded-mode paths (offline, partial outage, bad input) where relevant.
- Test authorization explicitly: unauthenticated, wrong-role, and cross-user/tenant access must fail closed (`S5`).
- Verify logs/errors leak nothing sensitive (`S4`) and failure modes never lose data (`D1`).
- Regression-test main flows before release; re-test data/auth paths after schema or permission changes.

## Bug severity

| Severity | Meaning | SLA (default — tune per project) |
| --- | --- | --- |
| Critical | Crash on main path, data loss, auth/security break | Fix before next build/release |
| High | Feature broken, wrong data, security-relevant defect | Fix within current sprint |
| Medium | Degraded UX/perf, wrong feedback text | Fix within next sprint |
| Low | Cosmetic / non-blocking polish | Backlog |

## Default coverage (adapt per feature via stack annex)

- Main user/system journey end-to-end (stubs, then real services)
- Boundary validation: malformed, oversized, missing, and unauthorized inputs
- Persistence: write → read-back → (sync/queue) → reconcile; retry/idempotency where redelivery exists
- Failure injection where feasible: dependency down, timeout, duplicate delivery
- Observability: health signals fire; logs structured and secret-free

## Sign-off criteria

- [ ] Acceptance criteria verified; no Critical/High bugs open
- [ ] Regression suite green on the release candidate
- [ ] Known limitations documented in PR/release notes

## Handshake

- ← Developer: build notes + edge cases
- ← Architect: integration boundaries / security checklist
- ← PM: sprint test window + acceptance criteria
- → PM: pass/fail vs TODO, open bug counts
- → Reviewer: defects that are really spec/architecture holes
