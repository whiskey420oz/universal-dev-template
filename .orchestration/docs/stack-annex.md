# Stack Annex — FreshStart Aegis

```text
PURPOSE: The ONLY place stack-specific commands and conventions live.
READ WHEN: Building, testing, linting, or running anything.
RULE: Core .orchestration stays language-agnostic. If it's Python/TS/Java/Go/
      Rust/C++/PHP-specific, it belongs here (or in RULES §0), never in core files.
STATUS: Stack NOT locked. This annex records knowns only; TBD fields name
  the deciding research line/ADR. Do not invent commands.
```

## Language & framework

- Language / runtime: *(TBD — ADR-0008 proposes Java/Kotlin primary per user decision inputs (Java strongest, enterprise-grade), pending explicit acceptance; Go fallback recorded; do not treat as locked)*
- Framework(s): *(TBD with stack ADR)*
- Package manager + lockfile: *(TBD with stack ADR — lockfile is committed once chosen)*
- Candidate components (FSA-RD-001 §4, **not selected** — pending compatibility,
  performance, security, maintenance, and commercial-licensing evaluation):
  Wazuh (SIEM/endpoint), OpenSearch (log analytics), Suricata (network
  IDS/IPS, inline candidate), Zeek (network intelligence), MISP (threat
  intelligence), OWASP Amass, Nuclei, Naabu. Each needs its own
  evaluation + ADR before its adapter is real (DOM-5).

Known command today (repo tooling, not product stack):

| Task | Command |
| --- | --- |
| Validate template/control plane | `python scripts/validate.py` |

## Commands (copy-paste exact; keep current)

| Task | Command |
| --- | --- |
| Install deps | *(TBD — stack ADR)* |
| Run (dev) | *(TBD — stack ADR)* |
| Build | *(TBD — stack ADR)* |
| Test (unit) | *(TBD — stack ADR)* |
| Test (integration/e2e) | *(TBD — stack ADR; lab tier at RL07 uses user HW/logs, DOM-4)* |
| Lint / format-check | *(TBD — stack ADR)* |
| Format (write) | *(TBD — stack ADR)* |
| Dependency audit | *(TBD — stack ADR must define vuln scan + SBOM/licence scan per RULES S7 / DOM-4; release blocked until defined)* |
| Database migrations | *(TBD — if/when a store is chosen; D4)* |

## Conventions for this stack

- Naming, module layout, error types, logging calls: *(TBD with stack ADR; layer mapping in ARCHITECTURE.md)*
- Layer mapping: how `ARCHITECTURE.md` layers map to real packages/folders: *(TBD — planned modules only, no skeleton)*
- Entry points: *(TBD — appliance services/management plane/entry points per RL02/RL04/RL06)*

## Stack-specific RULES additions

Add numbered rules here only if universal RULES cannot express them.
Otherwise reference universal IDs (`S1`, `A2`, `C9`…) directly.

| ID | Rule |
| --- | --- |
| — | — |

## Environment variables used by this stack

Mirror `.env.example`. Confirmed today: `APP_NAME` only (value
`FreshStart Aegis`), plus template `APP_ENV`/`LOG_LEVEL` examples —
`APP_ENV=development` is a local-dev example and must never be a shipped
production default (`S8`); production values are set explicitly per
environment. All other `.env.example` keys stay commented examples until
the stack/auth ADRs confirm them. Final contract: RL05/stack ADR,
finalized in Phase 2.

## CI wiring

*(TBD with stack ADR — point to the workflow/pipeline file and list gates
per `engineering-standards.md` → CI expectations: build → lint → tests →
dependency/SBOM/licence audit → artifact/secret scan. No production secrets
in CI. Until then the only wired gate is `python scripts/validate.py`.)*
