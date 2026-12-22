# ADR-0012: Aegis Core implementation stack — Go primary (supersedes ADR-0008)

<!-- All ten FSA-RD-001 §10 fields explicit. ACCEPTED (paper decision
     2026-12-19 — user "go"): supersedes ADR-0008. M0–M4 landed by
     2026-12-22; Java 21 skeleton retired in one M4 commit and kept only at
     tag archive/java-phase3; Go toolchain pins + command evidence in TODO
     and docs/go-migration-plan.md. -->

- **Decision ID:** ADR-0012
- **Status:** Accepted (paper decision, 2026-12-19 — user: “go”); supersedes ADR-0008
- **Date:** 2026-12-19
- **Deciders:** User (Go selected 2026-12-19, ADR accepted 2026-12-19) + ARCHITECT proposal

## 1. Decision ID

ADR-0012 — Aegis Core implementation language/runtime (Go), repository shape,
migration rule, and verification gates. Supersedes ADR-0008 once Accepted.

## 2. Problem being solved

ADR-0008 (Accepted paper, 2026-12-15) locked Java 21 / Kotlin-on-JVM with Go
recorded only as fallback on JVM-footprint failure, based on team-skill inputs
(Java strongest, enterprise-grade target). On 2026-12-19 the user decided Go
fits this product better and asked for a superseding ADR and migration plan.
At the decision point the repository contains only the Phase-3 Java stub
skeleton (101 main files / 9,309 LOC; 44 test files / 8,306 LOC; 325 tests;
two runtime dependencies: Jackson + sqlite-jdbc), 12 ADRs, and 27 orchestration
docs. There is no UI, no live vendor integration, no datapath code, and no
production data. A decision record is needed for: (a) the stack flip and its
costs, (b) how the Java skeleton is retired without losing contracts or test
evidence, and (c) what the flip does **not** decide.

## 3. Available alternatives

(a) **Keep Java 21 / ADR-0008** — no rewrite cost, keeps strongest team
language; rejected by user direction: bundled-JRE footprint, heavier runtime,
and a weaker fit for the appliance/tooling ecosystem in the reference stack.
(b) **Clean Go rewrite in the same repository** — selected. Keeps ADRs,
contracts, tests-as-spec and git history; discards only implementation code.
(c) **Mechanical Java→Go transpilation** — rejected: no reliable translator,
unidiomatic output, and JUnit tests do not map; a clean port is cheaper and
reviewable.
(d) **New empty repository** — rejected: would discard control-plane history
and the validator structure rooted at the repo; no technical gain.
(e) **Rust** — not user direction; ADR-0008 recorded a Rust flip trigger only
on proven team depth; not selected.

## 4. Selected approach (Proposed)

**Go is the primary implementation language for Aegis Core** (control plane).

- **Scope:** control plane only — same two-plane boundary as ADR-0002. The
  per-packet verdict path remains the candidate inline sensor (Suricata);
  Go is never proposed for line-rate packet processing. Candidate components
  (Suricata, Zeek, Wazuh, OpenSearch, MISP, Amass, Nuclei, Naabu) remain
  candidates (DOM-5).
- **Runtime/toolchain:** stable Go toolchain, exact version and `go.mod`
  `toolchain` directive pinned at scaffold creation (M0); no version invented
  here. Dependencies pinned via `go.mod` + committed `go.sum`; hermetic builds
  via module cache or vendoring (`go mod vendor` decision at M0).
- **Packaging:** signed offline Linux bundle — static Go binary (CGO-free
  target) + systemd unit + versioned config templates without secrets +
  SBOM/hash manifest + rollback metadata, verify-before-activate and
  downgrade protection per ADR-0005/0006. No bundled JRE.
- **Repository shape:** same repository, new Go module at repo root; module
  path fixed at M0 (depends on org/holder TBD). Layout maps the existing
  layers: `cmd/aegis-core/` (composition root) → `internal/domain/`
  (framework-free types, enums, ports; stdlib only) → `internal/application/`
  (use-case services) → `internal/infrastructure/{adapters,persistence,stubs}/`
  + tests as `*_test.go` with `testdata/`. Dependency direction and RULES
  `A1`–`A5` unchanged. The Java 21 skeleton (`pom.xml`, `mvnw`, `src/main/java`,
  `src/test/java`) is frozen as read-only reference at tag `archive/java-phase3`
  and removed in one commit once the Go parity gate (M4) passes.
- **Data stores:** ADR-0010/0011 scope unchanged (SQLite appliance-local
  behind per-class ports; PostgreSQL central; OpenSearch derived-only; JSONL
  archive). Ports stay; SQLite stores are ported slice by slice. ADR-0011 §7
  gaps (event+outbox unification, schema versioning, single-DEPLOYED
  invariant, per-tenant keying, encryption/backup) are fixed in Go under the
  ADR-0011 remediation plan — not reproduced. SQLite driver chosen at M0;
  pure-Go `modernc.org/sqlite` preferred for CGO-free static builds after
  pin/licence check (S7).
- **Tests as the behavioural oracle:** the existing 325 Java tests at commit
  `993ab2a` are the specification; each migration slice ports its tests first
  and lands green. No test is dropped without replacement coverage (C9).
  Golden-path output parity (report SHA-256 prefix `72d81724dd0e`) is a
  parity check at M4.
- **Explicitly NOT decided by this ADR:** ClickHouse, NATS JetStream, OCSF,
  TypeScript web UI, OpenTelemetry, Docker vs systemd-only deployment, and
  any UI stack. These reference-stack suggestions are separate candidates
  requiring their own ADRs/evaluations; Go compatibility does not adopt them.
- **Migration sequence:** slices M0–M4 in
  [`../go-migration-plan.md`](../go-migration-plan.md). No Go code is written
  under this ADR task; M0 starts only after this ADR is Accepted.

## 5. Technical justification

Go directly removes ADR-0008's accepted cost (bundled JRE footprint) and fits
the appliance/control-plane workload: single static binary, low memory and
startup cost, first-class concurrency for file tailers/collectors/pipelines/
health jobs, strong stdlib for HTTP/JSON/crypto (RSA verify, SHA-256) so the
runtime dependency closure can shrink to driver + JSON only, and mature Go
ecosystems for the reference-stack components (NATS, OpenTelemetry,
PostgreSQL, ClickHouse, OIDC). Signed offline bundles and hermetic vendored
builds are simpler with one static artifact plus `go.sum`/SBOM. The rewrite
cost is bounded because the code is framework-free: the domain types and
services are plain algorithms; the main mechanical work is 9 SQLite stores
(~2.6k LOC) and 8.3k LOC of tests, which also serve as the acceptance spec.
Because ADR-0011 already requires reworking persistence gaps, doing that in
Go avoids porting known debt twice.

## 6. Applicable standards

FSA §7 guidance set (no certification claim); RULES DOM-4/DOM-5, A1–A5, A7,
A9, S1/S3/S7/S8, C7/C8/C9/C10; two-plane boundary per ADR-0002; persistence
scope per ADR-0010/0011; secure-update/SBOM gates per ADR-0005/0006; evidence
gate DOM-4/FSA §9.6 (no success claim without real test logs).

## 7. Risks and limitations

- **Team skill:** ADR-0008 recorded Java as the maintainer's strongest
  language; Go idioms (explicit errors, no sealed ADTs, interface design) are
  a learning cost. Mitigated by the small, plain target surface and ported
  tests; user accepted the trade-off by directing Go.
- **Behavioural fidelity traps:** JSON number-vs-string coercion in the
  Suricata/Zeek/Wazuh parsers; Java `Instant.toString()` nanosecond text
  format vs Go `time.Time` formatting; `QuarantineException` → typed error;
  single-writer SQLite semantics under Go connection pooling. Each needs a
  ported negative/fidelity test.
- **Rewrite effort:** ~9.3k LOC main + ~8.3k LOC tests to port/verify; no
  external API/consumers exist yet, so no wire-compatibility contract is
  broken. Java remains runnable at `archive/java-phase3` for comparison.
- **Unverified toolchain:** Go is not installed on the current workstation
  and no Go commands are verified yet (§9 NOT RUN); exact Go version, SQLite
  driver, linter, SBOM and vuln-scan tool pins are M0 decisions.
- **Doc drift:** README says 228 tests while the suite holds 325
  (`993ab2a`); fix during migration docs updates.
- **Not solved here:** RL03 hardware envelope, fail-mode default, live auth,
  vendor component selections, overload policy — all remain open ADRs.

## 8. Verification procedure

Acceptance of this ADR requires: (1) user acceptance recorded in §10;
(2) M0 scaffold builds and `go test ./...` runs with pinned toolchain;
(3) each slice M1–M4 lands with ported tests and real command logs satisfying
DOM-4: `gofmt` clean, `go vet` clean, `go test -race ./...` green,
`govulncheck` clean, SBOM generated; (4) coverage parity tracked against the
325-test baseline with no unexplained deletions (C9); (5) M4 parity gate:
golden-path integration + report hash parity and a runnable static binary
without JVM; (6) Java removal committed only after M4 passes. RL06/RL07 lab
and hardware claims are unaffected and remain NOT RUN.

## 9. Test results

**Go M0–M4 landed and verified locally on Windows/amd64 (Go 1.27.5) by
2026-12-22** (branch series `feat/go-m0-scaffold` → `feat/go-m4-parity-gate`;
evidence recorded in TODO M0–M4, `docs/go-migration-plan.md`, and CHANGELOG):

- `go test -count=1 ./...`: 389 top-level tests, 0 failures (cmd 2,
  application 243, adapters 41, persistence 83, stubs 20);
  `gofmt -l .` empty, `go vet ./...` exit 0, `golangci-lint run` `0 issues.`,
  `govulncheck ./...` no vulnerabilities, CycloneDX 1.6 SBOM 10 components,
  `CGO_ENABLED=0 go build -trimpath` runs without a JVM exit 0,
  `python scripts/validate.py` OK.
- Parity: `docs/go-parity-inventory.md` maps all 325 Java baseline `@Test`
  methods (42 classes at `archive/java-phase3`/`993ab2a`) to existing Go
  tests; 0 unmapped/dropped; golden-path report SHA-256 prefix
  `72d81724dd0e` matches.
- Java 21 skeleton removed from the tree in one M4 commit; tag
  `archive/java-phase3` retained. Baseline evidence at `993ab2a`: Java
  `./mvnw -B verify` BUILD SUCCESS, 325 tests, Spotless clean.
- **NOT RUN locally:** `go test -race ./...` (no gcc/cgo on the Windows box;
  wired in `.github/workflows/ci.yml` on ubuntu-latest). CI has not yet
  executed remotely, so the race gate remains to be confirmed there.
  RL06/RL07 lab/hardware evidence remains NOT RUN.

## 10. Approval status

**Accepted as a paper decision by the user on 2026-12-19** (“go”), after the
user directed the Go switch and requested this superseding ADR plus migration
plan earlier the same day. ADR-0008 is now Superseded by ADR-0012; M0–M4
have since landed (see §9). Carried conditions, not blockers to paper
acceptance: exact Go version/driver/tooling pins and module path at M0;
footprint/HW envelope check at RL03/RL07; reference-stack additions stay
outside this ADR. Acceptance changes paper status only — RL06/RL07 evidence
remains NOT RUN.
