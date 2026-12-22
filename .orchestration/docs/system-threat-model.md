# System Threat Model and FMEA — FreshStart Aegis (baseline)

```text
PURPOSE: Baseline system/boundary threat model + failure-mode analysis for the whole appliance
         and Core control plane (Guidelines v1.0 §24 item 7; FSA §9.2/§9.3; RULES S6).
STATUS:  Draft / Proposed — NOT an accepted threat model. Live-boundary implementation remains
         blocked until the relevant boundary rows are accepted (ARCHITECT + REVIEWER sign-off).
SOURCE:  docs/FSA-RD-001.md §§6, 8, 9, 11; ARCHITECTURE.md; ADR-0002/0003/0004/0005/0006/0009;
         product-security-rl05.md; lab-validation-plan-rl07.md; risk-register.md.
NOTE:    No invented likelihood/impact scores, compliance claims or accepted residual risks.
         Verification IDs refer to the RL05/RL07 test families; execution is NOT RUN unless stated.
```

## 1. Scope and data flow

**Boundary in one sentence:** untrusted network traffic crosses an inline appliance between the
existing firewall and the protected internal network, while operators/SOC and supporting
components interact with a separate management/control plane.

```text
INTERNET → EXISTING FIREWALL → [B1 inline datapath: AEGIS ] → INTERNAL NETWORK
                                      │ events/telemetry
                                      ▼
                          [B2 datapath ↔ control event path]
                                      │
   [B3 sensor/endpoint → Core ingestion/index/query] ←→ [B4 operator/mgmt plane]
                                      │
   [B5 enrolment endpoint ↔ manager]  [B6 feed sync → cache/policy]
                                      │
   [B7 update distribution/signing]   [B8 hardware boot/physical]
                                      │
                         [B9 future tenant/SOC — design only]
```

Data crossing boundaries includes packet/flow metadata, normalized security events, policies
and exceptions, audit records, endpoint telemetry, threat-intelligence indicators, credentials/
sessions, update artefacts and health signals. Sensitivity/volume are configuration- and
deployment-dependent; exact retention/volume values remain Unknown-TODO.

## 2. Assets and actors

**Assets:** protected internal network availability/integrity; packet/flow and event data;
policies/exceptions; audit trail; operator and machine credentials; signing/update keys;
configuration/secrets; component availability; appliance health/bypass state; tenant data
(future); product integrity/reputation.

**Actors:** unauthenticated internet sender; traffic subject (never authenticated as an
operator); authorized operator/administrator; SOC analyst; machine identity (sensor/agent/
feed/update/Core component); account administrator/update approver/breakglass custodian;
insider; compromised component or feed; future managed-SOC analyst (RL08); supplier/build
pipeline attacker.

**Trusted by assumption (must be revisited):** the existing firewall performs its own function;
the appliance OS/hardware are not already compromised; signed artefacts come from the intended
publisher; operator endpoints are managed to the customer’s standard. These are assumptions,
not verified facts.

## 3. STRIDE threats → mitigations → verification

Rows are baseline/owed; “Owed” means the boundary model is not accepted and must be completed
before live implementation (S6). This table does not claim that mitigations are implemented.

| ID | Boundary | Threat (STRIDE) | Mitigation direction (RULES/ADR) | Verification / status |
| --- | --- | --- | --- | --- |
| TM-01 | B1 datapath | **Spoofing/repudiation:** sender disguises source; operator cannot reconstruct what was dropped. | Do not authenticate traffic senders; record internal event/metadata where configured; audit operator actions (`D3`, `DOM-1`/`DOM-2`). | V2/V3/V4; Owed — lab NOT RUN |
| TM-02 | B1 datapath | **Tampering:** malicious/ambiguous packets exploit parser or verdict logic. | Boundary parsing, fail-safe handling, no parser-to-verdict trust; component hardening; fuzz/abuse tests (`S3`, `A5`). | Parser-compromise rows Owed; RL07/RL05 NOT RUN |
| TM-03 | B1 datapath | **Information disclosure:** rejection behavior or timing reveals detection/enforcement. | No deliberate RST/ICMP for silent-drop; avoid overclaiming undetectability; document timeout inference (`DOM-1`). | V2; Owed — lab NOT RUN |
| TM-04 | B1 datapath | **Denial of service:** traffic load/attack exhausts CPU, memory, queues or link capacity. | Envelope/threshold freeze, backpressure/overload policy, health signals, bypass/watchdog per configured mode (`A7`, `DOM-3`). | B/R/L tests; Owed — NOT RUN |
| TM-05 | B1 datapath | **Elevation:** compromised sensor/Core component forges verdicts or bypasses policy. | Least privilege, component identity, signed policy, audit, health/verdict limits; no single component becomes policy truth (`S2`, `S5`). | ST/LT + RL07; Owed |
| TM-06 | B2 events | **Tampering/repudiation:** event loss or modification hides a prevention action. | Acknowledge before discard, durable outbox, append-only audit, integrity checks (`D1`–`D3`, `A8`). | Unit tests exist; overload/loss lab NOT RUN |
| TM-07 | B3 ingestion/index | **Spoofing:** unauthenticated sensor/agent submits events; **tampering** of indexed data. | Authenticated source channel, per-agent credentials, least-privilege query creds, validation/quarantine (`S3`/`S5`). | ST-1…ST-6; Owed — NOT RUN |
| TM-08 | B3 ingestion/index | **Information disclosure:** cross-tenant/unauthorized query exposes events. | Server-side object/tenant authorization, scoped ports, encrypted transport/at-rest (`S5`, `S8`). | Tenant-negative tests exist; live NOT RUN |
| TM-09 | B4 management | **Spoofing/elevation:** auth bypass, role escalation, client-supplied roles trusted. | Server-side authN/Z, deny-by-default, least privilege, breakglass controls, step-up where required (`S5`, ADR-0005). | ST-1…ST-6; live LT-1 NOT RUN |
| TM-10 | B4 management | **Repudiation:** operator action not attributable. | Append-only audit for auth/role/policy/exception/update/breakglass (`D3`). | ST-3/audit tests; lab NOT RUN |
| TM-11 | B4 management | **Information disclosure:** secrets/PII/payloads in logs, errors or UI. | Redaction at logger, mapped errors, no raw stack traces, payload capture off by default (`S4`, `A6`). | ST-4/ST-5; LT-8 NOT RUN |
| TM-12 | B5 enrolment | **Spoofing:** rogue agent enrols; **tampering** with agent identity/config. | Manager identity verification, per-agent unique credentials, no unauthenticated window, lifecycle/duplicate policy (`S5`, ADR-0004/0006). | ST-6/LT-2; Owed — NOT RUN |
| TM-13 | B6 feed/cache | **Tampering:** malicious/stale feed poisons indicators or policy. | TLS + provenance/signature where offered, sandbox/validate, staleness flags, no feed-to-verdict path (`S7`, ADR-0004). | Feed tests; Owed — NOT RUN |
| TM-14 | B6 feed/cache | **Information disclosure/licensing:** feed data redistributed contrary to terms. | Per-feed licence/API/privacy review, cache scope, SBOM/register (`S7`). | Licence review open (R-10) |
| TM-15 | B7 updates | **Tampering/elevation:** unsigned, downgraded or partially activated update; key compromise. | Signed packages mandatory, verify-before-activate, downgrade protection, rollback, key custody/rotation (`S7`, ADR-0005/0006). | LT-4; Owed — NOT RUN |
| TM-16 | B7 updates | **Denial of service:** update/reboot disrupts inline forwarding or leaves inspection off. | State per update phase, no default fail-mode, health verification, rollback, DOM-2 gap record (`DOM-3`). | R/THR-BOOT; Owed — NOT RUN |
| TM-17 | B8 boot/physical | **Tampering/elevation:** boot tampering, physical console, bypass manipulation, TPM/secure-boot gaps. | Secure boot/TPM only if fitted; physical access controls; bypass state visibility; no default shared credential (`S1`/`S8`). | HW-03/H-SEC-1; Owed — NOT RUN |
| TM-18 | B9 future tenant | **Elevation/information disclosure:** cross-tenant access or correlation. | Tenant scope server-enforced, per-tenant keys/partitions considered, cross-tenant correlation prohibited unless RL08 authorises (`S5`, DOM-7). | RL08 pilot; design only — NOT RUN |

## 4. FMEA (failure modes)

Inherited from ADR-0002/RL03; these rows are **not** a validated failure policy. No default
fail-open/fail-closed is selected (DOM-3).

| ID | Failure mode | Effect | Detection | Mitigation / decision needed | Verification |
| --- | --- | --- | --- | --- | --- |
| FM-01 | Inspection process hang/crash | Forwarding/inspection state unknown; possible traffic disruption | Health/watchdog, process/heartbeat signals | Watchdog/recovery; configured fail-mode; degraded signal never green | R1–R5; NOT RUN |
| FM-02 | Power loss | Appliance/off; possible link down or bypass state | Power/link telemetry; boot logs | Hardware bypass per fitted design; boot/forward-vs-inspect states distinct | HW/R; NOT RUN |
| FM-03 | Link/interface failure | Loss of path/asymmetry | NIC/link counters, health | Redundant links/HA undecided; visible degraded state | R/HW; NOT RUN |
| FM-04 | Storage full/corrupt | Event/audit loss, failed writes | Capacity/IO health, write errors | Backpressure/retention/alerting; no silent event loss (`D1`/`D2`/`D4`) | L/ST; NOT RUN |
| FM-05 | Parser/component compromise | Forged or missing events/verdicts | Integrity/health/anomaly signals | Isolation, least privilege, signed policy, audit; component not sole truth | ST/RL05; Owed |
| FM-06 | Feed unavailable/stale | Reduced intelligence coverage | Staleness flags/TTL, feed health | Continue with explicit staleness; no feed-to-verdict; licence review | Feed tests; NOT RUN |
| FM-07 | Enrolment failure/duplicate agent | Missing/duplicate telemetry | Enrolment state, duplicate detection | Unique identity, conflict policy, operator remediation | ST-6/LT-2; NOT RUN |
| FM-08 | Update failure/partial activation | Mixed versions, inspection gap, rollback needed | Version/health/signature checks | Verify-before-activate, atomic activation, rollback, DOM-2 gap record | LT-4/R; NOT RUN |
| FM-09 | Thermal/throttle | Dropped traffic/latency/inspection degradation | Thermal/fan/throttle signals | Envelope/thermal design, degraded signalling, lab soak | THERM/SOAK; NOT RUN |
| FM-10 | Tenant-scope bug (future) | Cross-tenant exposure | Tenant-negative tests, audit | Server-enforced scope, per-tenant keys/partitions; RL08 gate | RL08 pilot; NOT RUN |

## 5. Residual risks and acceptance

Mapped to `risk-register.md` (R-01…R-16). Highest: unvalidated inline datapath/hardware
(R-01/R-02), undecided fail-mode/overload (R-03/R-04), auth/encryption/tenancy acceptance
inputs (R-05…R-08), NOT RUN durability/lab/CI (R-09/R-12), licensing (R-10), incomplete
foundation documents (R-13), encrypted-traffic handling (R-14), reference-stack scope creep
(R-15), and agent/LLM drift (R-16).

**Acceptance status:** NOT ACCEPTED. Critical/High residual risks without a named owner and
review date block S6 sign-off. No risk is accepted on the user’s behalf.

## 6. Verification and sign-off

- Planned: RL05 ST/LT families, RL07 V/B/R/L/HW families, threat-model review, parser-abuse
  tests, auth/tenant-negative tests, update/downgrade tests, restore drills.
- Current evidence: framework/validator and Go control-plane unit tests only; all boundary/lab
  rows remain **NOT RUN**.
- Architect: TBD · Reviewer: TBD · Date: TBD · Status: **Draft / Proposed**.
