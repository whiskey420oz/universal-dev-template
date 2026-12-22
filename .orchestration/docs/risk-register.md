# Risk Register — FreshStart Aegis

```text
PURPOSE: Live register of project, technical, security, reliability and licensing risks (Guidelines v1.0 s24 item 8).
READ WHEN: Planning, architecture decisions, release review, or when an acceptance input changes.
SOURCE: Seeded 2026-12-22 from FSA-RD-001, Guidelines v1.0, ADR-0002..0012, TODO.md and RL packets.
NOTE:   This is a seed, not a completed risk assessment. Owners/dates marked TBD require user assignment;
        never invent risk-acceptance authority or numeric scores without agreement.
```

| ID | Risk | Source | Impact if realised | Mitigation / next action | Status |
| --- | --- | --- | --- | --- | --- |
| R-01 | Inline forwarding / packet path unproven (L2+AF_PACKET only an evaluation baseline; no lab prototype) | ADR-0002; RL02; RL07 NOT RUN | Core inline value proposition unvalidated; potential redesign | Lab prototype + RL07 V/R tests with user HW/logs; keep "unvalidated" label | Open — blocked on HW/lab |
| R-02 | Hardware class, NICs and performance envelope not selected/frozen | ADR-0003 Proposed; TODO Task 3 | Cannot size software, freeze thresholds, or make throughput claims | User supplies HW/NIC inventory, link speeds, envelope, lab window; then ADR-0003 acceptance | Open — blocked on user |
| R-03 | Fail-open/fail-closed default undecided | DOM-3; ADR-0003; TODO Task 2/3 | Risk of wrong availability/security trade-off or hidden default | RL03 decision + ADR + lab evidence; no default hardcoded | Open — decision required |
| R-04 | Event-pipeline overload/backpressure policy undefined | ADR-0004 Proposed; TODO Task 2 | Silent event loss or unbounded growth under load (D1/D2/A7) | Accept overload policy in ADR-0004 before implementation; add overload tests | Open — ADR required |
| R-05 | Identity/auth model not accepted (ADR-0005 Proposed); live auth gated | ADR-0005; TODO Task 5; RL05 | Wrong auth/tenancy assumptions; security review block | Keep stub identity; gather remaining user/legal inputs; accept baseline threat model (`system-threat-model.md` drafted, not accepted) | Open — blocked on user/legal |
| R-06 | Encryption at rest not implemented; SQLite/WAL plaintext | ADR-0011 s11; S8 | Data exposure if storage/media compromised | Interim OS/disk encryption position; write encryption/key-management ADR as acceptance input | Open — acceptance input |
| R-07 | Per-tenant keying deferred; tenant isolation only at service layer | ADR-0011 s11; ADR-0010 Proposed | Cross-tenant exposure in central/shared store | Tenant-scoped port tests stay; redesign with ADR-0010 central-locus decision | Open — deferred |
| R-08 | Action + audit writes not atomic across stores | ADR-0011 s11; D3 | Action recorded without matching audit entry on crash | Document residual; design unit-of-work before multi-store production claim | Open — acceptance input |
| R-09 | Offline durability drills NOT RUN (kill-9, power-loss, backup/restore, migration drill) | ADR-0011 s11; RL07; D4/D6 | Data loss/corruption recovery unproven despite unit/restart tests | Execute drills on target HW with user logs; record manifest/hashes | Open — NOT RUN |
| R-10 | Licensing obligations unresolved (modernc sqlite closure `S7`, MIT template vs proprietary intent, holder TBD) | Guidelines s2.4/s27; licence-register; TODO Task 21; RL05 | Distribution/commercial-use blocker; legal exposure | Complete dependency licence review; set holder/LICENSE; counsel review for flagged components | Open — user/counsel |
| R-11 | Candidate components unevaluated/unwired (Wazuh, OpenSearch, Suricata, Zeek, MISP, Amass, Nuclei, Naabu) | DOM-5; component-evaluations | Integration/performance/licence surprises late | Per-component evaluation plan; pin versions; synthetic fixtures never count as evaluation | Open — paper plan only |
| R-12 | Supply-chain/vulnerability drift; local race gate not run (remote CI now observed) | S7; M0–M4 evidence | Undetected dependency/runtime defect or race condition | Pinned toolchain, govulncheck, SBOM, CI workflow; remote PR CI passed 2026-12-22 (run 50957317345) and main push CI passed (run 50957642909); keep verifying each commit | Mitigated in CI — local race unavailable (no gcc); monitor new commits |
| R-13 | Engineering-foundation documents incomplete/unapproved (PRD/SRS/threat model/roadmap drafts exist; RTM partial; user approval pending) | Guidelines s24; this readiness audit | Scope ambiguity, untraceable requirements, approval gate not met | Task 50: user review/approval of `prd.md`, `srs.md`, `system-threat-model.md`, `implementation-roadmap.md`; complete RTM rows; approve baseline | Open — drafts created, approval pending |
| R-14 | Encrypted-traffic handling unresolved | DOM-6; FSA s8 #7; RL05 | Overclaiming inspection coverage or missing metadata/telemetry design | Keep honesty rule; document authorized metadata/endpoint/selective-inspection options | Open — research input |
| R-15 | Scope creep from reference-stack suggestions (ClickHouse, NATS JetStream, OCSF, TypeScript web UI, OpenTelemetry, Docker) | Guidelines s13/s26; ADR-0012 | Premature complexity/dependency/licence load | Each addition needs demonstrated requirement + own ADR/evaluation; ARCHITECTURE gate | Controlled — gate in place |
| R-16 | Agent/LLM drift: stale docs, invented decisions, doc-only "done" claims | Guidelines s2.5/s4; DOM-4/DOM-8; this readiness audit | Wrong implementation or false validation claims | Evidence-status rule DOM-8, 13-field ADR template, skill procedures, validator checks, RTM/evidence templates | Mitigated in framework — review each PR |

## Review triggers

- Any new Accepted/Superseded ADR, component selection, security boundary or release candidate.
- Any user input on hardware, thresholds, auth, licensing, retention or lab availability.
- Any failed lab test or production-like incident (reopen linked ADR/plan per RL07).
