# Product Requirements Document (PRD) — FreshStart Aegis

```text
PURPOSE: Approved-baseline candidate for the FreshStart Aegis product scope (Guidelines v1.0 §24 item 1).
STATUS:  Draft / Proposed — requires user approval; not an approved baseline yet.
SOURCE:  docs/FSA-RD-001.md (v1.0, 2026-12-15); Project Initialization Package v1.0
         (guidelines/FRESHSTART AEGIS.pdf; reading copy docs/guidelines-v1-project-initialization.md);
         Accepted ADRs (notably ADR-0002, ADR-0012) and recorded user decisions 2026-12-15.
TRACE:   requirements-traceability-matrix.md; SRS docs/srs.md; open decisions in guidelines-readiness.md §3.
NOTE:    No invented thresholds, dates, SKUs, market facts or accepted decisions. Items marked
         Unknown-TODO stay open until an ADR/user decision resolves them (RULES DOM-9).
```

## 1. Problem, vision and positioning

- **Problem:** organizations need a unified view of network behavior, endpoint telemetry,
  security events and threat intelligence; a perimeter firewall alone does not provide that
  integrated view (FSA §1.1).
- **Vision:** a plug-and-play network defense and SOC platform that lets an organization
  monitor, detect, investigate and prevent malicious network activity through a unified
  security appliance (FSA §1.2).
- **Positioning:** Aegis is **not a firewall replacement**. It operates alongside the existing
  firewall, adding inline inspection, endpoint monitoring, threat intelligence, analytics and
  response (FSA §1.3; Guidelines FSA-005).
- **Value proposition:** integration and orchestration of proven open-source security
  technology behind one product experience, not re-implementation of mature engines
  (FSA §4.1; Guidelines FSA-010/FSA-011).

## 2. Users and segments

| User / segment | Needs | Status / source |
| --- | --- | --- |
| Appliance operator / administrator | Install, configure, review exceptions, deploy/rollback policy, manage updates | Confirmed role class; exact titles/RBAC Unknown-TODO (RL05/RL08) |
| SOC personnel | Investigate events/incidents, review prevention actions, receive notifications | Confirmed role class; role model Unknown-TODO (RL05) |
| SMB customer (priority segment) | Low-complexity, plug-and-play deployment | User decision 2026-12-15 (both SMB and enterprise) |
| Enterprise customer | Integration with existing security operations and identity | User decision 2026-12-15 |
| Internal-network users/systems | Traffic subjects; not necessarily system users | FSA §1; RULES §0 |
| Future managed-SOC team | Multi-customer monitoring and response | Long-term direction; operation is RL08/ADR-0009 Proposed, not current scope (DOM-7) |

## 3. Confirmed product requirements

Priority is **proposed** for PM confirmation; it does not create a new product decision.
Status uses RULES DOM-8 labels. "Accepted" cites an explicit source decision (Guidelines
§25/§27, an FSA requirement, or a recorded user decision) and does not imply implementation
or lab validation; the PRD document itself remains Draft/Proposed pending baseline approval.

| ID | Requirement | Source | Priority (proposed) | Status |
| --- | --- | --- | --- | --- |
| PRD-001 | Provide one integrated network-defense and SOC platform, not a collection of unrelated tools. | FSA §1.2, §2; Guidelines §25 FSA-002 | P0 | Accepted (Guidelines §25 FSA-002); Core control plane only |
| PRD-002 | Deliver as a dedicated physical inline appliance positioned between the existing firewall and the internal network (`INTERNET → FIREWALL → AEGIS → INTERNAL NETWORK`), alongside — not replacing — the firewall. | FSA §1.3, §3.1; FSA-003/FSA-004/FSA-005 | P0 | Accepted (Guidelines §25 FSA-003/004/005); hardware/topology Unknown-TODO |
| PRD-003 | Minimize deployment complexity through plug-and-play initialization, health checks, rule loading, discovery, event collection and dashboard availability where technically possible. | FSA §3.3; FSA-006 | P0 | Accepted (Guidelines §25 FSA-006); workflow ADR-0006 Proposed, not lab-validated |
| PRD-004 | Inspect and forward network traffic inline, applying configured detection/prevention policy while maintaining forwarding for permitted traffic. | FSA §2.1, §3.2; ADR-0002 | P0 | Proposed (ADR-0002 paper baseline, unvalidated); data plane NOT implemented/lab NOT RUN |
| PRD-005 | **Silent Threat Discard:** discard traffic matching prevention policy without deliberate TCP RST/ICMP rejection, prevent discarded traffic reaching the protected network, record internal events/metadata where configured, notify authorized SOC personnel, support exceptions/review/rollback; make no undetectability claim. | FSA §6.1; FSA-NET-STD-001; RULES DOM-1 | P0 | Accepted (Guidelines §25 FSA-007; RULES DOM-1); control-plane types/tests only; lab NOT RUN |
| PRD-006 | Maintain internal security visibility distinguishing detected, prevented, allowed, unresolved-suspicious and confirmed-incident activity; no loss of internal evidence when external rejection is absent. | FSA §6.2; RULES DOM-2 | P0 | Accepted (Guidelines §25 FSA-008; RULES DOM-2); Implemented (Core control-plane stubs, unit-tested); data plane NOT RUN |
| PRD-007 | Make inline failure handling configurable per customer; investigate hardware bypass, health monitoring, watchdog/recovery, power/link/crash failure, HA/failover and recovery reporting; do not hardcode a fail-open or fail-closed default. | FSA §6.3; FSA-REL-001; RULES DOM-3 | P0 | Accepted (FSA §6.3 requirement; RULES DOM-3); decision/lab NOT RUN (ADR-0003 Proposed) |
| PRD-008 | Reuse proven open-source security technology; keep proprietary effort focused on orchestration, unified configuration, normalization/correlation, policy, response, health and management. | FSA §4, §4.1; FSA-010/FSA-011 | P0 | Accepted (Guidelines §25 FSA-010/011); components remain candidates (DOM-5) |
| PRD-009 | Provide the eight product modules: Core, Network Intelligence, Threat Defense, Threat Intelligence, Exposure Intelligence, Security Operations, Response, Management. | FSA §5 | P1 | Accepted (source scope FSA §5); only Core control-plane skeleton exists |
| PRD-010 | Integrate threat intelligence (candidate MISP and suitable external sources) with provenance, freshness and licensing controls; feeds must not directly authorise a verdict. | FSA §2.7, §4, §8 #8; RL04 | P1 | Proposed; ADR-0004 Proposed, feed/licence inputs open |
| PRD-011 | Provide exposure intelligence through authorized external discovery/assessment (candidate Amass/Nuclei/Naabu) with rules-of-engagement and licensing gates. | FSA §4, §8 #9; RL04/RL05 | P1 | Proposed; component evaluation/RoE NOT RUN |
| PRD-012 | Collect configured endpoint telemetry (candidate Wazuh) with enrolment, authentication and lifecycle management. | FSA §2.3, §8 #5; RL04/RL06 | P1 | Proposed; ADR-0004/0006 Proposed, lab NOT RUN |
| PRD-013 | Provide unified administration, configuration and update management, including signed/offline update paths and rollback. | FSA §2.8, §5, §11; ADR-0006 | P1 | Proposed; Core has config/workflow stubs, update media design paper-only |
| PRD-014 | Support automated containment/response workflows with auditable authorization and rollback. | FSA §2.9, §5; ADR-0004 | P1 | Proposed; no live response path |
| PRD-015 | Retain internal security events/audit with a 365-day target (90 days searchable + archival, configurable), subject to legal-basis review. | User decision 2026-12-15; FSA §6.1/§6.2 | P1 | Accepted (recorded user decision 2026-12-15); legal basis/retention enforcement open |
| PRD-016 | Keep future managed-SOC/multi-customer operation as long-term direction; do not assume tenant isolation from a tenant ID alone; current appliance operation is single-customer unless confirmed otherwise. | FSA §11; RULES DOM-7; ADR-0009 | P2 | Proposed (future); RL08/ADR-0009 Proposed |
| PRD-017 | Apply evidence-based engineering: requirements → decision → implementation → verification; 13-field ADRs; SBOM/licence review; tests with recorded preconditions/environment/procedure/expected/actual/evidence/pass-fail; no completion claim without real evidence. | FSA §9, §10; Guidelines §2, §22; RULES DOM-4/DOM-8 | P0 | Implemented in framework; per-task evidence still required |
| PRD-018 | Support local operator authentication with optional Entra ID/Google Workspace SSO; offline local auth/core functions must work without internet; never trust client-supplied roles. | ADR-0005 Proposed; user decisions 2026-12-15 | P1 | Proposed; live auth gated on ADR-0005 acceptance |
| PRD-019 | Keep original Aegis code proprietary while respecting integrated OSS licences; maintain an SBOM and review redistribution/commercial-use obligations. | FSA §7.5; user decision 2026-12-15; RULES S7 | P1 | Accepted (Guidelines §27 intended direction; recorded user decision); LICENSE/holder and dependency review open |

## 4. Product modules and current delivery status

| Module | Responsibility (FSA §5) | Current state |
| --- | --- | --- |
| Aegis Core | Coordinates security services and internal communication | **Go control-plane skeleton implemented** (M0–M4: normalization, correlation/promotion, policy/TI/enrolment/session/incident/report/tenant/scan/audit services, SQLite stores, fixture adapters). No data plane/vendor-live integration. |
| Aegis Network Intelligence | Internal network visibility and protocol analysis | Not built; candidate Zeek placement/adapters paper-only. |
| Aegis Threat Defense | Network inspection, IDS/IPS, prevention | Not built; ADR-0002 L2+AF_PACKET is an evaluation baseline only. |
| Aegis Threat Intelligence | IP/domain/URL/indicator reputation | Core cache/staleness contracts and fixture adapter only; providers/licences open. |
| Aegis Exposure Intelligence | External attack-surface discovery/exposure assessment | Core scan-job contract/stub only; no live scanning/RoE. |
| Aegis Security Operations | SIEM, correlation, alerting, investigation | Core correlation/promotion/report stubs; no live SIEM/UI. |
| Aegis Response | Containment and automated response | No live response path; authorization/audit design only. |
| Aegis Management | Unified administration, configuration, updates | Config/workflow/health stubs; no UI/installer/update channel. |

## 5. Deployment and operational context

- **Initial concept:** physical inline appliance; exact hardware, NICs, L2-vs-L3 mode, bypass,
  HA and fail-mode are Unknown-TODO pending RL02/RL03 + RL07 lab (ADR-0002/0003).
- **Environment:** Linux direction only; distro/arch/signing custody at RL06. Containerisation
  and service orchestration are not decided.
- **Connectivity:** traffic symmetry, VLANs, MTU, addressing and firewall integration must be
  validated in the target topology; no compatibility claim yet.
- **Operations:** operator/SOC workflows, retention enforcement, backup/restore and update
  rollback require lab/pilot evidence. Internal logging must survive silent discard (DOM-1/DOM-2).
- **Security:** no default fail-mode, no shared/default credentials, no TLS interception/MITM
  proposed; encrypted-traffic handling limited to metadata/endpoint/authorized selective
  inspection until decided (DOM-6).

## 6. Success measures and acceptance

Numeric thresholds are **not set here**; they must be frozen in the RL07 threshold register
before on-hardware runs. Candidate measures (source: FSA §8/§9, RL07):

- Inline forwarding/inspection works on the named target hardware/topology without
  unauthorised traffic reaching the protected network (V1/V2/V4/V7).
- Silent-discard tests show no deliberate RST/ICMP and no delivery for tested rules, with
  internal events/metadata retained (DOM-1/DOM-2).
- Detection accuracy/FP/FN measured on a controlled corpus; regression tests exist.
- Failure modes behave per configured policy; recovery and audit gaps are visible.
- Install workflow completes on target hardware with signed media and health verification.
- Every requirement traces to a decision, task and verification record; no Critical/High
  unaccepted risk remains for the release scope.

## 7. Scope boundaries / non-goals (current baseline)

- Not a firewall replacement; existing perimeter firewall remains.
- No claim of undetectability or full payload inspection of encrypted traffic.
- No locked component, database, broker, hardware, OS, HA, topology, provider or threshold.
- Managed SOC/multi-customer **operation** is future scope (RL08); only design capability is
  reserved.
- No certification/compliance claim from using NIST/OWASP/ISO/IEEE references.
- No product code beyond the approved foundation/ADR gates; no invented dates.

## 8. Unresolved decisions and assumptions

See `guidelines-readiness.md` §3 for the full list. Highest-impact open items: hardware/NIC/
envelope, L2-vs-L3 and forwarding mechanism, fail-mode/HA, component selection/versions,
data-store acceptance/sizing, auth/identity details, encryption/key custody, retention legal
basis, TI providers, deployment topology, performance thresholds, licensing/holder, and
initial single-tenant confirmation.

## 9. Approval and traceability

- **Status:** Draft / Proposed. Approved by: TBD. Date: TBD.
- **Traceability:** `requirements-traceability-matrix.md` maps requirements to decisions,
  tasks, verification and evidence status.
- **Change control:** update this PRD + RTM + CHANGELOG; significant scope/decision changes
  require an ADR and user approval (RULES R4/DOM-9).
