# Architecture Decision Records — FreshStart Aegis

ADRs record **significant** decisions: stack/framework, datastore choice,
auth model, sync/conflict policy, deployment shape, public contract changes.
If reversing it later would hurt, it deserves an ADR.

## How to write one

1. Copy the template below to `NNNN-short-title.md` (next number, zero-padded).
2. Status line: Proposed → Accepted (by Architect + user) → Superseded/Deprecated.
3. Keep it to ~1 page: context, decision, consequences (incl. rejected alternatives).
4. Link the ADR from `ARCHITECTURE.md` Decisions table. Never edit an
   Accepted ADR's decision — supersede it with a new ADR.

## Template

```markdown
# ADR-NNNN: <title>

- Status: Proposed | Accepted | Superseded by ADR-NNNN
- Date: YYYY-MM-DD
- Deciders: <names/personas>

## Context

What forces are at play (problem, constraints, required qualities)?

## Decision

What we will do. Be specific enough to implement against.

## Consequences

Good, bad, and costly. Migration/rollback implications.

## Alternatives considered

Rejected options and why.
```

## Index

| ADR | Title | Status |
| --- | --- | --- |
| [0001](0001-validator-project-identity.md) | Validator allows this project's own identity/candidate names | Proposed |
| [0002](0002-inline-forwarding-suricata-mode.md) | Inline forwarding + Suricata mode (L2 + AF_PACKET baseline) | Accepted (paper decision) |
| [0003](0003-hardware-platform-reliability.md) | HW platform classes + reliability requirements (RL03 provisional) | Proposed (provisional) |
| [0004](0004-security-intelligence-architecture.md) | Security intelligence architecture + event schema v0.1 (RL04) | Proposed |
| [0005](0005-product-security-compliance.md) | Product security & compliance: hybrid auth, encryption, updates, register (RL05) | Proposed |
| [0006](0006-installation-workflow.md) | Plug-and-play installation workflow (RL06) | Proposed |
| [0007](0007-lab-validation-report.md) | Laboratory validation report shell + master plan (RL07) | Proposed (all NOT RUN) |
| [0008](0008-core-implementation-stack.md) | Core implementation stack: Java/Kotlin primary (RL02–RL07 gate) | Superseded by ADR-0012 (Proposed; effective on acceptance) |
| [0009](0009-managed-soc-multitenancy.md) | Managed SOC & multi-tenancy architecture (RL08) | Proposed |
| [0010](0010-persistent-store.md) | Persistent store: SQLite-local / PostgreSQL-central hybrid | Proposed (conditional) |
| [0011](0011-transactional-record-classes.md) | Transactional record classes on SQLite ports | Proposed (implemented; gaps listed) |
| [0012](0012-core-stack-go.md) | Core implementation stack: Go primary (supersedes ADR-0008) + migration plan | Proposed (user-directed 2026-12-19) |
