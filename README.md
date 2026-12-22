# FreshStart Aegis

Proposed integrated network defense and SOC platform: a dedicated inline
security appliance between the existing firewall and the internal network,
with plug-and-play deployment as the objective. Product scope and research
baseline: [docs/FSA-RD-001.md](docs/FSA-RD-001.md) (FSA-RD-001 v1.0) and the
Project Initialization Package v1.0 at `guidelines/FRESHSTART AEGIS.pdf`
(text reading copy: [docs/guidelines-v1-project-initialization.md](docs/guidelines-v1-project-initialization.md)).
The forwarding architecture is a concept pending Research Line 02 and
laboratory validation — nothing here claims a built or validated appliance.

## Status

- Research Lines 01–07 paper packets complete (RL01 baseline in FSA-RD-001;
  RL02 ADR-0002 **Accepted paper decision** — L2+AF_PACKET evaluation baseline,
  unvalidated until lab; RL03–RL07 packets Proposed pending user HW/lab inputs).
- **Stack switch to Go (2026-12-19)**: [ADR-0012](.orchestration/docs/adr/0012-core-stack-go.md)
  (Accepted paper decision, 2026-12-19; supersedes ADR-0008) makes **Go the
  Core language** — control plane only, static signed offline binary +
  systemd, same repository, tests-as-spec. **Go migration M0–M4 landed**
  (Go 1.27.5, module `aegis-core`, modernc SQLite driver; `go test` gate
  **389 tests pass**, golangci-lint/vet/govulncheck/SBOM/static-build clean —
  see TODO). All 325 Java baseline tests are mapped to Go tests in
  [`.orchestration/docs/go-parity-inventory.md`](.orchestration/docs/go-parity-inventory.md);
  golden-path report SHA-256 prefix `72d81724dd0e` matches. The Java 21 /
  Maven Phase-3 skeleton was **retired at M4** and remains only at git tag
  `archive/java-phase3` (`993ab2a`).
- **Go Core implementation** (control plane only): workflow simulator, config
  validator, health evaluator, normalization, correlation/promotion,
  policy/threat-intel, enrolment, session, audit, exposure-scan,
  signed-media verification, log redaction, 9 SQLite stores with schema
  migrations and ADR-0011 §7 remediation (unified event+outbox transaction,
  single-DEPLOYED index, append-only audit triggers, `VACUUM INTO` backup),
  ingestion pipeline, outbox/signed policy pull, tenant lifecycle/reports,
  and fixture adapters (Suricata/Zeek/Wazuh/OpenSearch/MISP — synthetic
  shapes only). Plan: [`.orchestration/docs/go-migration-plan.md`](.orchestration/docs/go-migration-plan.md).
- Still **candidates / Unknown-TODO**: component selections (pending
  evaluation + licensing), data stores/retention details, hardware, envelope
  thresholds. Reference-stack suggestions (ClickHouse, NATS JetStream, OCSF,
  Next.js, OpenTelemetry, Docker) are **not** adopted by ADR-0012 — each
  needs its own ADR/evaluation. No datapath, vendor-live integration, UI, or
  lab validation yet — nothing here claims a built or validated appliance.
- **LLM framework readiness (2026-12-22):** audited against Guidelines v1.0
  — see [`.orchestration/docs/guidelines-readiness.md`](.orchestration/docs/guidelines-readiness.md)
  (confirmed requirements, unresolved decisions, dependency map, gaps, skill
  routing). Six project skills are installed/pinned in `.orchestration/skills/`
  (registry: [`.orchestration/docs/skills-registry.md`](.orchestration/docs/skills-registry.md));
  OpenCode discovers them via `opencode.json`, Cursor/Codex read the registry.
  Seeds added for the risk register and requirements traceability matrix.
  Task 50 foundation drafts now exist for user approval:
  [`prd.md`](.orchestration/docs/prd.md), [`srs.md`](.orchestration/docs/srs.md),
  [`system-threat-model.md`](.orchestration/docs/system-threat-model.md),
  [`implementation-roadmap.md`](.orchestration/docs/implementation-roadmap.md),
  and the expanded
  [`requirements-traceability-matrix.md`](.orchestration/docs/requirements-traceability-matrix.md).
  None is an approved baseline or validation of product capability yet.
- See [`.orchestration/TODO.md`](.orchestration/TODO.md) live queue,
  [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md), and
  [`.orchestration/docs/stack-annex.md`](.orchestration/docs/stack-annex.md).
- Next (one at a time, user-gated): post-M4 work still requires component
  evaluations + ADR-0005 acceptance + your hardware/lab for RL06/RL07;
  ADR-0011 §11 residual acceptance inputs remain open (per-tenant keying,
  encryption at rest, offline drills, remote CI race evidence).

## Quick start

```text
1. Read AGENTS.md, then .orchestration/README.md + RULES.md (load order),
   the matching persona, and the matching skill (.orchestration/skills/).
2. Copy .env.example to .env and fill values locally (never commit .env).
3. Validate the control plane + skills pins:  python scripts/validate.py
4. Go (ADR-0012, M0–M4 landed; Go 1.27.5):
   go test ./...  ·  go run ./cmd/aegis-core
   (full commands/pins: .orchestration/docs/stack-annex.md; the demo runs the
    synthetic ingestion → correlation → promotion → incident → report path
    over a temporary SQLite database. No JVM or Maven required; Java sources
    were retired at M4 and survive only at tag archive/java-phase3.)
```

## Architecture

See [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md)
(single source of truth: two-plane model — inline data plane plus
management/control plane) and [`.orchestration/RULES.md`](.orchestration/RULES.md)
(numbered rules; §0 DOM-1…DOM-9 are the FreshStart Aegis domain laws,
derived from FSA-RD-001 and Guidelines v1.0). Development workflow, agent
personas and skills live in [`.orchestration/`](.orchestration/README.md) —
start at [`AGENTS.md`](AGENTS.md).

## Contributing

See repo-root [`CONTRIBUTING.md`](CONTRIBUTING.md) and
[`SECURITY.md`](SECURITY.md) (vulnerability reporting).

## License

Product licence intent is **proprietary** for original Aegis code/Core/management
(user decision 2026-12-15; integrated OSS keep their licences), but the repo
[`LICENSE`](LICENSE) file is still the unfilled MIT template and the copyright
holder name is TBD — replace before any distribution. Tracked in
[`.orchestration/TODO.md`](.orchestration/TODO.md).
