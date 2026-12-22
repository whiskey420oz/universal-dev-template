<!-- What changed and why (required by RULES R3). Keep it short. -->

## Summary

<!-- One paragraph: problem, change, user/system impact. -->

## Type of change

- [ ] Feature
- [ ] Bug fix
- [ ] Refactor (no behavior change)
- [ ] Documentation only
- [ ] Security hardening
- [ ] Hotfix

## Risk & scope

<!-- Touching auth, data, sync, APIs, or public contracts? Say so. Structural
     changes need ARCHITECT acknowledgment (R4) and an ADR if significant. -->

- Blast radius:
- Rollback plan:

## Checks

- [ ] Builds, lints, and tests pass (stack annex commands)
- [ ] New/changed behavior has tests; coverage did not regress (C9)
- [ ] No secrets/PII in code, logs, or screenshots (S1, S4)
- [ ] Error/empty/loading states handled; no raw stack traces to users (A6)
- [ ] Requirement/RTM row updated; acceptance criteria traced (Guidelines §24)
- [ ] Structural/stack/schema/auth change has a 13-field ADR (`docs/adr/README.md`); new trust boundary has threat model + FMEA (S6)
- [ ] Matching skill procedure followed (`requirements-gate`, `adr-authoring`, `threat-model-fmea`, `go-core-dev`, `verification-evidence`, `release-licensing` as applicable)
- [ ] Docs updated (`ARCHITECTURE.md`, README, CHANGELOG) if applicable
- [ ] TODO.md updated; QA sign-off requested for Done items (R5)
- [ ] No invented §26 decision, threshold, version, date or licence claim (DOM-9)

## Evidence

<!-- Test output/command log excerpt, evidence record path/hash, screenshots or links. State evidence status (Verified / Inferred / Proposed / Accepted / Implemented / Lab-verified / Production-validated / Unknown), limitations, and NOT RUN items. Remove secrets from screenshots. -->

## Rule references

<!-- Cite RULES IDs checked, e.g. S1, A2, C6, D3, DOM-8, R1. Flag exceptions explicitly. -->
