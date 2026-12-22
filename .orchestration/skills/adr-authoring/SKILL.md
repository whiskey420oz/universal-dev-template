---
name: adr-authoring
description: Use when writing, reviewing or superseding an Architecture Decision Record so it satisfies Guidelines v1.0 s2.3 (13 fields) and FSA-RD-001 s10, with evidence statuses and verification requirements.
---

# ADR Authoring

```text
PURPOSE: Produce a complete, reviewable ADR; never silently change an Accepted decision.
LOAD WHEN: Any significant architectural, stack, schema, auth, data, deployment or
           licensing decision is proposed, reviewed, accepted or superseded.
OUTPUT:   ADR file + index/ARCHITECTURE rows + TODO/CHANGELOG updates.
```

## Procedure

1. Read `.orchestration/docs/adr/README.md`, `ARCHITECTURE.md` Decisions table,
   and any related existing ADRs. Reuse or supersede; never duplicate silently.
2. Pick the next zero-padded number and a short kebab title:
   `.orchestration/docs/adr/NNNN-short-title.md`.
3. Status is one of: **Proposed**, **Accepted**, **Superseded** (by ADR-NNNN),
   or **Rejected**. An Accepted decision is changed only by a new superseding
   ADR with new evidence (Guidelines s2.3).
4. Fill all **13 Guidelines s2.3 fields** (they also cover the ten FSA-RD-001
   s10 fields; see the template in `docs/adr/README.md`):
   - Decision title and identifier
   - Status
   - Context and problem
   - Requirements affected (IDs + links to RTM row)
   - Alternatives considered (including "do nothing" where relevant)
   - Technical evidence (sources, experiments, evidence status)
   - Advantages and disadvantages
   - Security implications (trust boundaries, threat model link, `S6`)
   - Operational implications (deployment, recovery, observability)
   - Performance implications (targets/measurements, or Unknown-TODO)
   - Migration or implementation cost
   - Final decision and justification
   - Verification requirements (procedure, tests, evidence, pass/fail)
   Include applicable standards and approval status inside the relevant
   fields (FSA s10 items 6, 9, 10).
5. **Evidence discipline:** mark unknowns and user inputs explicitly; do not
   invent versions, SLAs, thresholds, SKUs or licence terms. Use evidence
   status labels from RULES DOM-8. Cite real logs/tests or state NOT RUN.
6. When status changes, update:
   - `docs/adr/README.md` index
   - `ARCHITECTURE.md` Decisions table
   - `requirements-traceability-matrix.md` if requirements/tests are affected
   - `TODO.md` / `CHANGELOG.md` evidence as appropriate
7. Run `python scripts/validate.py` (links, core hygiene) before committing.

## Review checklist

- [ ] All 13 fields present and specific enough to implement against.
- [ ] Alternatives compared against the same criteria, not strawmen.
- [ ] Requirements affected and verification requirements are traceable.
- [ ] Security/operational/performance/migration implications stated or
      explicitly Unknown-TODO.
- [ ] No Accepted decision silently edited; supersession recorded both ways.
- [ ] Claims use evidence status labels; NOT RUN items are labelled.
