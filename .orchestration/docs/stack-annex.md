# Stack Annex — FreshStart Aegis

```text
PURPOSE: The ONLY place stack-specific commands and conventions live.
READ WHEN: Building, testing, linting, or running anything.
RULE: Core .orchestration stays language-agnostic. If it's Python/TS/Go/
      Rust/C++/PHP/Java-specific, it belongs here (or in RULES §0), never in core files.
STATUS (2026-12-19): Target Core stack = GO — ADR-0012 Proposed (user-directed
  2026-12-19; supersedes ADR-0008 on acceptance). No Go code or Go toolchain
  evidence exists yet: Go commands below are TARGET bindings, all NOT RUN
  until M0 (docs/go-migration-plan.md). The landed Java 21 / Maven Phase-3
  skeleton (325 tests at 993ab2a, Spotless clean, OWASP clean on Jackson
  2.21.5) is the FROZEN LEGACY REFERENCE until the Go parity gate M4; its
  verified commands stay below for reference only. Candidate COMPONENTS
  remain unselected (DOM-5). Reference-stack items (ClickHouse, NATS
  JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) are NOT decided here.
```

## Language & framework — target Go (ADR-0012 Proposed)

- Language / runtime: **Go** (stable toolchain; exact version + `go.mod`
  `toolchain` directive pinned at M0 — no version invented here)
- Framework(s): stdlib-first; any HTTP/router framework TBD at management
  adapter wiring; auth libraries gated on ADR-0005
- Build tool: `go build` / `go test`; dependencies pinned by `go.mod` +
  committed `go.sum`; hermetic builds via module cache or `go mod vendor`
  (decision at M0); `GOFLAGS=-mod=readonly` in CI
- Package manager + lockfile: Go modules + `go.sum` (committed); no registry
  fetch at install/runtime on the appliance
- Packaging: signed offline bundle — static CGO-free binary
  (`CGO_ENABLED=0`) + systemd unit + versioned config templates without
  secrets + SBOM/hash manifest + rollback metadata (ADR-0012; ADR-0005/0006)
- SQLite driver: pure-Go `modernc.org/sqlite` preferred for CGO-free static
  builds pending pin/licence check at M0 (`S7`); alternative `mattn/go-sqlite3`
  only if CGO is accepted
- Module path: fixed at M0 (depends on GitHub org/holder TBD)

### Layer mapping (must match ARCHITECTURE.md; dependencies point inward)

| Go path | Layer / role |
| --- | --- |
| `cmd/aegis-core/` | composition root / stub demo entrypoint |
| `internal/domain/` | framework-free types, enums, ports (stdlib only; `A3`) |
| `internal/application/` | use-case services |
| `internal/infrastructure/adapters/` | vendor fixture/live adapters, HTTP transport (`A5`) |
| `internal/infrastructure/persistence/` | SQLite stores behind domain ports |
| `internal/infrastructure/stubs/` | in-memory stores, fake ports (test oracles) |
| `*_test.go`, `testdata/` | tests beside code; synthetic fixtures (TBD-verify RL06) |

### Conventions for this stack

- `gofmt` output is the formatting gate (`C7`); `go vet` + pinned linter
  (`golangci-lint`, version at M0) run clean.
- Expected failures are typed errors (`QuarantineException` → typed error);
  unexpected failures wrapped with context and surfaced safely (`A6`, `C10`).
- Parser JSON handling must preserve vendor number/string coercion
  (`json.Number` / custom unmarshalers) and quarantine rules.
- Persisted timestamps use one canonical text format preserving nanos,
  proven by round-trip fidelity tests (decision recorded in M1).
- Secrets only via env/secret manager (`S1`); structured logs redacted (`S4`).
- Golden-path parity target: report SHA-256 prefix `72d81724dd0e`.

Candidate components (FSA §4, **not selected** — pending compatibility /
performance / security / maintenance / licensing evaluation, DOM-5):
Wazuh, OpenSearch, Suricata, Zeek, MISP, OWASP Amass, Nuclei, Naabu.
Each needs its own evaluation + ADR before its adapter is real.

## Commands — Go target (NOT RUN until M0; bind to verified output at M0)

| Task | Command |
| --- | --- |
| Toolchain install/pin | *(M0: pin exact Go version + `go.mod` `toolchain`; go not installed on current workstation)* |
| Resolve dependencies | `go mod download` (first build primes module cache; vendor decision at M0) |
| Build | `go build ./...` |
| Static binary | `CGO_ENABLED=0 go build -o bin/aegis-core ./cmd/aegis-core` |
| Run (dev) | `go run ./cmd/aegis-core` |
| Test (unit/integration) | `go test ./...` |
| Test (race) | `go test -race ./...` |
| Lint / format-check | `gofmt -l .` + `go vet ./...` + `golangci-lint run` *(pin at M0)* |
| Format (write) | `gofmt -w .` |
| Dependency audit | `govulncheck ./...` *(pin at M0)* |
| SBOM | *(tool pin at M0 — e.g. CycloneDX Go module tool; verify output/closure per S7)* |
| Database migrations | *(none yet — ADR-0011 §7 remediation plan / D4 decides schema versioning)* |
| Validate template/control plane | `python scripts/validate.py` |

## Commands — legacy Java 21 reference (frozen until M4; verified at `993ab2a`)

| Task | Command |
| --- | --- |
| Install deps | `./mvnw -B dependency:resolve` (first build primes local repo; offline thereafter with `-o`) |
| Build / verify | `./mvnw -B verify` — 325 tests, Spotless gate, JDK 21 required |
| Run (dev) | `java -jar target/aegis-core-0.1.0-SNAPSHOT.jar` (Main stub demo) |
| Lint / format-check | `./mvnw -B spotless:check` / `spotless:apply` |
| SBOM | `./mvnw -B org.cyclonedx:cyclonedx-maven-plugin:makeAggregateBom` (`target/bom.json`) |
| Dependency audit | `./mvnw -B org.owasp:dependency-check-maven:check` (needs `NVD_API_KEY` env + primed NVD cache; build-time only) |

## Stack-specific RULES additions

Add numbered rules here only if universal RULES cannot express them.
Otherwise reference universal IDs (`S1`, `A2`, `C9`…) directly.

| ID | Rule |
| --- | --- |
| — | — |

## Environment variables used by this stack

Mirror `.env.example`. Confirmed: `APP_NAME` ("FreshStart Aegis"); template
`APP_ENV`/`LOG_LEVEL` examples — `APP_ENV=development` is local-dev only, never
a shipped production default (`S8`); production values set explicitly.
All other `.env.example` keys stay commented examples until stack/auth/store
ADRs confirm them. Env contract category names (ADR-0008): app identity/env,
logging, mgmt bind/settings, component endpoints, credential references,
TLS material references, state/data locations, sensor event locations —
final keys finalized with Go scaffold + RL05 auth acceptance.

## CI wiring

No CI workflow exists yet (repo has only issue/PR templates). Target gate for
the Go stack (wire at M0): checkout → setup pinned Go → verify `go.mod`/
`go.sum` → `gofmt` + `go vet` + linter → `go test -race ./...` → `govulncheck`
→ SBOM + licence scan → static build/sign verify → secret scan. Keep runs
hermetic; no production secrets in CI (`engineering-standards.md`). Until the
Go scaffold lands, the only runnable gate is `python scripts/validate.py`
(and the frozen Java `./mvnw -B verify` for the legacy reference).
