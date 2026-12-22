---
name: threat-model-fmea
description: Use when a change creates or alters a trust boundary (S6), introduces auth/API/ingestion/tenancy/data handling, or needs a failure-mode analysis (FMEA) for inline reliability per Guidelines v1.0 s9.2/s9.3 and RULES S6, DOM-3, DOM-4.
---

# Threat Model and FMEA

```text
PURPOSE: Short, evidence-linked STRIDE threat model + failure-mode analysis before merge/acceptance.
LOAD WHEN: New auth flow, public/management API, file/log ingestion, webhook, queue consumer,
           third-party integration, tenancy boundary, sensitive data, inline failure semantics,
           or any S6 gate in TODO/RL05/RL03.
OUTPUT:   Filled threat model (not the template), FMEA rows, risk-register updates, RTM/verification links.
```

## Procedure

1. Read `RULES.md` (`S2`-`S8`, §0), `ARCHITECTURE.md` two-plane model, and the
   matching RL packet (`product-security-rl05.md`, `hardware-requirements-rl03.md`,
   `security-intelligence-rl04.md`, `managed-soc-rl08.md`).
2. Copy `.orchestration/docs/threat-model-template.md` to a filled boundary
   document (or the boundary section named in RL05). Replace every placeholder.
3. Define:
   - Boundary in one sentence and the data flow crossing it (direction, fields,
     sensitivity, volume, trust level).
   - Assets and actors (operator, machine identity, traffic subject, internet,
     insider, compromised component).
   - Assumptions (trusted components, environment, hardware) and unknowns.
4. STRIDE rows: threat -> concrete mitigation with RULES IDs -> verification
   (test, review, lab evidence). Include STRIDE + abuse/misuse cases relevant
   to the boundary; do not claim "secure" without evidence.
5. FMEA for reliability-relevant changes: failure mode -> effect -> cause ->
   detection -> mitigation/detection -> verification (cite RL03/RL07 test IDs).
   Never hardcode a fail-open/fail-closed default (DOM-3).
6. Record residual risks in `.orchestration/docs/risk-register.md` with owner
   (TBD if unknown) and review trigger. Do not accept risk on the user's behalf
   unless explicitly authorised.
7. Link the threat model + verification rows in
   `.orchestration/docs/requirements-traceability-matrix.md` and the PR/ADR.
8. Run `python scripts/validate.py`; do not commit unfilled placeholders in
   live files.

## Do not

- Treat synthetic fixtures or unit tests as lab validation (DOM-4).
- Invent threat likelihood/impact scores or compliance claims.
- Skip the model because "it is only an internal service" — draw the boundary
  and state why it is trusted.
