# ARCHITECTURE — FreshStart Aegis

```text
PURPOSE: Single source of truth for layers, folders, data, and integrations.
READ WHEN: Any change to structure, state, auth, storage, APIs, or deployment.
RULE: If code contradicts this file, fix one of them in the same PR — never leave both.
SOURCE: docs/FSA-RD-001.md (repo root, v1.0) + Project Initialization Package
  v1.0 (guidelines/FRESHSTART AEGIS.pdf; reading copy
  docs/guidelines-v1-project-initialization.md). Candidate/subject-to-research
  items are tagged, never silently locked.
```

## Product

Proposed integrated network defense and SOC platform: a dedicated inline
appliance between the existing firewall and the internal network —
`INTERNET → EXISTING FIREWALL → AEGIS → INTERNAL NETWORK` — not replacing
the firewall; plug-and-play deployment objective. *(Locked: topology/role.
Forwarding implementation: subject to Research Line 02 + lab testing.)*

Users: authorized appliance operators/admins and SOC personnel. Exact role
titles/RBAC: **Unknown-TODO** (RL05/RL08). Internal-network systems are
traffic subjects, not necessarily system users.
Stack: **Core implementation = Go (ADR-0012 Accepted, 2026-12-19; M0–M4 landed);
candidate components not selected** (see below and `docs/stack-annex.md`).
Auth: **Unknown-TODO** — stub identity port until RL05 decides.
Data stores: **Proposed hybrid (ADR-0010, not yet Accepted)** — SQLite appliance-local
primary, PostgreSQL central transactional, OpenSearch derived projection only, JSONL archive.
Deployment: physical inline appliance concept; hardware, L2-vs-L3,
inline mode, bypass/watchdog/HA, fail-mode default all **Unknown-TODO**
(RL02/RL03 + lab). ADR-0002 (Accepted, paper decision) takes L2 bridge +
AF_PACKET as the RL07 *evaluation baseline only* — not a locked selection,
unvalidated until RL07.

**Locked stack? Core implementation — Go (ADR-0012 Accepted paper decision
2026-12-19, supersedes ADR-0008); components — no.**
Principle: integrate mature open-source technologies; proprietary effort
is Aegis Core orchestration/management
(FSA §4.1: "Reuse proven technology. Engineer the integration. Own the
product experience."). Candidate components (pending compatibility /
performance / security / maintenance / licensing evaluation, FSA §4):
Wazuh (SIEM/endpoint), OpenSearch (log analytics), Suricata (IDS/IPS inline),
Zeek (network intelligence), MISP (threat intelligence), OWASP Amass,
Nuclei, Naabu. **Core implementation stack: Go primary — user-directed
2026-12-19, ADR-0012 Accepted paper decision (supersedes ADR-0008); signed
offline static Linux binary + systemd unit** (Go was the recorded fallback in
ADR-0008; control plane only per ADR-0002). The Go implementation is the
only Core code in the tree since the M4 parity gate (2026-12-22); the
retired Java 21 Phase-3 skeleton remains available at tag
`archive/java-phase3` (`993ab2a`) as the historical behavioural reference;
see `docs/go-migration-plan.md` and `docs/go-parity-inventory.md`. Exact
commands/versions in `docs/stack-annex.md`. Candidate *components* above
remain unselected (DOM-5).
Change only with a superseding ADR + user ask. Reference-stack items
(ClickHouse, NATS JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) are **not**
decided by ADR-0012; each needs its own ADR/evaluation.

## Layers (law: dependencies point inward)

Aegis has **two planes**. The template request/response layering describes
the management/control plane only; RULES §0 scopes template rules accordingly.

```text
DATA PLANE (untrusted traffic, line-rate — no UI, no request/response flow)
  NIC / bridge / router → inline sensor verdict (candidate: Suricata inline)
    → forward | silently discard (per prevention policy; no RST/ICMP, DOM-1)
  passive observation (candidate: Zeek) — placement TBD, never presumed verdict
        │  asynchronous security events (queued, acknowledged — A7/D2)
        ▼
MANAGEMENT / CONTROL PLANE (operators; template layers apply here)
Presentation   UI / CLI / API handlers — thin, management only. No packet path.
Application    Use cases: event normalization/correlation, triage, policy
               lifecycle (propose → review → exception → deploy → rollback),
               incident/response orchestration, exposure-scan jobs, health.
Domain         Framework-free core: NormalizedEvent, EnforcementDecision
               (allowed/detected/prevented/unresolved/incident), Policy,
               PolicyException, Asset, Indicator; ports/interfaces. (A3)
Data           Repositories behind ports (names are contracts, not storage
               choices): Policy, Event, Indicator, Audit repositories.
Infrastructure Adapters (A5) + platform: NIC/bypass/watchdog, sensors/indexes/
               feeds/scanners behind adapters, config/secrets, logging, health.
```

Domain never imports presentation, data, infrastructure, or vendor SDKs.
Presentation never imports data/infrastructure directly (RULES `A1`–`A3`, `A5`).
Datapath/kernel/driver code, when it exists, lives in Infrastructure behind
ports; domain purity applies to policy/Core logic (layer-mapping ADR required
before datapath code — see TODO).

Vendor placement (all candidates, behind project-owned adapters per `A5`):
Suricata → inline-sensor + detection-event adapter (verdict-path
blocking/queueing semantics are **conditional on inline mode** —
AF_PACKET/NFQUEUE/DPDK per ADR-0002, never assumed; event egress async);
Zeek → network-intelligence log
source; Wazuh → SIEM adapter; OpenSearch → log-analytics repository;
MISP → threat-intel adapter (upstream candidate; Core holds cache, not truth);
Amass/Nuclei/Naabu → async exposure-scan job port.

**Aegis Core port sketch (contract-first; semantics TODO where marked):**
event normalization (malformed → quarantine, never crash collector; dedupe by
`(sourceType, sensorId, vendorEventId)`; NormalizedEvent schema v0.1 +
correlation/TI/enrolment contracts in `docs/security-intelligence-rl04.md`,
ADR-0004 Proposed); policy evaluation returning
allow / silent-drop / detect-only with `sensorUnavailable` surfaced distinctly
so the configured fail-mode (DOM-3) decides — ownership Core-vs-sensor-local
**Unknown-TODO**; policy lifecycle with audit record (`D3`); threat-intel fetch
with staleness flagging; async idempotent scan submit/status; component health
(incl. bypass/watchdog state, `A9`); identity stub port (`authenticate` /
`authorize`, mock adapter until RL05).

## Source tree (Go per ADR-0012; Java retired at M4)

Module names below are FSA §5 responsibilities, **not** folders/services.
Do not map them 1:1 to repos/packages — the Go tree uses layer packages only.

**Landed Go layout (ADR-0012 Accepted; migration slices M0–M4 verified;
Java 21 skeleton retired to tag `archive/java-phase3` at `993ab2a`):**

```text
cmd/aegis-core/main.go           composition root (stub demo entrypoint over temp SQLite)
go.mod / go.sum                  module aegis-core; Go 1.27.5; modernc.org/sqlite v1.64.0
internal/domain/                 framework-free types/enums/ports (stdlib only; A3)
internal/application/            use-case services (ingestion, correlation, promotion, policy,
                                 threat-intel, enrolment, sessions, incidents, reports, tenants,
                                 scans, media, redaction, outbox, signed policy pull, workflow)
internal/infrastructure/adapters/      Suricata/Zeek/Wazuh parsers, HTTP transport,
                                       MISP/OpenSearch fixture adapters (A5)
internal/infrastructure/persistence/   SQLite stores behind ports (events, outbox, tenant/binding,
                                       session, policy, enrolment, incident, scanjob, audit;
                                       migrations, unified event+outbox writer, backup)
internal/infrastructure/stubs/         in-memory stores, deny-by-default identity, fake ports
*_test.go + testdata/            ported tests (325-test Java baseline mapped in docs/go-parity-inventory.md)
```

The retired Java Phase-3 skeleton is kept only in git history at tag
`archive/java-phase3` (JUnit 5, synthetic fixtures labelled TBD-verify RL06).

```text
(planned) Aegis Core | Network Intelligence | Threat Defense |
          Threat Intelligence | Exposure Intelligence |
          Security Operations | Response | Management
```

Guidance: organize by capability first, layer second. Add a folder only when
the product requires it. Do not copy another project's tree wholesale.

## Data flow

```text
Control plane:
  sensor/feed/scanner event → adapter (vendor-native) → normalization (domain)
    → repository/port → application correlation/triage → operator (presentation)

Data plane:
  NIC → inline verdict → forward / silently discard
  event emission is a side channel; backpressure/loss policy TODO (DOM-1≠D1)
```

Sync/async + system-of-record policy: **Unknown-TODO.** One system of record
per data class (`A8`) is a *requirement to decide by ADR*, not yet decided:
raw vendor events (producing sensor), normalized events/enforcement actions
(Core candidate), policies+exceptions (Core candidate, versioned),
assets (**undecided** — discovery source vs Core registry), indicators
(MISP candidate upstream → Core cache), identities (**Unknown-TODO**;
per-component user stores are a split-brain risk), config/secrets
(environment/secret manager only, `S1`/`A4`). Conflict policy: **Unknown** —
FSA is silent; last-write-wins only where domain explicitly accepts it (`D3`
audit fields). Queued writes acknowledged before discard (`D1`–`D2`).

## Auth (proposed in ADR-0005 — not yet Accepted)

**Proposed (RL05, user decisions recorded 2026-12-15):** hybrid local baseline
+ optional federation, Core-mediated component access (ADR-0005 packet in
`docs/product-security-rl05.md`). Decided: both SMB (plug-and-play priority)
and enterprise segments; local accounts + Entra ID/Google Workspace SSO;
**offline local auth/core functions must work without internet** — cloud is
never a mandatory dependency. Core owns operator identity lifecycle/roles/
breakglass/audit; IdP owns credential proofing only; component accounts are
machine identities, never operator truth. Role titles/step-up/session values
remain [U-DECISION] — mechanism Unknown-TODO until ADR-0005 Accepted.
Locked: only authorized personnel perform policy exceptions/review/rollback
and receive SOC notifications (FSA §§1.2, 6.1); three identity classes
(operator / machine / traffic-subject-never-authenticated).

Until Accepted: stub identity behind an interface/port with a mock adapter;
live auth wiring gated until RL05 exit (then RL06). Never hardcode
credentials; never trust client-supplied role flags (`S5` — scoped to control
plane). S6 gate: no live trust boundary merges without its accepted threat
model + FMEA. Future multi-tenant operation: Research Line 08 (design input
only in RL05).

## Configuration & environment

- Secrets and environment values via environment variables / secret manager
  only (RULES `S1`, `A4`). `.env.example` at repo root is the contract.
  It is necessary, not sufficient: policy/ruleset/feed distribution and
  signing for plug-and-play appliances need their own model (**TODO**, RL06).
- Validate configuration at startup; fail fast with actionable messages.
  Invalid config/ruleset loads fail closed on the control plane (`S3` scope,
  RULES §0) — "keep last-good" behaviour is **undecided**, not assumed.
- Public/client-safe values are explicitly allowlisted — everything else
  stays server-side (or out of the client bundle entirely).
- Interface/VLAN/addressing/fail-mode values are configuration, never
  hardcoded (`A4`, DOM-3).

## Observability

- Structured logs (no secrets/PII/payloads per `S4`), levels by severity,
  correlation IDs. Full-payload capture is off unless configured + threat-modeled.
- Health/readiness **signals** for every component (`A9`): management plane,
  datapath forwarding, inspection active, ruleset loaded (version), event
  pipeline accepting/acking, bypass/watchdog state, thermal/fan/throttle
  (added RL03). `process up` ≠ inspecting;
  degraded fail-open must signal degraded, never green. Signal *vocabulary*
  (incl. bypass commanded-vs-actual) is defined in ADR-0002 §4 / RL03
  hardware requirements; thresholds frozen with the envelope (RL03/RL07).
- Error reporting wired before release; alerts on Critical failure modes.

## Non-negotiable architecture

1. Presentation never touches storage or vendor SDKs directly.
2. Graceful failure with mapped errors on the management plane — never raw
   internals to operators (`A6`); wire behaviour to untrusted senders is DOM-1.
3. No credentials in git; no environment values in source (`S1`, `A4`).
4. New modules follow this file's layering and tree; deviations need an ADR.
5. One system of record per data class (`A8`) — by ADR, per class above.
6. No component is "complete" without the DOM-4 evidence gate (FSA §10):
   tested, measured/recorded evidence, limitations documented. Lab claims
   require user-supplied real logs (RL07); docs alone never validate.

## Decisions

Significant choices (stack, datastore, auth model, sync/conflict policy,
deployment shape) are recorded as ADRs in `.orchestration/docs/adr/`.
New or revised ADRs carry all 13 Guidelines v1.0 §2.3 fields (a superset of the
ten FSA-RD-001 §10 fields; see `docs/adr/README.md` and the `adr-authoring`
skill). Existing ADRs 0001–0012 are grandfathered until touched. Requirements
traceability: `docs/requirements-traceability-matrix.md`; risks:
`docs/risk-register.md`. Link decisions here:

| ADR | Decision | Status |
| --- | --- | --- |
| [ADR-0001](docs/adr/0001-validator-project-identity.md) | Validator allows this project's own identity/candidate names | Proposed (pending user approval) |
| [ADR-0002](docs/adr/0002-inline-forwarding-suricata-mode.md) | Inline forwarding + Suricata mode: L2 + AF_PACKET RL07 baseline (conditional, unvalidated) | Accepted (paper decision, 2026-12-15; inputs deferred RL03/04/07) |
| [ADR-0003](docs/adr/0003-hardware-platform-reliability.md) | HW platform classes + reliability requirements (provisional, no SKU/threshold/default) | Proposed (provisional pending user inputs + RL07) |
| [ADR-0004](docs/adr/0004-security-intelligence-architecture.md) | Security intelligence: candidate placement, event schema v0.1, correlation, TI, enrolment contracts | Proposed (paper; overload policy needs acceptance pre-implementation) |
| [ADR-0005](docs/adr/0005-product-security-compliance.md) | Product security: hybrid auth proposal, identity SoR, encryption, signed updates, compliance register | Proposed (pending user/legal inputs) |
| [ADR-0006](docs/adr/0006-installation-workflow.md) | Plug-and-play installation workflow S0–S11, signed offline media primary | Proposed (pending user/HW inputs; live identity gated on ADR-0005) |
| [ADR-0007](docs/adr/0007-lab-validation-report.md) | RL07 lab validation report shell; master matrix Stages 0–10, all NOT RUN | Proposed (plan; zero claims validated) |
| [ADR-0008](docs/adr/0008-core-implementation-stack.md) | Core stack: Java/Kotlin primary (user-decided), Go fallback, signed Linux bundle | Superseded by ADR-0012 (Accepted 2026-12-19) |
| [ADR-0009](docs/adr/0009-managed-soc-multitenancy.md) | Managed SOC: (d)+(a) hybrid tenancy, outbound-only channel, tenantId reserved now | Proposed (pending pilot/role/residency decisions) |
| [ADR-0010](docs/adr/0010-persistent-store.md) | Persistent store: SQLite-local primary, PostgreSQL central, OpenSearch derived-only, JSONL archive | Proposed (conditional; user sizing/residency inputs owed) |
| [ADR-0011](docs/adr/0011-transactional-record-classes.md) | Transactional classes on SQLite ports (implemented Tasks 40-47) + verified gap list | Proposed; Go §7 remediation status recorded in §11 (acceptance inputs still owed) |
| [ADR-0012](docs/adr/0012-core-stack-go.md) | Core stack: Go primary (supersedes ADR-0008) + migration plan M0-M4 | Accepted (paper decision, 2026-12-19); M0–M4 landed, Java retired |

Planned ADRs (see TODO): component selection + licensing/SBOM (register in
RL05 packet); fail-mode
default + bypass/watchdog/HA finalization (RL03 provisional in ADR-0003;
ADR-0002 owns mechanism/health vocabulary); Go toolchain/driver pins landed at
M0 (ADR-0012, `stack-annex.md`; module path `aegis-core` remains a placeholder
until org/holder is decided); reference-stack candidates (ClickHouse, NATS
JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) each need their own
ADR if pursued;
data stores/retention (event schema v0.1 proposed in ADR-0004);
auth + identity system of record; system-of-record + conflict policy;
policy distribution/rollback mechanics; management-plane exposure;
Zeek placement; multi-tenancy (RL08).
