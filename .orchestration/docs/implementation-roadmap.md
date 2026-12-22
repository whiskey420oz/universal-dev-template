# Implementation Roadmap — FreshStart Aegis

```text
PURPOSE: Consolidated implementation/research roadmap and dependency map (Guidelines v1.0 §24 item 13).
STATUS:  Draft / Proposed — requires user approval; no dates are invented.
SOURCE:  docs/FSA-RD-001.md §12; Guidelines v1.0 §3/§24/§28; ADRs 0001–0012; TODO.md; RL packets.
NOTE:    Hardware/lab windows, staffing and external dependencies come from the user. Dates and
         numeric thresholds are deliberately absent until supplied/frozen (DOM-9).
```

## 1. Current position

- **RL01** product baseline: FSA-RD-001 v1.0 + Guidelines v1.0 adopted.
- **Core control plane:** Go M0–M4 landed (ADR-0012 Accepted paper decision); 325/325 Java
  baseline behaviours mapped; local gates + remote PR CI (including `go test -race`) passed.
  This proves control-plane contracts/unit behaviour only — **no datapath, vendor-live,
  hardware, performance or lab validation**.
- **RL02/RL03/RL04/RL05/RL06/RL07/RL08:** paper packets/ADRs exist; all hardware/lab tests
  **NOT RUN**. ADR-0002 is an evaluation baseline only; ADR-0003/0004/0005/0006/0007/0009/0010/
  0011 remain Proposed unless noted.
- **Foundation baseline:** PRD/SRS/threat-model/RTM/roadmap drafts now exist (Task 50); user
  approval is still required before treating them as the approved baseline.

## 2. Stage sequence and gates

```text
Stage 0  Foundation baseline (Guidelines §24)
           PRD + SRS + architecture snapshot + network baseline + technology evaluation
           + HW requirements + threat model + risk register + ADR register + RTM
           + lab plan + repo structure + roadmap
           GATE 0: user approval of the foundation baseline (Task 50)

Stage 1  Inline architecture (RL02)
           L2-vs-L3, forwarding/inspection mechanism, Suricata mode, failure semantics
           GATE 1: ADR accepted as paper decision; lab plan ready (ADR-0002 baseline)

Stage 2  Hardware and reliability (RL03)
           HW/NIC/OS inventory, envelope, bypass/watchdog/HA, thermal
           GATE 2: user HW inputs + ADR-0003 acceptance; thresholds frozen for lab

Stage 3  Security intelligence (RL04)
           event schema/correlation, Wazuh/Zeek/OpenSearch/MISP placement, overload policy
           GATE 3: ADR-0004 acceptance incl. overload/backpressure policy

Stage 4  Product security (RL05)
           authN/Z, identity SoR, encryption/key custody, secure updates, tenancy design input
           GATE 4: ADR-0005 acceptance with user/legal inputs; boundary threat models accepted

Stage 5  Installation/deployment (RL06)
           provisioning, first boot, config, discovery, endpoint deployment, update media
           GATE 5: ADR-0006 acceptance; install workflow verified on target HW

Stage 6  Laboratory validation/performance (RL07)
           forwarding, detection accuracy, FP/FN, loss/latency/throughput, failure injection,
           recovery, regression, thermal/soak
           GATE 6: frozen thresholds + user lab logs + RL07 report; release-scope acceptance

Stage 7  Managed SOC / multi-tenancy (RL08)
           pilot, tenant isolation, analyst roles/workflows, response authorization, reporting
           GATE 7: ADR-0009 acceptance + pilot evidence (future scope; DOM-7)

Release  Phase 6 checklist
           tested restore, signed artefacts/SBOM, monitoring, rollback, user authorization
```

## 3. Dependency map

```text
Foundation baseline (Task 50)
  ├─► RL02 architecture ───────────────► RL07 datapath/lab
  │       └─► RL03 hardware/reliability ─┘
  ├─► RL04 security intelligence ──────► RL07 event/detection tests
  ├─► RL05 product security ───────────► RL06 live identity/update/install
  │       └─► RL08 tenant/SOC (future)
  ├─► RL06 installation ───────────────► RL07 on-HW install tests
  └─► Core control-plane slices (ADR-0012)
          M0–M4 done; further work needs its own ADR/slice and cannot claim datapath/lab value

Cross-cutting gates: requirements/ADR traceability (RTM), threat model + FMEA (S6),
licence/SBOM review (S7), evidence record (DOM-4/DOM-8), CI/race/vuln gates.
```

## 4. Workstreams and entry criteria

| Workstream | Entry criteria | Exit criteria | Current status |
| --- | --- | --- | --- |
| Foundation baseline | Sources confirmed; no invented decisions | User approves PRD/SRS/threat model/RTM/roadmap | Drafts created; approval pending |
| Core control plane | Accepted ADR for structural change; task card/RTM row | Tests + gates + evidence; no lab claim | M0–M4 done; post-M4 items need ADRs |
| Datapath/RL02 | Foundation approval; ADR-0002 baseline; lab plan | Accepted mechanism + lab evidence | Paper only |
| Hardware/RL03 | User HW/NIC/OS/envelope inputs | ADR-0003 accepted; thresholds frozen | Blocked on user |
| Security intelligence/RL04 | Event schema/overload policy decisions | ADR-0004 accepted; integration evidence | Paper only |
| Product security/RL05 | User/legal inputs; boundary models | ADR-0005 accepted; ST/LT evidence | Paper/stubs only |
| Installation/RL06 | ADR-0005 acceptance; target HW/media | ADR-0006 accepted; install logs | Paper/stubs only |
| Lab validation/RL07 | Frozen thresholds; target HW; RoE | RL07 report; release-scope verdicts | NOT RUN |
| Managed SOC/RL08 | Business/pilot decision; tenancy design | ADR-0009 accepted; pilot evidence | Future |
| Release | All gates for scope; restore/rollback tested | User authorises release; SBOM/licence clean | Not started |

## 5. Release and evidence rules

- A stage is not “done” because documents exist; it needs the evidence defined in its ADR and
  RL07 plan (`DOM-4`). Hardware/lab evidence comes from user-run logs; synthetic fixtures are
  never lab validation.
- Every requirement links to a decision, task and verification in
  `requirements-traceability-matrix.md`; every claim carries a DOM-8 status.
- Failures reopen the linked ADR/plan (RL07 reopen rules); do not edit accepted history.
- No dates, staffing commitments, hardware SKUs, thresholds or provider selections are assumed
  in this roadmap. Add them only when the user supplies/approves them.
