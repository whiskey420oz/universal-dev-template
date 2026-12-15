# Threat Model — {{PROJECT_NAME}}: <feature/boundary> (copy & fill before merge, RULES S6)

```text
WHEN: New auth flow, public API, file upload/ingestion, webhook, queue consumer,
      third-party integration, tenancy boundary, or sensitive-data handling.
KEEP IT SHORT: One page. Revisit when the boundary changes.
```

## Scope & data flow

- Boundary in one sentence:
- Data crossing it (fields, sensitivity, volume):
- Diagram/link:

## Assets & actors

- Assets to protect (data, accounts, funds, availability):
- Actors: users, admins, services, unauthenticated internet, insiders…

## Threats → mitigations (fill rows; delete N/A with reason)

| # | Threat (spoof/tamper/repudiate/info-disclosure/DoS/elevation) | Mitigation (RULES ID) | Verified by |
| --- | --- | --- | --- |
| T1 | Impersonation / auth bypass | `S5` server-side authN/Z, least privilege `S2` | *(test/review)* |
| T2 | Injection / malformed input abuse | `S3`/`C8` boundary validation, schema parse | *(test)* |
| T3 | Sensitive data exposure (logs/responses/errors) | `S4`, `A6` mapped errors, redacted logs | *(log review)* |
| T4 | Cross-user/tenant access | `S2`/`S5` object-level authorization | *(negative tests)* |
| T5 | Resource exhaustion / retry storms | `A7` backoff + limits, rate/size caps | *(load/abuse check)* |

## Assumptions & residual risk

- Trusted components:
- Accepted residual risks (owner + review date):

## Sign-off

- Architect:
- Date:
