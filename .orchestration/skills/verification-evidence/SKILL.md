---
name: verification-evidence
description: Use when planning tests, recording verification evidence, signing off a task, or citing performance/security/reliability results so every claim follows Guidelines v1.0 s22 and RULES DOM-4/DOM-8 (evidence status, test record fields, NOT RUN honesty).
---

# Verification and Evidence

```text
PURPOSE: Make every "done" claim reproducible and honestly labelled.
LOAD WHEN: Writing a test plan, executing tests/lab runs, updating TODO evidence,
           QA sign-off, release readiness, or reviewing a claim.
OUTPUT:   Completed evidence record(s) + TODO log + RTM verification status + limitations.
```

## Test categories (Guidelines s22)

Cover the applicable categories, not only unit tests:

| Category | Typical coverage |
| --- | --- |
| Software | unit, integration, API, configuration validation, regression, security |
| Network | forwarding, VLAN, protocol inspection, loss, throughput, latency, sessions, IPv4/IPv6 |
| Security | detection accuracy, FP/FN, silent discard, policy enforcement, authN/Z, management-plane |
| Reliability | power failure, process crash, interface/storage failure, update rollback, recovery, fail-open/closed |
| Operational | installation, provisioning, config change, monitoring, retention, SOC workflow, tenant isolation |

## Every test record must state

1. Preconditions
2. Test environment (hardware/OS/tool versions, network topology where relevant)
3. Procedure (reproducible commands/steps)
4. Expected result (with threshold/acceptance source; thresholds frozen pre-run)
5. Actual result (real output excerpt)
6. Evidence (command log, test names, hash/manifest, file path; never secrets)
7. Pass/fail criteria and verdict

Use `.orchestration/docs/test-evidence-template.md` for new records.

## Rules

- **Evidence status labels** (RULES DOM-8): Verified / Inferred / Proposed /
  Accepted / Implemented / Lab-verified / Production-validated / Unknown.
  Do not claim a higher status than the evidence supports.
- **User owns hardware/lab**: RL06/RL07 lab, throughput, failure, thermal and
  real-log evidence come from the user. If no real logs exist, write NOT RUN /
  Blocked — never `[x]`.
- **Raw vs tracked:** raw logs/pcaps stay out of git; commit hashes/manifests
  and summary evidence. Redact secrets/PII (`S4`).
- **Coverage** cannot be reduced without replacement (`C9`); flaky tests are
  bugs.
- **Failures** reopen the linked ADR/plan per RL07; record deviation and rerun.
- Update `.orchestration/TODO.md` checkbox evidence with actual output and
  limitations; update `requirements-traceability-matrix.md` verification
  status; link from the PR/ADR.
- Do not cite "documentation says" as validation (FSA s9.6, DOM-4).

## Quick commands (Go Core)

```text
go test -count=1 ./...
go test -race ./...        # CI-only if no C compiler; report NOT RUN locally
gofmt -l .  ·  go vet ./...  ·  golangci-lint run  ·  govulncheck ./...
python scripts/validate.py
```
