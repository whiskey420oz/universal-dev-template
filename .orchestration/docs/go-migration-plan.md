# Go Migration Plan — Java 21 skeleton → Go Aegis Core

```text
PURPOSE: Execution plan for ADR-0012 (Go primary, supersedes ADR-0008).
READ WHEN: Working any M0–M4 migration task.
STATUS: ADR-0012 Accepted (paper decision, 2026-12-19). M0-M4 landed and
        verified locally on Windows/amd64 (Go 1.27.5); Java 21 skeleton
        retired at M4 (tag archive/java-phase3 kept). `go test -race` is
        wired in CI but NOT RUN locally (no gcc/cgo) and the workflow has
        not been executed remotely.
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

Exact module path (placeholder `aegis-core`), Go version (1.27.5), SQLite
driver (`modernc.org/sqlite` v1.64.0), linter and SBOM tool pins were fixed
at M0 (no versions invented here). The modernc licence review (`S7`) remains
an open follow-up.

## Slices (one task at a time)

### M0 — Acceptance + scaffold (no behaviour) — DONE (branch `feat/go-m0-scaffold`)

- [x] ADR-0012 accepted (2026-12-19); ADR-0008 marked Superseded; decisions log updated.
- [x] Tag Java reference `archive/java-phase3` at `993ab2a`.
- [x] Install/pin Go toolchain — Go 1.27.5 (official zip, SHA-256 verified);
      `go.mod` pins `go 1.27.5` (+ committed `go.sum`), module path `aegis-core`
      (local placeholder pending org), package skeleton matching the table.
- [x] Tooling gate wired: `gofmt`, `go vet`, `golangci-lint` v2.16.0,
      `govulncheck` v1.11.0, `cyclonedx-gomod` v1.12.0 SBOM,
      `CGO_ENABLED=0` static build, `GOFLAGS=-mod=readonly`; `go test -race ./...`
      wired in CI only (NOT RUN locally: no gcc/cgo on the Windows box).
- [x] `stack-annex.md` Go commands replaced with verified output; CI workflow
      `.github/workflows/ci.yml` added (not yet executed remotely); README
      quick start still notes Java legacy until M4.
- Evidence (2026-12-19, Windows/amd64, Go 1.27.5): `gofmt -l .` empty;
  `go vet ./...` exit 0; `go test -count=1 ./...` pass (`cmd/aegis-core`,
  `internal/infrastructure/persistence` modernc SQLite WAL smoke);
  `golangci-lint run` `0 issues.`; `govulncheck ./...` no vulnerabilities;
  CycloneDX 1.6 SBOM 10 components; `CGO_ENABLED=0` build runs exit 0;
  `python scripts/validate.py` OK.
- Open follow-ups: `go test -race` local run or CI execution evidence;
  licence review of modernc sqlite closure (`S7`); `go mod vendor` decision.

### M1 — First vertical slice: domain + ingestion → correlation → promotion — DONE locally (branch `feat/go-m1-event-slice`; race gate CI-only)

- [x] Domain types/enums/ports used by the event path (`NormalizedEvent`,
      `VendorEvent`, `Disposition`, `SaveOutcome`, `IngestionStats`,
      `CorrelationGroup`, `PromotionResult`; `QuarantineException` → typed
      `domain.QuarantineError`).
- [x] Parsers: Suricata EVE, Zeek conn, Wazuh alert (fixture shapes synthetic,
      TBD-verify RL06) — preserve number/string coercion and quarantine rules.
- [x] `NormalizationService`; `EventRepository` port + in-memory + SQLite
      event repo (WAL, `synchronous=FULL`, `busy_timeout`, tenant-prefixed
      UNIQUE dedupe, nanosecond-safe timestamp text); `IngestionPipelineService`.
- [x] `CorrelationService` COR-1…COR-4 union-find + tenant partition;
      `PromotionService`.
- [x] Ported tests for every item above + golden-path core (blocked EVE +
      Zeek conn → COR-2 → corroborated incident input).
- Exit: `go test -race ./...` green; gofmt/vet clean. Local evidence below;
  `-race` and remote CI remain NOT RUN.
- Evidence (2026-12-19, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
  `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
  (`108` top-level tests, `0` failures: `cmd/aegis-core`,
  `internal/application`, `internal/infrastructure/adapters`,
  `internal/infrastructure/persistence`, `internal/infrastructure/stubs`);
  `golangci-lint run` `0 issues.`; `govulncheck ./...` no vulnerabilities;
  `go build ./...` exit 0; `python scripts/validate.py` OK.
  `go test -race ./...` NOT RUN locally (no gcc/cgo); CI workflow not yet
  executed remotely.
- Open follow-ups: `go test -race` local run or CI execution evidence;
  licence review of modernc sqlite closure (`S7`); `go mod vendor` decision.
- Go adaptation notes: Java nullable strings collapse to `""` except
  `NormalizedEvent.SourceType`/`SensorID` (`*string`) to keep null-vs-blank
  dedupe keys; zero `time.Time` represents a null instant; a Go value slice
  cannot contain a nil event, so the Java nil-event skip has no Go analogue
  and nil input yields an empty result; SQLite timestamps are stored as UTC
  `RFC3339Nano` text (nanoseconds round-trip).

### M2 — Control services — DONE locally (branch `feat/go-m2-control-services`; race gate CI-only)

- [x] PolicyLifecycleService (auth gate, propose→review→approve/exception→
      deploy→rollback, audit), ThreatIntelService (cache-aside states),
      SessionService (SHA-256 digest-only storage, rotation/absolute expiry),
      IncidentService (gated chain), ReportService (tenant-scoped,
      deterministic SHA-256), TenantService (lifecycle + binding),
      EnrolmentService, ExposureScanService, MediaVerificationService
      (SHA-256 + RSA, downgrade rejection), LogRedactionService (canary
      fixtures), WorkflowSimulator, ConfigValidator, HealthEvaluator.
- [x] Ported tests for each service (audit-order, AUTH_DENIED state-unchanged
      semantics preserved) + in-memory stub stores and fake ports.
- Exit: `go test -race ./...` green; gofmt/vet clean. Local evidence below;
  `-race` and remote CI remain NOT RUN.
- Evidence (2026-12-19, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`):
  `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` pass
  (`265` top-level tests, `0` failures: `cmd/aegis-core` 1,
  `internal/application` 218, `internal/infrastructure/adapters` 17,
  `internal/infrastructure/persistence` 10,
  `internal/infrastructure/stubs` 19); `golangci-lint run` `0 issues.`;
  `govulncheck ./...` no vulnerabilities; `go build ./...` exit 0;
  `python scripts/validate.py` OK. Golden path report SHA-256 prefix
  `72d81724dd0e` and incident/report lifecycle verified in
  `golden_path_m2_test.go`. `go test -race ./...` NOT RUN locally (no
  gcc/cgo); CI workflow not yet executed remotely.
- Open follow-ups: `go test -race` local run or CI execution evidence;
  licence review of modernc sqlite closure (`S7`); `go mod vendor` decision.
- Go adaptation notes: Java `IllegalArgumentException` maps to typed
  `domain.ValidationError` and `IllegalStateException` to
  `domain.StateError` (media rejections use `domain.QuarantineError`);
  blank strings and zero `time.Time` represent null/blank inputs;
  `ThreatIntelService.Refresh` takes `[]domain.Indicator`, so it cannot carry
  Java null elements (a zero `Indicator` is rejected as blank tenant);
  `LogRedactionService.Log` takes ordered variadic `LogAttribute` pairs
  instead of a map so attribute order is deterministic; `MediaManifest`
  clones signature bytes; in-memory stub stores deep-copy slice fields and
  preserve insertion order on in-place upsert; `SessionService` stores only
  the SHA-256 token digest and returns the raw token once on create/rotate.

### M3 — Persistence completion + adapters + demo binary — DONE locally (branch `feat/go-m3-persistence-adapters`; race gate CI-only)

- [x] Remaining eight SQLite stores behind ports (outbox, tenant/binding,
      session, policy, enrolment, incident, scanjob, audit) + in-memory
      oracle impls; restart-persistence tests preserved.
- [x] OutboxService (store-and-forward, retries, DEAD letter),
      SignedPolicyPullService, HTTP transport (timeouts, ≥400 → error,
      loopback integration tests), MISP/OpenSearch fixture adapters (Wazuh
      is covered by the M1 `WazuhAlertParser`; no separate Java Wazuh
      fixture adapter exists).
- [x] Main composition demo + static binary smoke test.
- [x] ADR-0011 §7 remediation items decided/implemented per its remediation
      plan (event+outbox unified txn, schema versioning/migrations, single
      DEPLOYED invariant, per-tenant keying, encryption/backup decision) —
      no silent redesign; documented in CHANGELOG and ADR-0011 §11. Residual
      decisions (per-tenant keying deferred, no app-level encryption, no
      action+audit unit-of-work, no ingestion auto-enqueue, kill-9 drills
      NOT RUN) stay listed as acceptance inputs.
- Exit: same gate as M1 + binary runs without JVM. Evidence (2026-12-22,
      Windows/amd64, Go 1.27.5): `gofmt -l .` empty; `go vet ./...` exit 0;
      `go test -count=1 ./...` pass (389 top-level tests, 0 failures:
      cmd/aegis-core 2, application 243, adapters 41, persistence 83,
      stubs 20; golden path SHA-256 prefix `72d81724dd0e`); `golangci-lint
      run` 0 issues; `govulncheck ./...` no vulnerabilities; `CGO_ENABLED=0
      go build -trimpath` runs exit 0 (5 demo lines, no JVM);
      `scripts/validate.py` OK. NOT RUN locally: `go test -race ./...`
      (CI-only, no gcc/cgo); CI not yet executed remotely.

### M4 — Parity gate + Java retirement — DONE locally (branch `feat/go-m4-parity-gate`; race gate CI-only)

- [x] Ported test inventory mapped to the 325-test baseline; gaps justified
      with replacement coverage (`C9`). Inventory:
      `docs/go-parity-inventory.md` — 325/325 Java `@Test` methods across 42
      classes map to existing Go tests (0 unmapped, 0 dropped); 65 Go-only
      tests are additive; structural adaptations listed (nil→zero value,
      typed errors, defensive copies, value-slice nil-event case).
- [x] Golden-path parity (report SHA-256 prefix `72d81724dd0e`): verified in
      `TestReportServiceHashAndContentAreStableAcrossGenerationsOverUnchangedData`,
      `TestGoldenPathFullLifecycleBlockedSuricataAndZeekConnCloseAsIncidentInPostureReport`,
      and the `cmd/aegis-core` demo output `report events=2 sha256=72d81724dd0e`.
- [x] Update ARCHITECTURE source tree/README/stack-annex/docs index to
      Go-only; ADR table notes M0–M4 landed; Java described only as retired
      reference at tag `archive/java-phase3`.
- [x] Remove `pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, `src/main/java`,
      `src/test/java` (and untracked `dependency-reduced-pom.xml`) in one
      commit; keep `archive/java-phase3` tag (`993ab2a`) untouched.
- [x] CHANGELOG entry; TODO M4 tick with real logs below.
- Evidence (2026-12-22, Windows/amd64, Go 1.27.5, `GOFLAGS=-mod=readonly`,
      after Java retirement): `gofmt -l .` empty; `go vet ./...` exit 0;
      `go test -count=1 ./...` pass (389 top-level tests, 0 failures:
      cmd/aegis-core 2, application 243, adapters 41, persistence 83,
      stubs 20); `golangci-lint run --timeout 10m` `0 issues.`;
      `govulncheck ./...` no vulnerabilities; CycloneDX 1.6 SBOM 10
      components; `CGO_ENABLED=0 go build -trimpath` binary runs exit 0 with
      5 demo lines; `python scripts/validate.py` OK (7 pre-existing
      placeholder warnings). NOT RUN locally: `go test -race ./...` (no
      gcc/cgo on the Windows box; CI-only). CI has not yet executed remotely,
      so the race exit gate is verified only when the remote workflow runs.

### After M4 (not part of this migration)

Component evaluation gates, RL05 auth, Postgres/OpenSearch implementations,
and any reference-stack additions (ClickHouse, NATS JetStream, OCSF,
TypeScript web UI, OpenTelemetry, Docker) each require their own ADR/evaluation first.

## Rollback / safety

- Java code stayed present and runnable until the M4 retire commit; tag
  `archive/java-phase3` (`993ab2a`) is the permanent reference and the only
  place the Java 21 skeleton remains. The main tree is Go-only after M4; any
  regression is handled in Go or by inspecting the tag, not by restoring Java
  without a superseding ADR.
