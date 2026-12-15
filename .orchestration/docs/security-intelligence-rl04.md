# Security Intelligence Architecture — RL04 Packet (Proposed)

```text
PURPOSE: RL04 deliverable companion to ADR-0004: placement, NormalizedEvent
  schema v0.1, correlation, threat-intel, enrolment contracts, overload
  proposal, stub plan, verification (C/L) tables. PAPER ONLY — all §4 techs
  remain candidates (DOM-5); live auth gated to RL05; proof at RL06/RL07.
READ WHEN: Building Phase-3 stub adapters/fixtures; planning RL06 wiring.
```

## 1. Placement (logical, per candidate) + trust boundaries

Flow (control plane): `sensor/feed event → adapter → normalization (domain)
→ repository port → application correlation/triage → operator`. Datapath
verdict path never blocks indefinitely on event egress (ADR-0002).

| Candidate | Proposed logical placement | Status |
| --- | --- | --- |
| Suricata | Inline sensor + event adapter on appliance datapath; EVE-style egress async side-channel; `sensorUnavailable` distinct (DOM-3 decides) | Baseline per ADR-0002, mechanism conditional |
| Zeek | Passive tap/mirror copy (placement TBD by mode), network-intelligence log source; **never verdict authority** | TBD (RL04/user) |
| Wazuh | Agents on endpoints (untrusted input, S3-validate); manager/enrolment control-plane (no verdict authority); indexer if selected is vendor-internal store, **not** auto Core SoR | Co-location TBD |
| OpenSearch | Candidate behind EventRepository port (A5); Core owns record class, index ≠ automatic truth | Store/retention TBD (ADR) |
| MISP | Upstream candidate; Core cache-aside, **cache never truth**; customer/vendor-operated/absent per feed licence | Per-feed gate (§4) |
| Amass/Nuclei/Naabu | Async exposure-scan job port; future event sources only here | Out of pipeline scope |

Boundaries: untrusted sender↔datapath (DOM-1) · datapath↔control (acked
async events only) · endpoints↔manager (enrolment/telemetry) · management
interface (separate NIC, never verdict path) · feeds↔Core cache · operator↔
presentation (S5 via stub port until RL05). SoR per class (`A8`): raw events=
producing sensor; normalized/enforcement=Core candidate; policies=Core
versioned; indicators=MISP upstream→Core cache; **assets undecided**;
**identities Unknown-TODO (RL05, split-brain risk)**; config/secrets=env only.

STRIDE sketch (RL05 input, S6): enrolment — rogue/stolen-secret enrolment,
package tampering, flood → unique revocable credentials (req.), signed
distribution TBD, audited transitions (D3), least-privilege scope (S2);
ingestion — spoofed sensor, forged fields, payload smuggling, parser
compromise, flood → authenticated source contract (RL05 mech.), schema
validate (C8/S3), quarantine, dedupe, sensors hold ingestion-only rights;
index/query — stolen adapter creds, query injection/exfil, tampering →
separate least-privilege creds, validate queries, adapter-only access (A1/A5);
feed sync — poisoned/MITM feed, provenance loss, leaks upstream → sandbox+
validate, provenance/staleness on every indicator, staging-only (§4);
operator plane — session/role spoof, escalation, unlogged actions →
server-side authn/z stub (S5), mapped errors (A6), audit every mutation (D3).

## 2. NormalizedEvent schema v0.1 (ECS-aligned core + Aegis extensions)

Domain type, framework-free. ECS alignment: `eventTimeObserved`≈ECS
`@timestamp`, `eventTimeIngested`≈ECS `event.ingested`, `schemaVersion`≈
`ecs.version`; DOM-2 disposition lives in Aegis extension fields.

| Field | Semantics |
| --- | --- |
| `schemaVersion` / `normalizationVersion` | `"0.1"` / adapter transform version (replay) |
| `eventId` | Core-assigned at normalization |
| `eventTimeObserved` / `eventTimeIngested` | RFC3339 UTC; sensor claim vs Core receipt |
| `clockSource` / `clockQuality` | sensor/appliance/endpoint/unknown · trusted/suspect/unknown (skew thresholds TBD) |
| `sourceType` / `sensorId` / `vendorEventType` | suricata/zeek/wazuh/core/scanner…; vendor type preserved verbatim |
| `vendorEventId` | Nullable; dedupe basis with source (below) |
| `flowId` / `sessionId` + community-flow id where emitted | Cross-sensor correlation keys (Suricata community_id ↔ Zeek — verify seed/config RL06) |
| `srcIp/dstIp/srcPort/dstPort/protocol/direction/interfacePairId` | 5-tuple + direction vs protected network; nullable per source |
| `disposition` | **detected/prevented/allowed/unresolved/incident** (DOM-2) |
| `enforcement` | forwarded / silently-discarded / detect-only + reason (≠ disposition) |
| `ruleId/ruleVersion/rulesetVersion`; `policyId/policyVersion` | Detection identity ≠ prevention-policy identity; both versioned |
| `assetRef` | assetId nullable + unverified hint (IP/hostname/agent id) |
| `indicatorRefs[]` | id+type+provenance per TI match (values per S4 policy) |
| `severity` / `vendorSeverityRaw` | Nullable ordinal (absent≠info); raw preserved, mapping TBD-verify |
| `rawRef` | `{pointer, sha256, captureMode, retentionClass}` — hash/pointer, **no payload by default** (S4); full capture only if configured+threat-modeled |
| `correlationId` / `relatedEventIds[]` / `incidentId` | Nullable until correlated/promoted |
| `encryptionVisibility` | plaintext-observed / metadata-only / endpoint-telemetry-only (DOM-6) |

Rules: dedupe key `(sourceType, sensorId, vendorEventId)` — absent/reused
vendor ids TBD-verify per source; uncertain dedupe must not silently drop
distinct events (D1); redelivery = no-op (A7). Malformed/schema-violating →
quarantine `{rawRef+hash, source, receivedAt, errorCode}` (counted outcome,
never crash/silent drop); verdict-unknown → `unresolved`, never `allowed`.
Unknown major schemaVersion/disposition → quarantine (S3 control-plane).
Additive fields = minor; rename/remove/enum-change = major. Stored events
immutable; re-normalization = new version linked to original (D4).
Vendor mappings conceptual only (Suricata EVE alert/flow, Zeek conn/dns/http
logs, Wazuh alerts) — exact keys TBD-verify RL06; fixtures labelled synthetic.

## 3. Correlation (application layer, deterministic, replayable)

| Rule | Logic (windows/thresholds TBD, user-frozen pre-test) |
| --- | --- |
| C1 Same flow | Shared flowId/sessionId across sensors → one group, constituents retained |
| C2 Cross-sensor | Same 5-tuple + overlapping skew-aware window from ≥2 sources → corroborated group; negative fixtures must NOT merge |
| C3 Asset-anchored | Same assetRef across network+endpoint events in window → one investigation group |
| C4 Indicator | Shared fresh indicatorRef in window → grouped; stale/expired flagged, not trusted |

Promotion: `incident` = separate audited record (D3) referencing constituents;
inputs = deterministic corroboration thresholds (TBD) and/or analyst
confirmation (**RL08** scope). No ML/scoring proposed. Encrypted traffic:
metadata/endpoint telemetry only (DOM-6). Idempotent over replay/quarantine
reprocessing. Auto-response from correlation alone is **blocked** (RL05 authz
+ D3 audit; response authorization RL08) — prevention only via configured
policy lifecycle.

## 4. Threat intelligence (cache-aside, staging-only)

`ThreatIntelPort.fetchSince(cursor)` per feed: indicators carry provenance
`{sourceFeed, sourceRecordId, fetchedAt, validUntil?, licenceClass}` +
tombstones (exact MISP semantics TBD-verify). States fresh/stale/expired/
revoked; stale served **flagged**, never as fresh; fetch failure → last
cache flagged + degraded health (A9), inspection continues on loaded
ruleset (keep-last-good for *policy* still undecided). Path: indicator →
candidate proposal (provenance/expiry/licence) → review → versioned Policy
(±exception) → deploy via adapter → verify loaded version → rollback.
**No feed-to-verdict direct path.** Per-feed checklist (→RL05 register):
SPDX+licence text, commercial/redistribution/derivative rights, attribution/
retention limits, update frequency/reliability evidence, SBOM entry (S7).

## 5. Enrolment lifecycle (contract only — stub IdentityPort)

States: `discovered → enrolment-pending → enrolling → authenticated →
configured → healthy/active ⇄ degraded/stale → decommissioned/revoked`
(+`rejected/failed`); every transition audited (D3). Identity classes kept
distinct: operator ≠ machine (agent/sensor) ≠ traffic subject (never
authenticated). Requirements now (mechanisms RL05): per-agent unique
revocable credentials, env/secret-manager only (S1), never client role flags
(S5), least-privilege telemetry-only scope (S2), fail-closed control-plane
validation (S3). Vendor enrolment hardening to verify at RL06 (candidate
defaults unsafe by assumption): enrolment secret/token required, manager
identity verification (TLS/CA), no default/shared credentials shipped,
remote enrolment window scoped. Failures: manager down → intent queued+acked,
retry/backoff, endpoint stays not-enrolled; duplicate agent → flagged manual
review (conflict policy Unknown), never silent overwrite; stale agent →
`lastSeen` degraded ≠ healthy; config-push failure → `configured`-pending
surfaced, not green. Agents hold **no** policy/verdict authority.

## 6. Overload/backpressure PROPOSAL (accept before implementation)

Bounded queues per source/class sized from RL03 worksheet (eps, burst,
retention); priority prevented/incident > detected > allowed/telemetry >
bulk metadata (ordering for ADR decision). Ack-before-discard: upstream ack
only after persist-or-quarantine; queue delete only after downstream ack
(D1/D2/A7). Every event ends exactly one way: `persisted | quarantined |
coalesced (ADR-defined duplicates/telemetry only) | shed-with-gap-marker |
deferred-for-retry`. Gap markers `{source,sensor,window,counts,reason}` +
PIPE health (depth/age/drop counters). Invariant: emitted = persisted +
quarantined + coalesced + shed(gap-accounted), zero uncounted loss.
Datapath never blocks indefinitely on egress — PIPE-degraded/`sensorUnavailable`
surfaced distinctly, DOM-3 decides traffic. Storage-full = declared degraded
mode (inspection continues, evidence flagged) pending thresholds.

## 7. Verification (all NOT RUN in Task 4)

Phase-3 contract tests (needs stack ADR tooling): **C1** golden-fixture
normalization round-trip · **C2** malformed→quarantine, collector survives ·
**C3** dedupe/idempotent redelivery · **C4** disposition mapping exhaustive
(unknown/sensorUnavailable distinct; encrypted→unresolved) · **C5** TI
staleness/expiry flagging · **C6** correlation fixtures incl. negative merges
+ promotion rules · **C7** stub enrolment lifecycle (illegal/duplicate/
unauth transitions rejected) · **C8** notification intent exactly-once.
RL06/RL07 lab: **L1** sensor→Core→index→operator count-for-count + V3 ack ·
**L2** clock skew per source vs frozen budget · **L3** asset resolution %
(ambiguous→unresolved) · **L4** feed fetch/expiry/disconnect behaviour ·
**L5** overload vs §6 policy (**blocked until policy Accepted**) ·
**L6** real endpoint enrolment on user HW · **L7** correlation FP/FN vs raw
sensors on labelled corpus (DOM-6 scope). Fixtures: sanitized (S4, consistent
pseudonymisation, key out of git) synthetics now, user-lab captures later;
raw logs/pcaps out of git with SHA-256 manifest.

## 8. Open inputs (owner=user unless noted)

Co-location per component (U, RL03 worksheet) · OpenSearch retention/index
lifecycle (U/ADR) · notification destination interface (U; schema here,
channel later) · feed sources+licences (U→RL05 register) · enrolment
reachability + deployment method (U/RL06; auth mech RL05) · lab endpoint
count/OS types (U) · NTP source + skew/window budgets (U) · staleness TTLs +
promotion/FP-FN/overload thresholds frozen pre-run (U) · evidence-storage
convention incl. pcap handling (U, pre-RL07) · asset SoR + conflict policy
(ADR) · identity SoR/mechanisms/RBAC (RL05).
