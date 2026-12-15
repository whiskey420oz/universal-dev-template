# ADR-0009: Managed SOC and multi-tenancy architecture (RL08) — proposed

<!-- All ten FSA-RD-001 §10 fields explicit. PAPER design only: no tenant
     operation exists (DOM-7), nothing validated (§9 NOT RUN).
     Full packet: docs/managed-soc-rl08.md -->

- **Decision ID:** ADR-0009
- **Status:** Proposed (pending user pilot/role/residency decisions)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT + PM/QA + REVIEWER analyses; user approval required to Accept

## 1. Decision ID

ADR-0009 — Managed SOC operations and multi-customer tenancy architecture (FSA Research Line 08).

## 2. Problem being solved

Design centralized monitoring, tenant isolation, analyst access, incident
workflows, response authorization, remote policy management, auditable
response, and customer reporting (FSA §§11, 12 RL08; §8 #10) — without
building single-tenant shortcuts that later make isolation impossible, and
without claiming any operation exists today (DOM-7).

## 3. Available alternatives

Tenancy store: (a) tenant field + server-scoped queries · (b) per-tenant
partition/index · (c) per-tenant store · (d) appliance-per-customer +
central SOC read path (physical datapath shape is (d) by deployment reality;
(a)–(c) is the central-store choice). Connectivity: inbound-managed vs
appliance-outbound store-and-forward + pull policy. Promotion locus:
appliance, SOC, or both (idempotent re-run).

## 4. Selected approach (Proposed)

**(d)+(a) hybrid:** one appliance per customer (local store = operational
SoR until replicated); central SOC replicates events into one store with
mandatory server-derived `tenantId` on every record class (NormalizedEvent,
Policy, EnrolmentRecord, AuditRecord, Indicator, ScanJob, Session/incident
records to come) — **reserved in schema now** (before any persistent store;
dedupe keys and correlation joins become tenant-prefixed). Every repository
port takes a server-enforced `TenantScope` resolved from authenticated
assignments, fail-closed; client-supplied tenant/scope is never trusted.
Appliance→SOC is **outbound-initiated only** (unique revocable machine
credential, ingestion-only rights), store-and-forward with the ADR-0004
overload/gap semantics; policy/feeds are **pulled** signed bundles through
the lifecycle (verify-loaded, rollback; keep-last-good [U-DECISION]).
Incident flow: system promotion → incident *candidate* → analyst triage →
**analyst-confirmed incident** (DOM-2 distinction preserved) → response via
separation-of-duties matrix (proposer≠approver; high-impact exceptions need
Security Admin/SOC Lead + justification + expiry + audit) → customer report.
Suspended tenant: SOC access pauses, appliance keeps local protection.
Revisit triggers (a)→(b)→(c): volume/index lifecycle, residency/contract
isolation demands, deletion-proof SLAs, noisy-neighbour, per-tenant keys.

## 5. Technical justification

Physical deployment already gives per-customer datapath isolation (d);
(a) is cheapest sound central-store pilot shape and `tenantId`-as-partition-key
makes (b) a storage migration, not a schema break — while deferring (c)'s
×N backup/upgrade machinery until demanded. Outbound-only channel preserves
the no-inbound-management exposure rule and offline operation (local
protection survives SOC outage by design). Server-derived scope at ports
makes cross-tenant leaks fail-closed rather than UI-hidden.

## 6. Applicable standards

FSA §7 guidance set incl. NIST 800-61 (incident inputs to SOPs), 800-53/ISO
control families (guidance, no certification). RULES: DOM-2/3/4/7, S2/S4/S5/
S6/S8, A5/A7/A8/A9, D1–D6, R4/R5.

## 7. Risks and limitations

Central-store blast radius under (a); poll latency for urgent containment;
tenantId retrofit cost grows once a persistent store ships (hence reserve-now);
keep-last-good, response-authority matrix, residency/retention legal basis,
role titles/step-up values all [U-DECISION]; TI cache sharing boundary
(global public feeds vs private per-tenant indicators, default-private);
appliance compromise → SOC trust must be scoped by revocable binding.

## 8. Verification procedure

Stub-stage (pre-pilot): tenant-scope contract tests CT-T1…T4 (repository scope
enforcement, cross-tenant denial with state unchanged, promotion→incident
record shape, audit completeness). Pilot P-1…P-5 (onboarding, cross-tenant
negative tests incl. IDOR/canary/index-direct-access, incident lifecycle
end-to-end, SOC-disconnect continuity, offboarding export) + Reviewer’s
13 negative isolation tests — detail in packet §§6–7. Evidence = user
lab/pilot logs + hashes (RL07 manifest protocol). All NOT RUN now (DOM-4).

## 9. Test results

**None. NOT RUN.** No tenant, SOC, or pilot exists. Runnable now: docs
validator only.

## 10. Approval status

**Proposed.** Paper-Accepted requires user decisions: pilot tenant count/profile
+ single-tenant initial confirmation; SOC role titles + proposer≠approver
freeze; residency/retention legal basis; report types/cadence; response
authority matrix sign-off; support hours/SLA values. Pilot-validated requires
RL08 exit evidence + QA R5. Code follow-up (tenantId reservation + scoped
ports) is the first implementation task after acceptance — before any
persistent store exists.
