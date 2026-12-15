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
- **Phase-3 stub skeleton landed** (Java 21/Maven, ADR-0008 Accepted):
  workflow simulator, config validator, health evaluator, normalization,
  correlation/promotion, policy/threat-intel, enrolment, session, audit,
  exposure-scan, signed-media verification, log redaction, and fixture
  adapters (Suricata/Zeek/Wazuh/OpenSearch/MISP — synthetic shapes only).
  `./mvnw -B verify`: **181 tests pass**, Spotless clean.
- Still **candidates / Unknown-TODO**: component selections (pending
  evaluation + licensing), data stores/retention details, hardware, envelope
  thresholds. No datapath, vendor-live integration, UI, or lab validation yet —
  nothing here claims a built or validated appliance.
- See [`.orchestration/TODO.md`](.orchestration/TODO.md) live queue,
  [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md), and
  [`.orchestration/docs/stack-annex.md`](.orchestration/docs/stack-annex.md).
- Next (one at a time, user-gated): Phase-4 wiring requires component
  evaluations + ADR-0005 acceptance + your hardware/lab for RL06/RL07.

## Quick start

```text
1. Read AGENTS.md, then .orchestration/README.md + RULES.md (load order).
2. Copy .env.example to .env and fill values locally (never commit .env).
3. Validate the control plane:  python scripts/validate.py
4. Build + test (JDK 21 required):  ./mvnw -B verify   (181 tests, Spotless gate)
5. Run stub demo:  java -jar target/aegis-core-0.1.0-SNAPSHOT.jar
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
