# Go Migration Plan — Java 21 skeleton → Go Aegis Core

```text
PURPOSE: Execution plan for ADR-0012 (Go primary, supersedes ADR-0008).
READ WHEN: Working any M0–M4 migration task.
STATUS: ADR-0012 Accepted (paper decision, 2026-12-19). M0 scaffold in
        progress (see TODO Go migration queue for verified evidence).
RULE: Same repository; tests are the behavioural spec; one slice per task,
      each green before the next; Java frozen at tag archive/java-phase3.
```

## Non-negotiables

- Two-plane boundary unchanged (ADR-0002): Go is control plane only; no
  per-packet verdict code.
- Domain layer stays framework-free (stdlib only) behind ports (`A1`–`A5`).
- Existing Java tests (325 at `993ab2a`) are the acceptance spec; no test
  deleted without replacement coverage (`C9`).
- `ADR-0010`/`ADR-0011` scope unchanged; ADR-0011 §7 gaps fixed in Go under
  its remediation plan, not reproduced.
- No reference-stack adoption here (ClickHouse, NATS, OCSF, TypeScript web UI,
  OpenTelemetry, Docker) — each needs its own ADR.
- Nothing is marked `[x]` without real command output (`DOM-4`, FSA §9.6).

## Target layout (mapping the Java packages)

| Java (legacy reference) | Go target |
| --- | --- |
| `presentation/Main` | `cmd/aegis-core/main.go` (composition root) |
| `domain/*` | `internal/domain/` (types, enums, ports; stdlib only) |
| `application/*Service` | `internal/application/` |
| `infrastructure/adapters/*`, `adapters/http` | `internal/infrastructure/adapters/` |
| `infrastructure/persistence/Sqlite*` | `internal/infrastructure/persistence/` |
| `infrastructure/stubs/InMemory*`, `Fake*`, `Stub*` | `internal/infrastructure/stubs/` |
| `src/test/java/**Test` | `*_test.go` beside code + `testdata/` fixtures |

Exact module path, Go version, SQLite driver, linter and SBOM tool pins are
fixed at M0 (no versions invented here). Pure-Go `modernc.org/sqlite` is the
preferred CGO-free candidate pending pin/licence check (`S7`).

## Slices (one task at a time)

### M0 — Acceptance + scaffold (no behaviour)

- [x] ADR-0012 accepted (2026-12-19); ADR-0008 marked Superseded; decisions log updated.
- [ ] Tag Java reference `archive/java-phase3` at `993ab2a`.
- [ ] Install/pin Go toolchain; `go.mod` (+ `go.sum`, `toolchain` directive),
      module path, package skeleton matching the table above.
- [ ] Tooling gate wired: `gofmt`, `go vet`, `go test -race ./...`,
      `golangci-lint` (pin), `govulncheck`, SBOM tool (pin),
      `CGO_ENABLED=0` static build target, `GOFLAGS=-mod=readonly`.
- [ ] `stack-annex.md` Go commands replaced with verified output; CI workflow
      updated; README quick start still notes Java legacy until M4.
- Evidence: real `go build`/`go test` logs + `validate.py` exit 0.

### M1 — First vertical slice: domain + ingestion → correlation → promotion

- [ ] Domain types/enums/ports used by the event path (`NormalizedEvent`,
      `VendorEvent`, `Disposition`, `SaveOutcome`, `IngestionStats`,
      `CorrelationGroup`, `PromotionResult`; `QuarantineException` → typed
      error).
- [ ] Parsers: Suricata EVE, Zeek conn, Wazuh alert (fixture shapes synthetic,
      TBD-verify RL06) — preserve number/string coercion and quarantine rules.
- [ ] `NormalizationService`; `EventRepository` port + in-memory + SQLite
      event repo (WAL, `synchronous=FULL`, `busy_timeout`, tenant-prefixed
      UNIQUE dedupe, nanosecond-safe timestamp text); `IngestionPipelineService`.
- [ ] `CorrelationService` COR-1…COR-4 union-find + tenant partition;
      `PromotionService`.
- [ ] Ported tests for every item above + golden-path core (blocked EVE +
      Zeek conn → COR-2 → corroborated incident input).
- Exit: `go test -race ./...` green; gofmt/vet clean.

### M2 — Control services

- [ ] PolicyLifecycleService (auth gate, propose→review→approve/exception→
      deploy→rollback, audit), ThreatIntelService (cache-aside states),
      SessionService (SHA-256 digest-only storage, rotation/absolute expiry),
      IncidentService (gated chain), ReportService (tenant-scoped,
      deterministic SHA-256), TenantService (lifecycle + binding),
      EnrolmentService, ExposureScanService, MediaVerificationService
      (SHA-256 + RSA, downgrade rejection), LogRedactionService (canary
      fixtures), WorkflowSimulator, ConfigValidator, HealthEvaluator.
- [ ] Ported tests for each service (audit-order, AUTH_DENIED state-unchanged
      semantics preserved).
- Exit: same gate as M1.

### M3 — Persistence completion + adapters + demo binary

- [ ] Remaining eight SQLite stores behind ports (outbox, tenant/binding,
      session, policy, enrolment, incident, scanjob, audit) + in-memory
      oracle impls; restart-persistence tests preserved.
- [ ] OutboxService (store-and-forward, retries, DEAD letter),
      SignedPolicyPullService, HTTP transport (timeouts, ≥400 → error,
      loopback integration tests), MISP/OpenSearch/Wazuh fixture adapters.
- [ ] Main composition demo + static binary smoke test.
- [ ] ADR-0011 §7 remediation items decided/implemented per its remediation
      plan (event+outbox unified txn, schema versioning/migrations, single
      DEPLOYED invariant, per-tenant keying, encryption/backup decision) —
      no silent redesign; document changes in CHANGELOG.
- Exit: same gate as M1 + binary runs without JVM.

### M4 — Parity gate + Java retirement

- [ ] Ported test inventory mapped to the 325-test baseline; gaps justified
      with replacement coverage (`C9`).
- [ ] Golden-path parity (report SHA-256 prefix `72d81724dd0e`).
- [ ] Update ARCHITECTURE source tree/README/stack-annex to Go-only.
- [ ] Remove `pom.xml`, `mvnw`, `mvnw.cmd`, `dependency-reduced-pom.xml`,
      `src/main/java`, `src/test/java` in one commit (tag keeps Java
      reference); keep `archive/java-phase3` tag.
- [ ] CHANGELOG entry; TODO ticks with real logs.
- Exit: `go test -race ./...` green, lint/vet/govulncheck/SBOM clean,
      `python scripts/validate.py` exit 0.

### After M4 (not part of this migration)

Component evaluation gates, RL05 auth, Postgres/OpenSearch implementations,
and any reference-stack additions (ClickHouse, NATS JetStream, OCSF,
TypeScript web UI, OpenTelemetry, Docker) each require their own ADR/evaluation first.

## Rollback / safety

- Java code stays present and runnable until the M4 commit; `archive/java-phase3`
  is the permanent reference. If the Go port stalls, the project can stop at
  any green slice with Java still the documented legacy implementation.
