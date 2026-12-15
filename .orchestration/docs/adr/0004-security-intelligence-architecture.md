# ADR-0004: Security intelligence architecture (RL04) — proposed

<!-- All ten FSA-RD-001 §10 fields explicit. Paper only: no technology
     selected (DOM-5), no live auth (RL05 gate), test results NOT RUN (§9).
     Full packet: docs/security-intelligence-rl04.md -->

- **Decision ID:** ADR-0004
- **Status:** Proposed (pending user approval; unvalidated until RL06/RL07)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT (proposal) + REVIEWER/QA review; user approval required to Accept

## 1. Decision ID

ADR-0004 — Security intelligence architecture and integration plan (FSA Research Line 04).

## 2. Problem being solved

Integrate candidate Wazuh (endpoint/SIEM), Zeek (network intelligence),
OpenSearch (log analytics), MISP (threat intelligence), and Suricata event
egress behind project-owned adapters into one normalized, correlated event
fabric (FSA §8 #5 enrolment, #6 correlation/common formats/timestamps/asset
identities, #7 encrypted-traffic limits, #8 TI sources/licensing), without
selecting any vendor technology prematurely and without live auth before RL05.

## 3. Available alternatives

Placement co-located on-appliance vs external per component (Unknown-TODO,
sizing via RL03 worksheet); vendor-native passthrough vs one normalized
schema (passthrough rejected: multi-source correlation and DOM-2 disposition
need a common record); query-time-only correlation in the index vs
application-layer deterministic correlation (query-time-only rejected as
sole mechanism: promotion/gap accounting needs replayable app-layer records);
feed-direct-to-verdict vs feed→staging→policy lifecycle (direct rejected:
poisoned feeds must never silently become drop rules — Reviewer block).

## 4. Selected approach (Proposed-conditional)

Candidate placement + contracts as the RL07 evaluation baseline, selecting
no vendor: Suricata inline+event adapter on datapath; Zeek passive tap
(placement TBD, never verdict); Wazuh agents/manager/indexer behind its
adapter with no datapath verdict authority; OpenSearch candidate behind the
EventRepository port (Core owns the record class, index is not auto-truth);
MISP upstream candidate with Core cache (never truth). One ECS-aligned
`NormalizedEvent` schema v0.1 (observed/ingested timestamps, source +
vendorEventId dedupe, DOM-2 disposition enum, rule/policy ids+versions,
asset/indicator refs, rawRef pointer+hash — no payload by default);
malformed → quarantine; application-layer deterministic correlation
(C1 same-flow, C2 cross-sensor, C3 asset-anchored, C4 indicator-match;
unresolved→incident promotion audited, analyst confirmation is RL08);
cache-aside ThreatIntelPort with provenance/expiry/staleness flags feeding
the policy lifecycle only; enrolment lifecycle contract over the stub
IdentityPort (live auth RL05); stub/fake adapters + fixtures for Phase 3.
Event-overload policy **proposed** in the RL04 packet (bounded queues,
ack-before-discard, counted outcomes + gap markers) — **must be Accepted
before implementation** and RL07-overload-tested; shipping implicit shedding
blocks review (D1/D2/A7). Full detail: `docs/security-intelligence-rl04.md`.

## 5. Technical justification

Two-plane fit: datapath verdict never blocks indefinitely on event egress;
all vendor access sits behind Infrastructure adapters (A1–A3/A5); one
record per data class (A8) with undecided SoRs named for ADR instead of
split-brain by default (Wazuh indexer vs OpenSearch, per-component identity
stores). ECS-aligned timestamps (`@timestamp`≈observed, `event.ingested`≈
ingested, `ecs.version`≈schemaVersion) reuse a proven common schema;
Suricata `community_id` + Zeek connection records give a cross-sensor flow
correlation key to verify at RL06 (seed/config TBD-verify).

## 6. Applicable standards

FSA §7 set as guidance, not certification (FSA §7). RULES: DOM-2/DOM-5/DOM-6,
S1–S5/S8 (properties now, mechanisms RL05), A5/A7/A9, C8, D1–D3, R4.

## 7. Risks and limitations

Exact vendor field mappings TBD-verify at RL06 (fixtures synthetic until
then); placement sizing unknown until RL03 worksheet filled; asset SoR and
conflict policy undecided; retention/index lifecycle undecided; feed
licence/reliability per source unevaluated (→RL05 register); enrolment
auth mechanism RL05 (Wazuh enrolment defaults require hardening: enrolment
secret/token, manager verification, unique per-agent keys, no default
credentials — recorded as requirements, not assumed config); encrypted
traffic = metadata/endpoint telemetry only (DOM-6); correlation promotions
beyond deterministic rules TBD with labelled RL07 data; no auto-response
(RL08).

## 8. Verification procedure

Phase-3 contract tests C1–C8 (normalization fixtures, malformed→quarantine,
dedupe/redelivery, disposition completeness, staleness, correlation
fixtures incl. negative merges, stub enrolment lifecycle, notification
intent) once stack tooling exists; RL06/RL07 lab L1–L7 (real
sensor→Core→index→operator flow count-for-count, clock skew, asset
resolution, feed expiry, overload vs policy, real enrolment, correlation
FP/FN impact) with user-supplied logs/hashes. Details in RL04 packet §7.
Runnable now: `python scripts/validate.py` (doc-level only).

## 9. Test results

**None. NOT RUN.** C1–C8, L1–L7, and ADR-0002 V1–V9 all NOT RUN (no stack,
fixtures, or lab). Documentation never validates behaviour (DOM-4).

## 10. Approval status

**Proposed.** Accepted (paper) requires user approval (`R4`) with deferrals
recorded: auth/identity SoR + mechanisms + retention → RL05; distribution/
signing/keep-last-good + live enrolment → RL06; all validation → RL07.
Stub-verified (Phase 3) and lab-validated (RL06/07) are separate later
states; lab failure reopens T4.
