# Managed SOC & Multi-Tenancy — RL08 Packet (Proposed)

```text
PURPOSE: RL08 deliverable companion to ADR-0009: tenancy architecture,
  SOC connectivity, tenant lifecycle, incident operations, authorization
  matrix, reporting, STRIDE/failure modes, pilot criteria. PAPER ONLY —
  no tenant operation exists (DOM-7); pilot evidence owed by user (RL07/Phase 6).
READ WHEN: Deciding pilot shape; implementing tenantId reservation (next code task).
```

## 1. Tenancy recommendation: (d) appliance-per-customer + (a) tenant field at SOC

Physical datapath is per-customer by deployment (FSA §3). Central SOC store
starts as one store with mandatory server-derived `tenantId` on every record
(NormalizedEvent, Policy, EnrolmentRecord, AuditRecord, Indicator, ScanJob,
sessions, incident records). `tenantId` is the partition key from day one so
(b) per-tenant partition/index later is a storage migration and (c) per-tenant
store extraction stays feasible. Revisit triggers: index lifecycle/volume,
residency or contractual isolation/deletion-proof demands, noisy-neighbour,
per-tenant at-rest keys. Cross-tenant correlation/aggregation/comparative
reporting prohibited unless a future RL08 authorization explicitly allows it.

**Reserve now (code follow-up, before any persistent store):** required
non-null `tenantId` on the records above, server-derived from authenticated
machine→appliance→tenant binding at ingestion (never event payload hints;
`assetRef` stays unverified). Dedupe keys become tenant-prefixed
(`(tenantId, sourceType, sensorId, vendorEventId)`) or cross-customer sensor
collisions silently suppress events (D1). Correlation partitions by tenant
*before* COR-1…4 matching. Repository ports take server-enforced
`TenantScope` (resolved from IdentityPort assignments at Core, fail-closed on
missing/mismatch; sessions don't embed tenant lists — assignment revocation
takes effect via per-call re-auth). Current stub code has zero tenant fields
or scope params anywhere — this reservation is the first RL08 code task.

## 2. SOC connectivity: outbound-only, store-and-forward, pull-based policy

Appliance initiates TLS to SOC from the management plane with a unique
revocable per-appliance machine credential (ingestion-only rights; no
policy/verdict rights). **No inbound SOC-initiated connections** to the
appliance, ever. Downlink rides the outbound channel (persistent or polling;
interval [U-DECISION]). Event egress reuses ADR-0004 overload semantics:
bounded outbox, ack-before-discard, priority prevented/incident > detected >
allowed/telemetry > bulk, every event exactly one counted outcome
(persisted/quarantined/coalesced/shed-with-gap/deferred), gap markers +
PIPE health; SOC outage = deferred-for-retry, local inspection continues on
loaded ruleset, SOC-disconnected is its own degraded signal (never green).
Remote policy: signed staged bundle → verify → lifecycle
(propose→review→approve→deploy→verify-loaded→rollback), pulled by appliance;
keep-last-good **[U-DECISION]**; no feed-to-verdict path.

Tenant lifecycle: onboard (Tenant record + customer admin in Core SoR +
1:1 ApplianceBinding{applianceId, tenantId, credentialRef-vault-name});
operate (analyst→tenant assignments in Core, change-audited; IdP groups map
to capabilities, never re-enable Core-disabled); **suspended = SOC access
paused, appliance keeps protecting locally** (disabling protection is a
separate high-impact exception, never a tenant-status side effect);
offboard Active→Suspended→Offboarding→Exported→Deleted/Archived(legal hold)
with count/hash-verified export before deletion, D5 deletion in data layer,
audited tombstone; appliance wipe only via local step-up factory reset.

## 3. Incident operations + authorization matrix

System promotion creates an incident *candidate* (separate audited record:
incidentId, tenantId, constituents, reasons — schema fields exist, code
record does not yet). Workflow:
`CANDIDATE → TRIAGED → CONFIRMED | DISMISSED_FALSE_POSITIVE | UNRESOLVED |
UNDER_INVESTIGATION → CONTAINMENT_PROPOSED → APPROVED → RESPONSE_EXECUTED →
VERIFYING → RESOLVED → CLOSED` (+EXPIRED for stale exceptions).
Triage queue is tenant-scoped server-side; ordering precedence then age.

Matrix (RL05 bundles, deny-by-default, separable [U]): analyst confirms/
dismisses own tenants + proposes containment; policy proposer≠approver;
approver/deployer deploys+rollbacks signed artifacts; account admin manages
assignments (≠ own grants); Security Administrator/SOC Lead approves
high-impact exceptions (justification+expiry+audit; disable-protection
additionally dual-approved, time-boxed, auto-reverts with gap record);
breakglass is per-appliance local only (vault custody, never routine SOC path,
central breakglass if ever created must name one tenant, dual custody).
Stub gaps to close in code: per-action gates (`policy.propose/.approve/
.deploy/.rollback`, `incident.confirm`, `response.*`) replacing the single
`policy.manage`; proposer≠approver identity comparison; expiry enforced at
deploy/use. No auto-response from correlation alone — ever.

## 4. Reporting (derived only from collected normalized events)

Periodic posture (disposition/enforcement counts, policy versions, health/
degraded periods, TI staleness, **gap-loss disclosure**), incident reports
(constituent references, never payloads), enforcement counts per rule/policy
version. Generated server-side tenant-scoped; export audited (actor/scope/
counts/hash), expiring single-use delivery; identifiers minimized/pseudonymised
per collection policy [U-LEGAL]; retention 365d target (90d searchable +
archival, configurable) pending residency/legal basis.

## 5. STRIDE + isolation failure modes (S6 input; full models per boundary at implementation)

Boundaries: operator↔tenant data (IDOR, cred theft, escalation) · appliance↔SOC
channel (rogue endpoint, MITM/replay/downgrade, flood) · cross-tenant flows
(correlation merge, spoofed hints, aggregate leaks) · remote policy push
(tamper/wrong-tenant/replay) · reporting/export (bulk exfil, token reuse).
Required properties: server-derived scope on every op (S5), least-privilege
machine creds (S1/S2), validated channel input (S3), redaction (S4),
scope-tagged backups with restore-slot validation (D6), index tenancy chosen
per ADR-0009 §4 (per-tenant index/creds or mandatory server-injected filter +
tenant field + index-time binding check; bare `/_doc/<id>` PUT as in today's
fixture adapter must not reach live wiring). Private indicators partitioned
in TI cache (default-private; public feeds may classify global explicitly).

## 6. Stub-stage contract tests (NOT RUN — specify now, code after tenantId reservation)

CT-T1 repository scope enforcement (A queries B → empty/denied, mismatch ≠ all) ·
CT-T2 service-layer cross-tenant denial (policy/enrolment/report targets in B →
AUTH_DENIED + unchanged) · CT-T3 promotion→incident record shape + audit ·
CT-T4 audit completeness incl. incident/response/export actions. Current stubs
prove none of this (no tenant fields exist) — passing them later proves contracts
only, never isolation in production (DOM-4).

## 7. Pilot acceptance (user lab/pilot tenant; thresholds frozen pre-run)

P-1 onboarding exercised (tenant+subjects+endpoint enrolment, audit+hashes) ·
P-2 cross-tenant negatives: IDOR by known ids, wildcard/aggregate/export leaks,
ingestion binding spoof, dedupe collision both preserved, correlation
cross-tenant no-merge with within-tenant controls, private-TI lookup denial,
policy wrong-tenant/unsigned/downgrade/expired-exception rejection,
proposer=approver rejection, breakglass cross-tenant denial, audit/export
canary absence, backup cross-restore rejection, direct index access denial,
rogue/replayed channel commands, disable-protection without dual approval
denied — any disclosure = Critical fail ·
P-3 incident lifecycle end-to-end (event→promotion→confirmation→audited
response→tenant-only report, count-reconciled) ·
P-4 SOC-disconnect continuity (protection continues, reconciliation zero
uncounted loss, degraded signalled) ·
P-5 offboarding export (manifest counts/hashes, revocations, post-offboard denial).
Evidence: RL07 manifest protocol (hashes, clock proof, pre/post config hashes);
raw logs out of git. SLAs/support hours/report cadence: all [U-FROZEN].

## 8. Open user decisions

Pilot tenant count/profile + initial single-tenant confirmation · SOC role
titles + proposer≠approver freeze + named exception/breakglass custodians ·
residency + retention legal basis · report types/cadence/recipients ·
response-authority matrix sign-off · support hours/SLA values · pull interval ·
SOC hosting region · step-up op list + session values (RL05 carry-over).
States: **A** paper packet (this doc) · **B** design Accepted · **C** pilot-validated (T8 exit/Phase 6).
