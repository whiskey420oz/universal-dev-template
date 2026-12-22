# Test Evidence Record — <test/requirement ID>

```text
PURPOSE: Reproducible-verification record per Guidelines v1.0 s22 and RULES DOM-4/DOM-8.
USE:     Copy this template for each notable verification run; keep it short but complete.
         Raw logs/pcaps stay out of git (record hashes/paths); never include secrets.
```

## Identification

- Requirement / task / ADR: `<IDs, links>`
- Evidence status: `Proposed | Implemented | Verified | Lab-verified | Production-validated | Unknown` (Guidelines s2.5)
- Test category: `Software | Network | Security | Reliability | Operational`
- Date / operator / role (QA or user): `<date> / <name or persona> / <environment>`
- Branch / commit under test: `<branch @ commit>`

## Preconditions & environment

- Preconditions: `<state, config, fixtures, thresholds frozen and where>`
- Environment: `<OS, hardware, tool versions, topology, network setup>`
- Inputs/fixtures: `<paths or hashes>`

## Procedure

```text
<exact reproducible commands or steps>
```

## Result

- Expected result / pass-fail criteria: `<with source of threshold or acceptance criterion>`
- Actual result: `<real output excerpt, counts, hashes>`
- Verdict: `PASS | FAIL | BLOCKED | NOT RUN`
- Evidence artifacts: `<relative paths, hashes/manifest, command output capture; raw logs kept where>`
- Limitations / deviations: `<anything not covered; reopened ADR/plan on failure>`

## Sign-off

- QA / reviewer: `<name/persona, date>`
- Follow-up tasks / bugs: `<TODO IDs or issue links>`
