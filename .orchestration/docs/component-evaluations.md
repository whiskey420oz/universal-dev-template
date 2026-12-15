# Component Evaluations — Phase-4 Wiring Gates (Paper Plan)

```text
PURPOSE: Evaluation procedures per FSA §4 candidate (compat / performance /
  security / maintenance) gating any real wiring. Paper only — no component
  evaluated/run yet; every threshold [U-FROZEN], legal gates separate.
  Licences: see licence-register.md (SPDX verified 2026-12-15).
READ WHEN: Selecting/pinning any candidate; planning RL06/RL07 lab sessions.
```

Common rules: pin exact version/tag + re-fetch LICENSE/NOTICE into SBOM;
thresholds frozen before runs (post-result change = deviation + re-run);
evidence = user lab logs + SHA-256 manifest, raw logs out of git; synthetic
fixture passes (Phase-3) never count as component evaluation (DOM-4).

## Wazuh (manager/agent/indexer/dashboard — evaluate per surface)

- **Compatibility:** co-located vs external variants both benched (datapath tax
  vs B4/B5 envelope; failure domain = PIPE-degraded distinct, DOM-3 decides);
  agent OS list from pinned artefacts (endpoint OS inventory [U]); enrolment
  reachability LAN-only/offline install from signed media, egress-denied test;
  arch artefact missing for target = BLOCKED for co-location. Manager↔agent↔
  indexer↔dashboard skew matrix tested as one pinned set.
- **Performance:** sustained/burst eps acceptance + adapter lag, index latency,
  query latency at 90-day volume, retention cost vs formula — all bars
  [U-FROZEN THR-EPS/IDX-LAT/QRY-LAT/STOR]; overload/backpressure per Accepted
  ADR-0004 policy (still Proposed → overload tests Blocked until accepted).
- **Security:** Core-mediated access only (operators never hold component
  accounts; revocation propagates ≤[U-FROZEN]); shipped-defaults checklist:
  enrolment secret required, manager TLS/CA verification, unique per-agent
  creds, **no default/shared credentials anywhere**, scoped enrolment window,
  debug/payload capture off. Any failure = BLOCKED (LT-2/LT-3).
- **Maintenance:** collect release cadence/support horizon/patch latency for
  pinned line at pin time; lab minor-upgrade + rollback (LT-4); SBOM per
  artefact incl. indexer/dashboard embedded notices.
- **LEGAL:** GPL-2.0-only stable (main adds AGPL engine — avoid unless pinned
  deliberately) + Wazuh derivative-interpretation flag → counsel ADR before bundling.

## OpenSearch (core/Dashboards/Security/Security-Analytics — per plugin)

- **Compatibility:** core behind EventRepository port; REST/index/query API
  stability at pin; index lifecycle (rollover/retention/snapshot) undecided —
  evaluation must produce the retention/index-lifecycle proposal (365d target:
  90d searchable + archival). Dashboards/Security only via Core-mediated access.
- **Split-brain decision owned here:** Wazuh-indexer vs standalone OpenSearch as
  store — exactly one SoR (A8); Security plugin's own user store must be
  machine-only/disabled or component BLOCKED. Security-Analytics only if it
  beats Core COR-1…4 deterministic correlation on labelled data (L7 linkage).
- **Performance/security/maintenance:** same THR register + defaults checklist
  (separate least-privilege creds, encrypted transport, no default admin);
  NOTICE reproduction incl. bundled MIT/BSD embeds; patent-litigation termination noted.

## Suricata (GPL-2.0-only — legal gate first)

- **Compatibility:** AF_PACKET baseline per ADR-0002 (peer pair, equal MTU,
  offloads off unless proven, flow-consistent threading, drop counters exposed);
  NFQUEUE only if L3 trigger fires; DPDK only if kernel path misses frozen
  envelope (then Zeek mirror-copy redesign is mandatory). Symmetry precondition
  recorded — asymmetry degrades to documented unresolved, placement redesign.
- **Performance/detection:** B1–B5 vs THR register; V6 per-rule FP/FN on labelled
  corpus (plaintext scope, DOM-6); parser robustness: malformed/evasion/fragment/
  asymmetry corpora + offline fuzzing of pinned version; V6≠L7 rates separate.
- **Security:** exposed parser CVE history + upstream patch latency collected at
  pin; privilege minimization evidence (capabilities after setup, dedicated user,
  seccomp/systemd sandbox — “root because docs say so” = recorded risk);
  ruleset supply chain staged→validate→review→deploy→verify→rollback,
  provenance/staleness, keep-last-good [U-DECISION]; ET-class feed licence must
  be fetched per source (never inferred from GPL code licence).
- **LEGAL GATE:** OISF guidance — proprietary-linked redistribution is not
  GPL-compliant; separate-process vs linked model + possible OISF licence is a
  counsel/upstream decision recorded as ADR **before wiring**. Docs CC-BY-NC-4.0
  if bundled. Patch cadence is highest-severity maintenance input (inline verdict owner).

## Zeek (BSD-3 core — inventory gate)

- **Compatibility:** tap placement per mode (kernel tap AF_PACKET/NFQUEUE;
  mirror copy mandatory under DPDK, cost benched); community_id↔conn key verified
  on real logs (seed/config TBD-verify); plugin packages each own COPYING.
- **Performance/robustness:** tap loss metered (DOM-2), on/off A/B delta (B4),
  log completeness count-for-count, malformed-analyzer corpus (crash must not
  affect datapath — passive), state-growth soak.
- **Security:** scripts/plugins are code with sensor privilege — only inventoried,
  licence-cleared, pinned packages; stock set default, additions ADR-justified.
- **SBOM gate:** COPYING-3rdparty audit per shipped version (MPL-2 file,
  LGPL-permission Multifast, advertising clauses, Apache parts) + notices bundle.

## MISP (AGPL — legal gate; sync semantics TBD-verify)

- **Sync evaluation:** fetchSince cursor/tombstone semantics empirically:
  incremental overlap/redelivery/restart idempotence; deletion semantics
  (explicit revoke vs validUntil shortening vs silent absence = finding);
  revoked-after-proposal blocks deploy; disconnect → stale-flagged cache +
  degraded health, inspection continues. Stub gaps to close: no fetchSince port
  in code, Indicator lacks licenceClass field (schema vs register decision).
- **Feed vetting (per feed → RL05 register):** SPDX text hash, commercial/
  redistribution/derivative rights, attribution/retention, cross-tenant sharing
  permission (gates `global` classification; default-private), update frequency/
  reliability evidence, revocation mechanism, SBOM entry, sign-off+reverify date.
- **Poisoning tests:** false-positive-drop bait + camouflage bait must stop at
  staging (never feed-to-verdict, incl. via global fallback); MITM/tamper rejected;
  conflicting feeds deterministic + auditable; no customer values egress upstream.
- **LEGAL GATE:** AGPL bundling model (unmodified separate-process vs modified/
  linked; §6 conveying, §13 network, §5 aggregate boundary) — counsel ADR before
  shipping bundling; lab evaluation alone does not clear it. Data JSON (CC0/BSD-2)
  vs code (AGPL) split inventoried per shipped file.

## Amass / Nuclei / Naabu (active scanners — RoE gates)

- **Authorization first:** lab-only until written RoE (scope, window, abort
  authority, data handling); per-tenant target allow-list server-side (operator
  permission ≠ target-owner consent); rate/concurrency caps [U-FROZEN];
  passive/active/intrusive tiers (Nuclei templates & Naabu probes = active).
  Stub gaps: no allow-list/RoE/rate fields in ScanRunnerPort; stub reads ungated —
  real wiring must gate reads and extend contract by ADR (scope/rate/template-set/RoE-id).
- **Egress path decision owed:** mgmt-NIC egress (responses uninspected) vs
  datapath hairpin (self-detection/false negatives) — record [U-FROZEN] placement
  ADR with 3-point captures; internal vs external scan are different topologies.
- **Content supply chain:** pin template/dataset releases + hashes (Nuclei templates
  MIT incl. helpers audit; cdncheck MIT pinned; Amass datasource terms per source);
  signed/staged content updates with rollback; malicious-template review sampling.
- **Naabu NPSL hard gate:** verify pinned binary contents + installer network
  capture prove **zero** Nmap probe data embedded/downloaded; `-sV`/`-uP`-class
  modes disabled or customer-local-Nmap-only [U-LEGAL decision]; any NPSL artefact
  = hard FAIL, no technical pass waives it. Port-only output adequacy vs FSA
  responsibility assessed under [U-FROZEN] expectations.
- **Output contract:** structured findings → NormalizedEvent mapping is a new ADR
  decision (summary string cannot carry findings); failures/quarantine semantics
  per RL04; provenance (tool version, content hash, allow-list version, RoE id).

## Wiring gates (all must hold per component; columns clear independently)

1. **Legal:** licence row cleared (register Gate 3 ADR for GPL/AGPL bundling;
   NPSL exclusion verified; feed/content licences fetched).
2. **Technical:** lab PASS vs frozen thresholds on named version/HW, defaults
   checklist clean, upgrade/rollback proven, SBOM generated, no unwaived
   Critical/High.
3. **Operational:** ADR-0005 Accepted for live auth paths; overload policy
   Accepted before pipeline wiring; RoE signed for active scanners; store/SoR
   ADR (Wazuh-indexer vs OpenSearch) recorded.

Until then every candidate stays fixture-only (Phase-3 synthetic adapters),
exactly as today. Thresholds/HW/lab inputs remain user-owned (RL03 worksheet,
RL07 Stage 1 freeze).
