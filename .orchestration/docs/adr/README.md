# Architecture Decision Records — FreshStart Aegis

ADRs record **significant** decisions: stack/framework, datastore choice,
auth model, sync/conflict policy, deployment shape, public contract changes,
licensing/SBOM choices, and any architecture that would be costly to reverse.
If reversing it later would hurt, it deserves an ADR.

Governing format: **Project Initialization Package v1.0 §2.3 (13 fields)**,
which is a superset of the ten FSA-RD-001 §10 fields. Existing ADRs 0001–0012
are grandfathered until they are next touched; new or revised ADRs must use
the 13-field template below. Procedure and review checklist: skill
`.orchestration/skills/adr-authoring/SKILL.md`.

## How to write one

1. Read the relevant RL packet, existing ADRs, `ARCHITECTURE.md`,
   `requirements-traceability-matrix.md`, and `RULES.md` §0. Pick the next
   zero-padded number and copy the template to `NNNN-short-title.md`.
2. Status is one of: **Proposed**, **Accepted**, **Superseded by ADR-NNNN**,
   or **Rejected**. Acceptance requires ARCHITECT + user approval (RULES `R4`).
   An Accepted decision is never edited silently; supersede it with a new ADR
   and cross-link both records.
3. Fill **all 13 fields**. "None / Unknown-TODO" is acceptable only when
   explicit, with the deciding owner/RL/ADR named — never omit a field.
4. Label evidence with the DOM-8 vocabulary (Verified, Inferred, Proposed,
   Accepted, Implemented, Lab-verified, Production-validated, Unknown). Do not
   invent versions, thresholds, SKUs, SLAs, dates, or licence terms; record
   NOT RUN items honestly.
5. Run `python scripts/validate.py`, update the index below, link the ADR
   from `ARCHITECTURE.md` Decisions table, and update
   `requirements-traceability-matrix.md` / `risk-register.md` / `TODO.md` /
   `CHANGELOG.md` as applicable.

## Template (13 fields — Guidelines v1.0 §2.3)

```markdown
# ADR-NNNN: <decision title>

- **Identifier:** ADR-NNNN
- **Status:** Proposed | Accepted | Superseded by ADR-NNNN | Rejected
- **Date:** YYYY-MM-DD
- **Deciders / approver:** <personas + user where required>

## 1. Context and problem

What forces are at play (problem, constraints, required qualities, current state)?

## 2. Requirements affected

List requirement IDs (FSA/Guidelines/RL/SRS) and link their RTM rows.

## 3. Alternatives considered

Options compared against the same criteria, including "do nothing" where relevant.

## 4. Technical evidence

Sources, experiments, measurements, prototypes. State evidence status
(Verified / Inferred / Proposed / Unknown) and cite real logs where they exist.

## 5. Advantages and disadvantages

Good, bad, and costly consequences of the chosen option and main alternatives.

## 6. Security implications

Trust boundaries, threat model link (`RULES S6`), authN/Z, secrets, data
protection, supply-chain/licence exposure; or "None identified — rationale".

## 7. Operational implications

Deployment, configuration, observability, backup/restore, failure handling,
rollback, operator workflow; or Unknown-TODO with owner.

## 8. Performance implications

Targets/measurements or Unknown-TODO (never invent thresholds); include
benchmark/envelope assumptions and where they will be frozen (RL03/RL07).

## 9. Migration or implementation cost

Work required, migration/rollback implications, affected components, effort
drivers (no invented dates/estimates unless sourced).

## 10. Final decision and justification

What we will do, specific enough to implement against, and why — including
applicable standards and approval status (FSA-RD-001 §10 items 6, 9, 10).

## 11. Verification requirements

Procedure, tests, evidence type, expected/pass-fail criteria, and status
(NOT RUN until executed). Do not claim Verified/Lab-verified without evidence.

## Appendix (optional): standards, approval evidence, change control

Applicable NIST/RFC/IEEE/OWASP references ("reference, not certification"),
approver names/dates/evidence, review trigger, supersession rule.
```

**13-field mapping (Guidelines v1.0 §2.3):** (1) decision title and
identifier and (2) status are the header fields above; sections 1–11 cover
(3) context and problem, (4) requirements affected, (5) alternatives
considered, (6) technical evidence, (7) advantages and disadvantages,
(8) security implications, (9) operational implications, (10) performance
implications, (11) migration or implementation cost, (12) final decision and
justification, and (13) verification requirements. Approval status and
applicable standards belong inside fields 12/13 and the optional appendix.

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
| [0008](0008-core-implementation-stack.md) | Core implementation stack: Java/Kotlin primary (RL02–RL07 gate) | Superseded by ADR-0012 |
| [0009](0009-managed-soc-multitenancy.md) | Managed SOC & multi-tenancy architecture (RL08) | Proposed |
| [0010](0010-persistent-store.md) | Persistent store: SQLite-local / PostgreSQL-central hybrid | Proposed (conditional) |
| [0011](0011-transactional-record-classes.md) | Transactional record classes on SQLite ports | Proposed (implemented; gaps listed) |
| [0012](0012-core-stack-go.md) | Core implementation stack: Go primary (supersedes ADR-0008) + migration plan | Accepted (paper decision, 2026-12-19) |
