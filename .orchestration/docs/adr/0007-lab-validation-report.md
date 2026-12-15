# ADR-0007: Laboratory validation report (RL07) — plan shell, all NOT RUN

<!-- All ten FSA-RD-001 §10 fields explicit. This ADR is the report shell:
     claims become validated ONLY as RL07 evidence lands per claim (§9 table).
     Master plan: docs/lab-validation-plan-rl07.md -->

- **Decision ID:** ADR-0007
- **Status:** Proposed (plan Accepted-able as procedure; zero claims validated)
- **Date:** 2026-12-15
- **Deciders:** QA (owner) + ARCHITECT/REVIEWER review; user executes lab, approves report

## 1. Decision ID

ADR-0007 — RL07 laboratory validation report (links ADR-0002…0006, tasks T2–T7).

## 2. Problem being solved

Retire FSA §8 challenges #1–12 (inline architecture, forwarding/latency/loss,
hardware, failure handling, endpoint mgmt, correlation, encrypted traffic,
threat intel, licensing/SBOM, tenant isolation, installation, detection
accuracy) with reproducible procedures and recorded evidence (§9.6/§10) —
69 test IDs defined across RL02–RL06 packets, never yet executed.

## 3. Available alternatives

Per-claim disposition (PASS / FAIL / DEVIATION / NOT RUN / N-A-with-reason) —
alternatives for failures: fix+rerun, mode/class change (superseding ADR),
claim downgrade (e.g. prevent→detect-only), or written risk acceptance
(Security Administrator/SOC Lead, justification+expiry+audit, RL05 decision).

## 4. Selected approach

Execute the consolidated Stage 0–10 / gate G0–G9 matrix in
`docs/lab-validation-plan-rl07.md`: freeze thresholds before first run →
install → forwarding → silent-drop+visibility → perf → detection/TI →
enrolment → security → failure injection → recovery/regression, with alias
groups executed once and verdicted per claim. Minimal first session
(V4/V1→V2→V3) falsifies the load-bearing baseline before envelope spending.

## 5. Technical justification

Dependency order mirrors claim dependencies (no perf claims on a non-
forwarding path; no prevention claim without V2+V3 jointly; overload tests
blocked until ADR-0004 policy Accepted). Evidence integrity (hash manifest,
clock proof, pre/post config hashes) makes verdicts auditable; per-claim
verdicts prevent blanket "validated" overreach (DOM-4, R5).

## 6. Applicable standards

FSA §7 guidance only (no certification): RFC 2544/9411 (V5/B1), RFC 2889
(assigned to B2 pps/LAN ramp), IEEE 802.1Q (V7), RFC 826 (V1 ARP),
NIST 800-115 (LT-6 assessment method under user RoE).

## 7. Risks and limitations

All thresholds/HW/lab inputs unfrozen (packet §4) — every verdict currently
NOT RUN/Blocked. Known trace gaps carried openly: #1 comparative L2-vs-L3
verdict only if a reopen trigger fires; #7 encrypted traffic has no positive
inspection test by design (DOM-6); #10 tenant isolation has **no test ID**
(RL08 scope); #4 HA + watchdog-self-watch open; RFC 2889 assigned B2.
Scope limit of any pass: named HW/firmware/ruleset/policy/topology only.

## 8. Verification procedure

Master matrix in packet §2 (Stages 0–10, alias groups A–I, COR-1…4 rules
disambiguated from TEST-C1…C8). Phase-3 stub families (C/ST/P3) prove
contracts only. On-HW families: HW-01…10, V1–V9, B1–B5, R1–R7, L1–L7,
LT-1…8. Evidence per run: manifest §5 of packet (hashes, clock proof —
skew over budget voids timing/correlation claims).

## 9. Test results

**All NOT RUN / Blocked.** Per-claim table (claim → tests → verdict) lives in
packet §2; currently every row = NOT RUN (no HW/lab/stack/thresholds).
Doc-level checks only: `validate.py` exit 0 (run per commit).

## 10. Approval status

**Proposed.** Plan acceptance (paper) by user; per-claim "validated" requires
evidence + QA R5 sign-off + user approval. Failures reopen owning tasks via
superseding ADRs (packet §7). Live-auth tests gated on ADR-0005 Accepted.
