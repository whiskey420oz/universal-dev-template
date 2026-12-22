# RULES — FreshStart Aegis

```text
PURPOSE: Numbered laws. Agents must cite IDs (e.g. S1, A2, C3) when blocking work.
READ WHEN: Every session after README. Before commit, PR, and merge.
PRECEDENCE: §0 domain rules are highest priority. Then S (security).
  On conflict, the earlier section wins — then fix the conflict explicitly.
```

Keep this file short. Add project rules in §0 only; add stack rules in
`docs/stack-annex.md`. A 200-rule file gets ignored — prune ruthlessly.

---

## 0. Domain rules (FreshStart Aegis — derived from FSA-RD-001 + Guidelines v1.0)

Source: `docs/FSA-RD-001.md` (repo root) §§6, 9.6, 10 and §§2–5, 8, 11;
Project Initialization Package v1.0 (`guidelines/FRESHSTART AEGIS.pdf`, reading
copy `docs/guidelines-v1-project-initialization.md`) Part I §§2–4 and Part III
§§25–27. Anything those sources leave undecided stays undecided here — gaps are
listed in `.orchestration/TODO.md`, never filled by invention.

| ID | Rule |
| --- | --- |
| DOM-1 | **Silent discard ≠ silence internally.** Discard packets matching configured prevention rules; generate no deliberate TCP RST or ICMP rejection for silent-drop policies; discarded traffic must not reach the protected network. Record security events internally, preserve packet/flow metadata *where configured*, notify authorized SOC personnel, and support policy exceptions, review, and rollback. Never claim undetectability — timeouts may still leak inference. (§6.1) |
| DOM-2 | **Internal visibility.** Distinguish detected / prevented / allowed / unresolved-suspicious / confirmed-incident activity. Absence of an external rejection must not lose internal security evidence. (§6.2) |
| DOM-3 | **Inline failure is configurable; no default is stated.** The final failure policy must be configurable per customer requirements. Design must investigate hardware bypass, service health monitoring, watchdog/recovery, power-loss, link failure, process crash, HA/failover, and recovery/event reporting. Encoding fail-open *or* fail-closed as the default requires a Research Line 03 decision + ADR + lab evidence. (§6.3) |
| DOM-4 | **Evidence gate (§10).** No feature is validated by documentation alone (§9.6). Complete requires: requirements documented, architecture documented, dependencies/licenses reviewed, security risks assessed, implementation tested, performance measured where applicable, failure behaviour tested where applicable, evidence recorded, limitations documented. Every significant decision gets an ADR with all 13 Guidelines §2.3 fields (superset of the ten FSA §10 fields, incl. standards, verification procedure, test results, approval). Every test record states preconditions, environment, procedure, expected/actual result, evidence and pass/fail (Guidelines §22). |
| DOM-5 | **Candidates ≠ selected.** Every FSA §4 technology is a candidate pending compatibility, performance, security, maintenance, and commercial-licensing evaluation. Each FSA §8 challenge ends in a documented decision + verification report. Reuse proven technology; engineer the integration; own the product experience. (§§4, 4.1, 8) |
| DOM-6 | **Encrypted-traffic honesty.** Encrypted-traffic handling is an open evaluation (metadata, endpoint telemetry, authorized selective inspection). Never claim full payload inspection of encrypted traffic. (§8 #7) |
| DOM-7 | **Future ≠ current.** Multi-customer managed SOC, tenant isolation operation, RBAC, and remote policy management are future scope (§11, Research Line 08). The initial appliance does not include them; building them requires an RL08 decision. Tenant-isolation *design input* is pulled forward into RL05 only. |
| DOM-8 | **Evidence labels are mandatory.** Every capability/claim carries one of: Verified, Inferred, Proposed, Accepted, Implemented, Lab-verified, Production-validated, Unknown (Guidelines §2.5). Never describe a proposed design, a paper ADR, or a synthetic-fixture/stub result as implemented/validated capability; never claim throughput, reliability, security effectiveness or compatibility without reproducible evidence. |
| DOM-9 | **No invented accepted decisions.** Items listed in Guidelines §26 remain subject to evaluation/approval unless an Accepted ADR (e.g. ADR-0012 for the Core language) or recorded user decision resolves them. Do not assume defaults for open items (fail-mode, broker, datastore, retention, thresholds, providers, licensing); challenge weak assumptions instead of agreeing automatically. |

**Scoping notes (template rules vs inline packet path — read with § above):**

- `S3` "fail closed on invalid input" governs *control-plane* input (config,
  rulesets, feeds, management requests): reject invalid loads. Traffic
  behaviour when the appliance/inspection fails is DOM-3 (configurable, no
  default). Do not conflate the two scopes in review.
- `A6`/`C10` mapped errors govern *management-plane* responses to operators.
  DOM-1 governs wire behaviour to the untrusted sender. Silent internal
  failure (swallowed enforcement/config errors) is still a violation.
- `D1`/`D2` govern *security-event records*: never discard a queued event
  without downstream acknowledgement. Discarding a *packet* per DOM-1 is the
  intended verdict, not data loss. Event-pipeline overload/backpressure
  policy is currently undefined — shipping an implicit policy blocks review.
- `C1`/`C2` (localization/theme tokens) are dormant until a management UI
  stack exists; mark N/A-TBD with reason, do not invent i18n/theming.

---

## 1. Security (S)

| ID | Rule |
| --- | --- |
| S1 | Secrets, keys, tokens, and credentials come from the environment / secret manager **only** — never in source, config files, tests, or VCS. `.env` is gitignored; `.env.example` holds placeholders only. |
| S2 | Least privilege by default: minimum accounts, permissions, network exposure, and data retention the feature needs. Deny by default, allow explicitly. |
| S3 | Validate **all** input at trust boundaries (requests, files, webhooks, queues, env) before use. Fail closed on invalid input. |
| S4 | Never log secrets, tokens, passwords, session data, or personal data beyond strict necessity. Redact by default; logs are not a debug dump. |
| S5 | Authenticate and authorize every protected operation server-side (never trust client-supplied identity/role flags). Separate authentication from authorization. |
| S6 | New trust boundaries (auth flows, public APIs, uploads, third-party integrations, webhooks) require a short threat model (`docs/threat-model-template.md`) before merge. |
| S7 | Dependencies are pinned and audited. Run the stack's vulnerability scan before release; Critical/High findings from dependencies block release unless risk-accepted in writing. |
| S8 | Transport and storage encryption appropriate to data sensitivity; secure defaults ship enabled and cannot be silently disabled in production builds. |

## 2. Architecture (A)

| ID | Rule |
| --- | --- |
| A1 | Presentation/UI code **must never** call storage, databases, or vendor SDKs directly. It talks to application/domain services only. |
| A2 | Data access flows through one path: presentation → application/domain → repository/data layer → storage/integration. No side doors. |
| A3 | The domain/core layer is framework-free (no UI, DB, or vendor imports). Dependencies point inward only. |
| A4 | Configuration comes from the environment with typed/validated loading at startup. No environment-specific values hardcoded in source. |
| A5 | Third-party SDKs live behind adapter/client classes owned by this project — never called ad hoc from presentation or domain code. |
| A6 | Fail gracefully: user/system-facing errors are mapped, logged with context, and never expose raw stack traces, SQL, or internals. No blank-screen/crash-on-missing-dependency paths on main flows. |
| A7 | Async and sync work is explicit: queues/outboxes are acknowledged before discard; retries use backoff; handlers are idempotent where redelivery is possible. |
| A8 | One system of record per data class. Do not split truth across stores without an `ARCHITECTURE.md` decision and a conflict policy (currently **Unknown-TODO** — see `ARCHITECTURE.md`). |
| A9 | Every long-running component exposes health/readiness signals; every boundary emits structured logs sufficient to diagnose failures without a debugger. |

## 3. Code quality (C)

| ID | Rule |
| --- | --- |
| C1 | User-facing text comes from localization/message modules — no scattered hardcoded strings once i18n/messages are adopted. |
| C2 | Visual/design values come from theme tokens — no one-off literals scattered through features. |
| C3 | Public APIs are documented when the contract is non-obvious (inputs, outputs, errors, side effects). |
| C4 | No magic numbers/strings — named constants at the point of meaning. |
| C5 | No debug prints/ad-hoc console logging in committed code — use the project logger at appropriate levels. |
| C6 | No commented-out code in PRs — delete it; VCS is the archive. |
| C7 | Formatters/linters for the chosen stack run clean; style is tool-enforced, not reviewer-enforced. |
| C8 | Validate at trust boundaries with schema/types (forms, APIs, jobs, config) — parse, don't pass through loose dictionaries. |
| C9 | PRs must not reduce existing test coverage or delete passing tests without replacement coverage. |
| C10 | Error handling is explicit: expected failures are typed/mapped; unexpected failures are logged with context and surfaced safely (see `A6`). |

## 4. Data integrity (D)

| ID | Rule |
| --- | --- |
| D1 | No silent data loss: a failed write/sync **never** discards the record. Retry with backoff; surface for manual review after the retry budget. |
| D2 | Delete queued/outbox records **only after** confirmed downstream acknowledgement. |
| D3 | Mutations record who/what/when (`createdAt`/`updatedAt`/`lastModified` audit fields) where history matters. |
| D4 | Schema changes go through versioned migrations with a tested rollback/backup path. No destructive changes without a documented plan. |
| D5 | Records requiring authorization to delete/void are never deletable by ordinary flows — enforce in the data layer, not just the UI. |
| D6 | Backups exist, are restorable, and restoration is tested on the project's stated cadence (see `docs/engineering-standards.md`). Untested backup = no backup. |

## 5. Review and merge (R)

| ID | Rule |
| --- | --- |
| R1 | No merge to the main branch without REVIEWER checklist pass. |
| R2 | No merge with open Critical/High bugs. |
| R3 | Every PR describes what changed and why (use `.github/pull_request_template.md`). |
| R4 | Auth, schema, data-path, or public-contract changes need ARCHITECT acknowledgment (and an ADR if significant). |
| R5 | QA sign-off is required before a feature is marked Done in `TODO.md`. |
| R6 | Hotfix PRs still pass review — expedited, never skipped. Security fixes follow `SECURITY.md` disclosure handling. |

---

## Rule violation escalation

```text
Developer notices before commit   →  Fix before PR submission
Reviewer catches in PR review     →  Block PR; numbered comments citing rule IDs
QA discovers during testing       →  File bug citing the rule (e.g. "violates S4")
Post-merge violation discovered   →  Hotfix + brief post-mortem note in CHANGELOG
```

## Quick reference

```text
Before commit:    C1–C10, S1–S8 (scan)
Before PR:        A1–A9, D1–D6
Before merge:     R1–R6
Before release:   §0 domain rules, S6/S7, D4/D6, full QA pass
Every claim:      DOM-8 label (Verified/…/Unknown); DOM-9 unresolved ≠ decided
```
