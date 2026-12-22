---
name: go-core-dev
description: Use for Go implementation work in Aegis Core (module aegis-core) to follow the ADR-0012 Go-only architecture, layering, typed errors, persistence rules, test and gate commands from stack-annex.
---

# Go Core Development

```text
PURPOSE: Implement inside the landed Go Core architecture without breaking layering,
         parity, persistence guarantees or evidence gates.
LOAD WHEN: Any Go code/test change under cmd/ or internal/ (Core control plane).
OUTPUT:   Code + tests + updated TODO/RTM/CHANGELOG + gate evidence.
```

## Before coding

1. Load the matching persona (`DEVELOPER.md` for changes, `REVIEWER.md` for
   review, `QA.md` for verification) and `requirements-gate` if the task card
   is not already approved.
2. Read `ARCHITECTURE.md`, `.orchestration/docs/stack-annex.md`, and relevant
   ADRs: ADR-0011 (Go remediation status in s11), ADR-0012 (Go stack),
   ADR-0004 (event/correlation contracts), ADR-0010 (store proposal).
3. Confirm scope: `cmd/aegis-core` is the stub composition root; Core is the
   control plane only (ADR-0002/0004) — never claim inline forwarding,
   inspection, throughput or lab capability from unit tests.

## Repo conventions (Go)

- Toolchain/pins: Go 1.27.5, module `aegis-core` (placeholder), pure-Go
  `modernc.org/sqlite v1.64.0`, CGO-free static build
  (`CGO_ENABLED=0 go build -trimpath -o build/aegis-core.exe ./cmd/aegis-core`).
- Layers: `internal/domain` is stdlib-only and framework-free; services in
  `internal/application`; adapters/persistence/stubs in `internal/infrastructure`;
  dependencies point inward (RULES `A1`-`A5`).
- Expected failures are typed errors (`ValidationError`, `StateError`,
  `QuarantineError`); validate at boundaries (`C8`/`S3`); never log secrets or
  raw payloads (`S4`).
- SQLite changes go through per-component versioned migrations
  (`schema_migrations`), WAL + `synchronous=FULL`, unified event+outbox writes
  where both are touched, append-only audit triggers, `VACUUM INTO` backup
  (`D4`, ADR-0011 s11). Never silently change a port contract to hide a
  persistence gap — record residual risk instead.
- No new dependency, component, driver or major library without a licence
  review (`S7`) and an ADR when structural.
- Tests ship with the change (`C9`); all 325 Java baseline behaviours are
  mapped in `go-parity-inventory.md`; don't delete or weaken them.

## Gates (Windows or CI; put Go bin + tool bin on PATH)

```text
gofmt -l .                        # must be empty
go vet ./...
go test -count=1 ./...
golangci-lint run --timeout 10m
govulncheck ./...
CGO_ENABLED=0 go build -trimpath -o build/aegis-core.exe ./cmd/aegis-core
python scripts/validate.py
```

- `go test -race ./...` is CI-only when no C compiler is installed — report it
  as NOT RUN, never as green.
- Use `verification-evidence` for user-facing evidence records; use
  `release-licensing` before adding dependencies or preparing a release.
- Update `TODO.md` only with real command output; update `CHANGELOG.md` and
  the RTM row for requirement-affecting work.
