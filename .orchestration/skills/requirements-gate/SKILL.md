---
name: requirements-gate
description: Use before starting or accepting any engineering task to verify the requirement source, unresolved decisions, acceptance criteria, traceability and evidence status (Guidelines v1.0 Part I s2.1/s3 Stages 1-2; RULES DOM-4, DOM-8, DOM-9, C8).
---

# Requirements Gate

```text
PURPOSE: Stop "code first, requirements later". Turn a request into a traced,
         approved task card before implementation (Guidelines v1.0 s2.1, Stage 1-2).
LOAD WHEN: A feature, bugfix, design doc, spike or roadmap item is proposed.
OUTPUT:   Task card + TODO entry + RTM row + explicit unresolved questions.
```

## Procedure

1. **Read the requirement source before the request.**
   - `docs/FSA-RD-001.md` (FSA-RD-001 v1.0) and
     `docs/guidelines-v1-project-initialization.md` (reading copy of
     `guidelines/FRESHSTART AEGIS.pdf`, v1.0).
   - The relevant Research Line packet (`.orchestration/docs/*-rl0*.md`),
     ADRs in `.orchestration/docs/adr/`, and current `TODO.md` state.
   - `ARCHITECTURE.md` and `RULES.md` (especially s0 DOM-1..DOM-9).
2. **Classify the request.**
   - Confirmed requirement, gap fixing a confirmed requirement, or new idea.
   - Check Guidelines s26 "decisions that must not be assumed" and the repo's
     open ADRs/inputs. If the request depends on an unresolved decision, do not
     assume it: record the question and mark the task blocked (`[!]`) in TODO.
   - Accepted ADRs stay in force unless a documented superseding ADR exists
     (Guidelines s2.3).
3. **Fill the task card (Guidelines Stage 7 fields):**
   - Objective (one sentence)
   - Scope (in / out)
   - Dependencies (ADRs, RL inputs, other tasks, user decisions)
   - Expected changes (files/layers)
   - Acceptance criteria (measurable, verifiable)
   - Tests (software + security + failure where applicable)
   - Security considerations (trust boundary? RULES S6 threat model needed?)
   - Documentation updates (ARCHITECTURE, ADR, RTM, CHANGELOG, TODO)
   - Evidence type expected (see evidence-status labels below)
4. **Check the gate before coding.**
   - Structural/stack/schema/auth changes need ARCHITECT spec and an ADR
     before implementation (Guidelines s2.1, s3 Stage 5; RULES R4).
   - Do not start implementation while the architecture or requirements are
     not sufficiently established; keep the task small enough to verify alone
     (Guidelines s2.7).
   - For a test/verification task, load the `verification-evidence` skill.
   - For a decision, load the `adr-authoring` skill.
5. **Record traceability.**
   - Add or update a row in
     `.orchestration/docs/requirements-traceability-matrix.md`:
     requirement -> ADR/decision -> task -> verification -> status.
   - Add a TODO entry (priority, owner persona, acceptance criteria) if the
     task is not already there (PM owns backlog order).
6. **Label claims honestly** (RULES DOM-8): Verified, Inferred, Proposed,
   Accepted, Implemented, Lab-verified, Production-validated, Unknown.
   Proposed/Implemented never implies Verified or Lab-verified.

## Do not

- Invent thresholds, versions, SKUs, dates, licences, retention values or
  accepted decisions.
- Pre-empt Research Lines 02-08 or widen scope silently (PM + TODO only).
- Treat documentation, a stub, or synthetic fixtures as lab validation
  (DOM-4; Guidelines s2.5).
- Rewrite or discard existing work without inspection + a documented reason
  (Guidelines s2.6).
