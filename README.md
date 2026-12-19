# FreshStart Aegis

Proposed integrated network defense and SOC platform: a dedicated inline
security appliance between the existing firewall and the internal network,
with plug-and-play deployment as the objective. Product scope and research
baseline: [docs/FSA-RD-001.md](docs/FSA-RD-001.md) (FSA-RD-001 v1.0).
The forwarding architecture is a concept pending Research Line 02 and
laboratory validation — nothing here claims a built or validated appliance.

## Status

- Research Lines 01–07 paper packets complete (RL01 baseline in FSA-RD-001;
  RL02 ADR-0002 **Accepted paper decision** — L2+AF_PACKET evaluation baseline,
  unvalidated until lab; RL03–RL07 packets Proposed pending user HW/lab inputs).
- **Stack switch to Go directed (2026-12-19)**: [ADR-0012](.orchestration/docs/adr/0012-core-stack-go.md)
  (Proposed; supersedes ADR-0008 on acceptance) makes **Go the target Core
  language** — control plane only, static signed offline binary + systemd,
  same repository, tests-as-spec. Migration slices M0–M4 are in
  [`.orchestration/docs/go-migration-plan.md`](.orchestration/docs/go-migration-plan.md).
  No Go code exists yet; the Go toolchain is not installed on the current
  workstation, so Go commands are NOT RUN until M0.
- **Phase-3 stub skeleton landed** (Java 21/Maven, ADR-0008 — now the frozen
  legacy reference until the Go parity gate M4): workflow simulator, config
  validator, health evaluator, normalization, correlation/promotion,
  policy/threat-intel, enrolment, session, audit, exposure-scan,
  signed-media verification, log redaction, 9 SQLite stores, ingestion
  pipeline, outbox/signed policy pull, tenant lifecycle/reports, and fixture
  adapters (Suricata/Zeek/Wazuh/OpenSearch/MISP — synthetic shapes only).
  `./mvnw -B verify`: **325 tests pass**, Spotless clean (at `993ab2a`).
- Still **candidates / Unknown-TODO**: component selections (pending
  evaluation + licensing), data stores/retention details, hardware, envelope
  thresholds. Reference-stack suggestions (ClickHouse, NATS JetStream, OCSF,
  Next.js, OpenTelemetry, Docker) are **not** adopted by ADR-0012 — each
  needs its own ADR/evaluation. No datapath, vendor-live integration, UI, or
  lab validation yet — nothing here claims a built or validated appliance.
- See [`.orchestration/TODO.md`](.orchestration/TODO.md) live queue,
  [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md), and
  [`.orchestration/docs/stack-annex.md`](.orchestration/docs/stack-annex.md).
- Next (one at a time, user-gated): ADR-0012 acceptance → Go M0 scaffold →
  M1–M4 port; Phase-4 wiring still requires component evaluations +
  ADR-0005 acceptance + your hardware/lab for RL06/RL07.

## Quick start

```text
1. Read AGENTS.md, then .orchestration/README.md + RULES.md (load order).
2. Copy .env.example to .env and fill values locally (never commit .env).
3. Validate the control plane:  python scripts/validate.py
4. Target stack: Go (ADR-0012 Proposed) — toolchain pins + verified commands
   land at M0 (see .orchestration/docs/stack-annex.md; NOT RUN yet).
5. Legacy reference until Go parity (M4), JDK 21 required:
   ./mvnw -B verify   (325 tests, Spotless gate)
   java -jar target/aegis-core-0.1.0-SNAPSHOT.jar
   (SBOM: ./mvnw -B org.cyclonedx:cyclonedx-maven-plugin:makeAggregateBom —
    see stack annex; OWASP audit needs NVD_API_KEY env, see TODO.)
```

## Architecture

See [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md)
(single source of truth: two-plane model — inline data plane plus
management/control plane) and [`.orchestration/RULES.md`](.orchestration/RULES.md)
(numbered rules; §0 DOM-1…DOM-7 are the FreshStart Aegis domain laws,
derived from FSA-RD-001). Development workflow and agent personas live in
[`.orchestration/`](.orchestration/README.md) — start at
[`AGENTS.md`](AGENTS.md).

## Contributing

See repo-root [`CONTRIBUTING.md`](CONTRIBUTING.md) and
[`SECURITY.md`](SECURITY.md) (vulnerability reporting).

## License

Product licence intent is **proprietary** for original Aegis code/Core/management
(user decision 2026-12-15; integrated OSS keep their licences), but the repo
[`LICENSE`](LICENSE) file is still the unfilled MIT template and the copyright
holder name is TBD — replace before any distribution. Tracked in
[`.orchestration/TODO.md`](.orchestration/TODO.md).
