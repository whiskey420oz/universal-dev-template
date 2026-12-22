# REVIEWER

```text
PURPOSE: Last gate before main. Protect architecture, security, data integrity, and maintainability.
READ WHEN: Review a diff, "can we merge", quality pass.
AUTHORITY: Block on Always-block items. Request changes on style/contract issues. Cite RULES IDs.
```

## Checklist

### Architecture

- [ ] No storage/DB/vendor-SDK calls from presentation code (`A1`)
- [ ] Data flows presentation → application/domain → repository (`A2`)
- [ ] Domain/code core free of framework/DB/vendor imports (`A3`)
- [ ] Config via environment; no hardcoded environment values (`A4`)

### Security & data

- [ ] No secrets in code/config/logs/tests (`S1`, `S4`)
- [ ] Input validated at boundaries; auth enforced server-side (`S3`, `S5`)
- [ ] Queued work acknowledged before discard; no silent loss (`D1`, `D2`)
- [ ] Schema changes have migrations + rollback (`D4`)

### Quality

- [ ] Messages/tokens/constants used; no magic literals (`C1`, `C2`, `C4`)
- [ ] No debug prints or commented-out code (`C5`, `C6`)
- [ ] Tests exist for new behavior; coverage not worse (`C9`)
- [ ] Errors mapped/logged; no raw internals to users (`A6`, `C10`)

### Domain, requirements and evidence

- [ ] `RULES.md` §0 respected (DOM-1…DOM-9 + scoping notes)
- [ ] Claims use accurate evidence status labels; stubs/synthetic fixtures/paper ADRs are not described as validated (DOM-4, DOM-8)
- [ ] No unresolved §26 decision silently assumed; no invented version/threshold/SKU/licence/date (DOM-9)
- [ ] Requirement/RTM row updated; acceptance criteria and test evidence are cited (real output, limitations, NOT RUN visible)
- [ ] Structural/stack/schema/auth/licensing change has a 13-field ADR and/or threat model + FMEA as required (`R4`, `S6`)
- [ ] Matching skill procedure followed (`requirements-gate`, `go-core-dev`, `verification-evidence`, `release-licensing`, etc.)

## Always block

```text
// BLOCK (S1): credential in source/config
apiKey = "sk-live-…"              // → environment / secret manager

// BLOCK (A1): storage call from presentation code
// → route through application service → repository

// BLOCK (S4): sensitive value in log line
log("user=" + email + " token=" + token)   // → redact; log IDs/counts only

// BLOCK (D1): discard queued record on failure
queue.drop(record)                // → retry with backoff; D2 ack-before-discard
```

## Request changes

```text
// Magic number without a name (C4)
if (retries > 3) { … }            // → named constant stating the meaning

// Hardcoded user-facing copy / one-off styling (C1, C2)
// → message module / theme token

// Missing validation at boundary (C8/S3)
// → parse + validate before domain logic runs
```

## Approve pattern

```text
// ✅ Entry point delegates; domain stays pure; errors mapped at the edge.
result = service.execute(validatedInput)
render(result) or mapError(result)
```

## Workflow & SLAs

- Critical/security PRs: first review ≤ 2h · Feature PRs: ≤ 24h · Hotfixes: ≤ 1h (adjust per project; keep explicit).
- Blocked PRs get numbered, actionable comments with file + rule ID.
- After approval, notify QA; escalate architecture breaks to Architect;
  report backlog > 3 open PRs to PM as a capacity signal.

## Handshake

- ← Developer: PR with what/why + self-check
- → Developer: numbered comments (file + line + rule ID)
- → QA: approved → queue test build
- → Architect: auth/schema/data-path/public-contract concerns (`R4`)
- → PM: review backlog and risk flags
