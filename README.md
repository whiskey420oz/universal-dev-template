# FreshStart Aegis

Proposed integrated network defense and SOC platform: a dedicated inline
security appliance between the existing firewall and the internal network,
with plug-and-play deployment as the objective. Product scope and research
baseline: [docs/FSA-RD-001.md](docs/FSA-RD-001.md) (FSA-RD-001 v1.0).
The forwarding architecture is a concept pending Research Line 02 and
laboratory validation — nothing here claims a built or validated appliance.

## Status

- Research Line 01 (product requirements/scope baseline): established (FSA-RD-001).
- Control plane adopted from the universal-dev template (Task 1 bootstrap):
  see [`.orchestration/TODO.md`](.orchestration/TODO.md) for the live queue.
- Stack, auth model, data stores, hardware, and L2-vs-L3 design are
  **candidates / Unknown-TODO** pending Research Lines 02–05 and ADRs.
  See [`.orchestration/ARCHITECTURE.md`](.orchestration/ARCHITECTURE.md) and
  [`.orchestration/docs/stack-annex.md`](.orchestration/docs/stack-annex.md).
- Next task (one at a time): RL02 — inline network architecture and
  packet-processing design (T2 in TODO).

## Quick start

```text
1. Read AGENTS.md, then .orchestration/README.md + RULES.md (load order).
2. Copy .env.example to .env and fill values locally (never commit .env).
3. Validate the control plane:  python scripts/validate.py
   (Product build/run commands: TBD with the stack ADR — see stack annex.)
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

See repo-root [`LICENSE`](LICENSE). Copyright holder is currently blocked
on owner input — tracked in [`.orchestration/TODO.md`](.orchestration/TODO.md).
