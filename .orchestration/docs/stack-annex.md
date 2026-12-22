# Stack Annex — FreshStart Aegis

```text
PURPOSE: The ONLY place stack-specific commands and conventions live.
READ WHEN: Building, testing, linting, or running anything.
RULE: Core .orchestration stays language-agnostic. If it's Python/TS/Go/
      Rust/C++/PHP/Java-specific, it belongs here (or in RULES §0), never in core files.
STATUS (2026-12-22): Core stack = GO — ADR-0012 Accepted (paper decision,
  user "go" 2026-12-19; supersedes ADR-0008). M0 scaffold, M1 event slice,
  M2 control services and M3 persistence/adapters/Main demo landed and
  verified on Windows/amd64 (Go 1.27.5; `go build`, `go test`, `go vet`,
  gofmt, golangci-lint, govulncheck, SBOM, CGO-free static build — see TODO
  M0-M3). ADR-0011 §7 remediation decisions are recorded in ADR-0011 §11.
  `go test -race` is wired in CI on Linux only (NOT RUN locally on the
  current Windows box: no gcc/cgo; CI not yet executed remotely).
  The landed Java 21 / Maven Phase-3 skeleton (325 tests at 993ab2a, Spotless
  clean, OWASP clean on Jackson 2.21.5) is the FROZEN LEGACY REFERENCE until
  the Go parity gate M4; its verified commands stay below for reference only.
  Candidate COMPONENTS remain unselected (DOM-5). Reference-stack items
  (ClickHouse, NATS JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker)
  are NOT decided here.
```

## Language & framework — Go (ADR-0012 Accepted)

- Language / runtime: **Go 1.27.5** (pinned by `go 1.27.5` in `go.mod`;
  official Windows/amd64 zip at M0, installed under a local tools directory on
  `PATH`; `GOTOOLCHAIN=local`)
- Framework(s): stdlib-first; any HTTP/router framework TBD at management
  adapter wiring; auth libraries gated on ADR-0005
- Build tool: `go build` / `go test`; dependencies pinned by `go.mod` +
  committed `go.sum`; module cache for now, `go mod vendor` decision still
  open; `GOFLAGS=-mod=readonly` in CI
- Package manager + lockfile: Go modules + `go.sum` (committed); no registry
  fetch at install/runtime on the appliance
- Packaging: signed offline bundle — static CGO-free binary
  (`CGO_ENABLED=0`) + systemd unit + versioned config templates without
  secrets + SBOM/hash manifest + rollback metadata (ADR-0012; ADR-0005/0006)
- SQLite driver: `modernc.org/sqlite v1.64.0` (pure Go, CGO-free; pinned in
  `go.mod`/`go.sum`; smoke test opens WAL + `busy_timeout=5000` +
  `synchronous=FULL` and round-trips a row; licence review still owed per `S7`)
- Module path: `aegis-core` (local placeholder; switch to the org module path
  when the GitHub org/holder is decided)
- Tool pins: golangci-lint v2.16.0 (`.golangci.yml`, schema v2),
  govulncheck v1.11.0, cyclonedx-gomod v1.12.0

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
- Persisted timestamps use one canonical text format preserving nanos
  (UTC `RFC3339Nano`), proven by round-trip fidelity tests (M1
  `sqlite_event_repository_test.go`).
- Secrets only via env/secret manager (`S1`); structured logs redacted (`S4`).
- Golden-path parity target: report SHA-256 prefix `72d81724dd0e`
  (verified in M2 `golden_path_m2_test.go`).
- M2 control services store only session token SHA-256 digests at rest,
  preserve caller-supplied instants (no clocks in services), and emit
  deterministic tenant reports hashed with SHA-256.

Candidate components (FSA §4, **not selected** — pending compatibility /
performance / security / maintenance / licensing evaluation, DOM-5):
Wazuh, OpenSearch, Suricata, Zeek, MISP, OWASP Amass, Nuclei, Naabu.
Each needs its own evaluation + ADR before its adapter is real.

## Commands - Go (verified at M0, M1 and M2, 2026-12-19, Windows/amd64, Go 1.27.5)

| Task | Command | M0 / M1 / M2 result |
| --- | --- | --- |
| Toolchain | `go version` (Go 1.27.5; `GOTOOLCHAIN=local`) | `go version go1.27.5 windows/amd64` |
| Resolve dependencies | `go mod download` / `go mod tidy` | go.mod + go.sum committed |
| Build | `go build ./...` | pass |
| Static binary | `CGO_ENABLED=0 go build -trimpath -o build/aegis-core.exe ./cmd/aegis-core` | pass; runs, exit 0 |
| Run (dev) | `go run ./cmd/aegis-core` | prints M0 scaffold line, exit 0 |
| Test (unit/integration) | `go test -count=1 ./...` | pass (M1: 108; M2: 265 top-level tests, 0 failures across cmd/application/adapters/persistence/stubs) |
| Test (race) | `go test -race ./...` | NOT RUN locally (no gcc/cgo on Windows box); wired in CI (ubuntu-latest) |
| Lint / format-check | `gofmt -l .` + `go vet ./...` + `golangci-lint run` | clean; `0 issues.` |
| Format (write) | `gofmt -w .` | — |
| Dependency audit | `govulncheck ./...` | `No vulnerabilities found.` |
| SBOM | `cyclonedx-gomod mod -test -json -output build/sbom.json .` | CycloneDX 1.6, 10 components (incl. modernc.org/sqlite) |
| Database migrations | *(none yet — ADR-0011 §7 remediation plan / D4 decides schema versioning)* | — |
| Validate template/control plane | `python scripts/validate.py` | OK (7 pre-existing placeholder warnings) |

Notes: on a fresh Windows shell put the Go `bin` directory and the tools
`bin` directory (`golangci-lint`, `govulncheck`, `cyclonedx-gomod`) on `PATH`.
`go test -race` needs cgo + a C compiler; install gcc locally or rely on the
CI job. Build output (`build/`) stays untracked (`.gitignore`).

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

`.github/workflows/ci.yml` wired at M0 (ubuntu-latest, `actions/setup-go@v5`
with `go-version-file: go.mod`, `permissions: contents: read`):
checkout → setup pinned Go → `gofmt -l .` check → `go vet ./...` →
`golangci-lint` v2.16.0 → `go test -race ./...` → `govulncheck` v1.11.0 →
CycloneDX SBOM (`cyclonedx-gomod` v1.12.0) → `CGO_ENABLED=0` static build →
`python3 scripts/validate.py`. Keep runs hermetic; no production secrets in
CI (`engineering-standards.md`). Still to add in later slices: licence scan
gate, signing verification, secret scan. CI has not been executed yet (the
workflow is new and the branch is local); the Java legacy gate
`./mvnw -B verify` remains valid until M4.
