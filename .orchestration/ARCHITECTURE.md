# ARCHITECTURE — {{PROJECT_NAME}}

```text
PURPOSE: Single source of truth for layers, folders, data, and integrations.
READ WHEN: Any change to structure, state, auth, storage, APIs, or deployment.
RULE: If code contradicts this file, fix one of them in the same PR — never leave both.
```

## Product (fill)

{{ONE_LINE_PURPOSE}}

Users: {{USERS}}
Stack: {{STACK}}
Auth: {{AUTH_MODEL}}
Data stores: {{DATA_STORES}}
Deployment: {{DEPLOYMENT_MODEL}}

**Locked stack?** Record the chosen language/framework here plus build/test
commands (also in `docs/stack-annex.md`). Change only with an ADR + user ask.

## Layers (law: dependencies point inward)

Adapt names to the chosen stack; keep the direction. Example shape:

```text
Presentation   UI / CLI / API handlers — thin. Calls application services only.
Application    Use cases / orchestration — coordinates domain + data.
Domain         Entities, rules, ports/interfaces — framework-free core.
Data           Repositories, persistence, mappers, migrations.
Infrastructure DB/network clients, queues, vendor SDK adapters, config, logging.
```

Domain never imports presentation, data, infrastructure, or vendor SDKs.
Presentation never imports data/infrastructure directly (RULES `A1`–`A3`, `A5`).

## Source tree (fill)

Replace `{{SOURCE_TREE}}` with the real tree once the skeleton exists.
Until then, keep this sketch and mark folders as planned.

```text
{{SOURCE_TREE}}
```

Guidance: organize by feature/capability first, layer second. Add a feature
folder only when the product requires it. Do not copy another project's
folders wholesale.

## Data flow (default)

```text
User/system action
  → Entry point (UI / HTTP / CLI / job)  [validate at boundary — C8/S3]
    → Application use case
      → Domain logic (pure)
        → Repository / port
          → Storage or integration adapter  [transaction where invariants span writes — D3/D4]
```

Sync/async policy (fill): {{CONFLICT_POLICY}}
Default suggestion: single system of record per data class; queued writes
acknowledged before discard (`D1`–`D2`); last-write-wins only where the
domain explicitly accepts it, with `lastModified` audit fields (`D3`).

## Auth (fill)

{{AUTH_MODEL}}

Until filled: stub identity behind an interface/port with a mock adapter.
Never hardcode credentials; never trust client-supplied role flags (RULES `S5`).

## Configuration & environment

- Secrets and environment values via environment variables / secret manager
  only (RULES `S1`, `A4`). `.env.example` at repo root is the contract.
- Validate configuration at startup; fail fast with actionable messages.
- Public/client-safe values are explicitly allowlisted — everything else
  stays server-side (or out of the client bundle entirely).

## Observability

- Structured logs (no secrets/PII per `S4`), levels by severity, correlation IDs.
- Health/readiness endpoints or signals for every long-running component (`A9`).
- Error reporting wired before release; alerts on Critical failure modes.

## Non-negotiable architecture

1. Presentation never touches storage or vendor SDKs directly.
2. Graceful failure with mapped errors — never raw internals to users (`A6`).
3. No credentials in git; no environment values in source (`S1`, `A4`).
4. New modules follow this file's layering and tree; deviations need an ADR.
5. One system of record per data class (`A8`).

## Decisions

Significant choices (stack, datastore, auth model, sync/conflict policy,
deployment shape) are recorded as ADRs in `docs/adr/`. Link them here:

| ADR | Decision | Status |
| --- | --- | --- |
| — | — | — |
