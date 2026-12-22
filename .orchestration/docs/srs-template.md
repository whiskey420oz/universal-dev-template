# Software Requirements Specification (SRS) — <product/release>

<!-- Copy per Guidelines v1.0 s24 item 2. Derive requirements from FSA-RD-001,
     Guidelines v1.0, Accepted ADRs and recorded user decisions only. -->

```text
PURPOSE: <what this SRS covers>
STATUS:  Draft | Proposed | Approved (approver + date)
SOURCE:  FSA-RD-001 v1.0; Guidelines v1.0; Accepted ADRs; user decisions
TRACE:   Every requirement links to an ADR/decision, implementation task and verification.
```

## 1. Scope and context

- System boundary / two-plane view (`ARCHITECTURE.md`):
- Interfaces and external systems (candidates only unless selected by ADR):
- Assumptions and constraints:

## 2. Functional requirements

| Req ID | Statement (shall...) | Source | Decision/ADR | Task | Verification | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `<SRS-001>` | `<testable requirement>` | `<link>` | `<ADR/link>` | `<TODO>` | `<test/procedure>` | `<DOM-8 status>` |

## 3. Non-functional requirements

| Req ID | Category | Requirement / acceptance | Source / threshold status | Verification |
| --- | --- | --- | --- | --- |
| `<NFR-001>` | Performance / reliability / security / licensing / operability | `<TBD - do not invent>` | `<source>` | `<procedure>` |

## 4. External interfaces and data

- Inputs/outputs, event schema version, retention:
- Trust boundaries and threat-model links (`RULES S6`):
- Failure and degradation behaviour (DOM-3):

## 5. Verification approach

- Test categories (Guidelines s22): software, network, security, reliability, operational.
- Evidence records (`.orchestration/docs/test-evidence-template.md`) and gates:
- Open NOT RUN items / lab dependencies:

## 6. Approval and change control

- Approved by / date:
- Change rule: update RTM + CHANGELOG; significant changes need ADR.
