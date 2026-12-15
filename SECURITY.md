# Security Policy — FreshStart Aegis

## Reporting a vulnerability

Report suspected vulnerabilities privately to **{{SECURITY_CONTACT}}**
(do not open a public issue with exploit details). Include affected
version/commit, reproduction steps, and impact. Acknowledge receipt
within 2 business days; agree a disclosure timeline with the reporter.

## Supported versions

Only the latest release (or `main` during development) receives security
fixes unless the project documents otherwise in `ARCHITECTURE.md`.

## Security commitments (all projects using this template)

These mirror `.orchestration/RULES.md` §S. Summary only — RULES wins.

1. **No secrets in source or VCS.** Keys, tokens, and credentials come
   from the environment / secret manager only (`.env.example` is the
   contract; `.env` is gitignored).
2. **Least privilege.** Accounts, tokens, and network rules grant the
   minimum access the feature needs. Default-deny, opt-in exposure.
3. **Validate at trust boundaries.** All external input (requests, files,
   webhooks, queue messages) is validated before use.
4. **No sensitive data in logs.** Never log secrets, tokens, passwords,
   or unnecessary personal data. Redact by default.
5. **Dependency hygiene.** Pin versions, review updates, and run the
   stack's audit/vulnerability scan before release (see stack annex).
6. **Threat-model new trust boundaries.** New auth flows, public APIs,
   file ingestion, or third-party integrations require a short threat
   model (`.orchestration/docs/threat-model-template.md`) before merge.
7. **Secure defaults ship enabled.** Auth, transport encryption, and
   safe error responses are on by default; "dev mode off switches" must
   never reach production builds silently.
8. **Patch promptly.** Critical/High findings block release until fixed
   or formally risk-accepted by the project owner.

## Incident notes

On suspected compromise: revoke affected credentials, preserve logs,
rotate secrets, and record what happened in `CHANGELOG.md` [Unreleased]
without publishing exploit details. Post-mortems are blameless and brief.
