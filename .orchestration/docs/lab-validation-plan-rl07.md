# Laboratory Validation Plan — RL07 Master Matrix (all NOT RUN)

```text
PURPOSE: Single execution plan consolidating 69 test IDs from RL02-RL06 packets:
  V1-V9, B1-B5, R1-R7, TEST-C1-C8, L1-L7, ST-1..6, LT-1..8, P3-SM-01..08, HW-01..10.
  NOTHING validated until user lab logs land per claim (DOM-4). Naming fix:
  RL04 correlation RULES renumbered COR-1..4 here (source docs unchanged);
  RL04 contract TESTS keep C1..C8.
READ WHEN: Freezing thresholds (Stage 1); executing any lab session; reviewing evidence.
```

## 1. Alias groups (one run, separate verdicts — never double-execute)

| Group | IDs | Rule |
| --- | --- | --- |
| A | V5 = B1–B5 | One bench campaign; V5 umbrella verdict from 5 sub-measures |
| B | V8 = R1–R6 · V9 = R7 + HW-10 + V1/V4/V6 subset | Failure/recovery decomposition |
| C | V3 = L1 (+C8 stub precursor) | Same event path; C8 proves exactly-once at stub level first |
| D | L6 = HW-08 = LT-2 | One real enrolment run, three verdicts (works / install-evidence / no-defaults) |
| E | C7 = ST-6 = P3-SM-05 · P3-SM-08 ≈ ST-1 | Stub enrolment/auth suites shared across packets |
| F | V6 ≠ L7 | Same labelled corpus; sensor rates vs correlation rates reported separately, never merged |
| G | ST-4 ≈ P3 canary ≠ LT-8 | Same redaction check, stub vs lab environments |
| H | HW-04/HW-05 | Preconditions (config + A9 timeline), not traffic proof |
| I | HW-09 ≠ R1/R7 | HW-09 = mid-install drills; R1/R7 = at-load bench contexts — keep both, label context |

## 2. Stage sequence + gates (G0 freeze is entry to all on-HW work)

| Stage | IDs (in order) | Exit gate |
| --- | --- | --- |
| 0 Stub (stack-gated) | TEST-C1–C8, ST-1…6, P3-SM-01…08 + config/health/media matrices | Contract evidence only — never forwarding/perf proof |
| 1 Freeze & naming | Threshold register (§4) signed+hashed; DUT naming; worksheet answered; generator calibrated; evidence-storage agreed (incl. pcap rule) | **G0 FREEZE** — no on-HW run before |
| 2 Install | HW-01 media → 02 timings (THR-BOOT; unfrozen = “no verdict—TBD”) → 03 breakglass audit → 04 interface/MTU/offload/VLAN → 05 A9 timeline → 06 policy verify-loaded | **G1 TEST-READY** (`POLICY_LOADED_VERIFIED`; if NO_PREVENTION_POLICY, V2/V3/V6-prevention Blocked) |
| 3 Forwarding | V1 (3 capture points) → V4 benign; V7 smoke if access | **G2 FORWARD** — fail ⇒ STOP all perf/detection/security claims |
| 4 Drop+visibility | V2 sender-side → V3/L1 count-match+ack | **G3 DROP** — V2 pass/V3 fail = verdict works, evidence broken (DOM-2 fail; prevention blocked) |
| 5 Performance | V7 full if trunk → B1 zero-loss → B2 pps/conn (incl. RFC 2889 ramp) → B3 latency/loss → B4 CPU/mem/thermal → B5 soak (separate session) = V5 | **G4 PERF** vs pre-frozen THR only; fail reopens T3 sizing |
| 6 Detection/TI | V6 corpus + L7 correlation (same corpus) → L2 skew → L3 asset % → L4 feed expiry | **G5 DETECT** per-rule + correlation rates separately; encrypted = unresolved (DOM-6) |
| 7 Enrolment | HW-07 discovery → L6/HW-08/LT-2 (Group D) | **G6 ENROL** — only now S11 GO_LIVE_INSPECTING claimable (while G2–G5 hold) |
| 8 Security | LT-1 AuthN/Z → LT-3 TLS → LT-4 signed-update matrix → LT-5 SBOM/vuln → LT-8 leak; LT-6 only under signed RoE | **G7 SEC** — no unaccepted Critical/High; Critical ⇒ STOP + reopen |
| 9 Failure | V8/R1 power-at-load → R2 kill+hang → R3 link → R4 bypass cycles → R5 watchdog → R6 storage-full (**Blocked until overload ADR Accepted**) → HW-09 drills | **G8 FAIL** actual=DOM-3 intent per type, timings ≤THR-*; no-bypass fail-open sub-claim = Fail/N-A-reason, never overall Pass |
| 10 Recovery | V9/R7 → HW-10 persistence → LT-7 restore → V1/V4/V6 regression subset | **G9 RECOVERY** zero event-record loss; then §10 roll-up + QA R5 — first point “validated” permitted, per claim only |

Minimal first session (before full freeze spend): header-only admissibility →
V4+V1 benign (3 points) → V2 matched (timeout-only, zero delivery) →
V3 (1 prevented event/flow, acked) → V4 repeat. Any stop = baseline falsified
on named unit; record + stop. Validates nothing beyond named unit/ruleset.

## 3. Claim → tests → scope limit (summary)

L2+AF_PACKET baseline → V1/V4/V7/HW-04 (+V5 for perf part); scope: named
HW/NIC/MTU/VLAN/symmetry/ruleset only, no L3-superiority claim. DOM-1 → V2
(+V4 control, V6 subset); tested rules only, mid-flow enforcement open.
DOM-2 → V3/L1/TEST-C1–C4,C8 + L5 overload; kernel-invisible drops need NIC
counters reconciled. DOM-3 mechanism → V8/R1–R5/V9; no default validated,
power-loss physics per fitted HW only. HW sizing → B/R vs register; named
unit/ruleset/frame-mix/ambient only. Schema/correlation/TI/enrolment →
TEST-C/L under ADR-0004; vendor mappings TBD-verify, analyst promotion RL08.
Hybrid auth → ST (stub) + LT-1/2/3/7/8 + HW-03; tested IdP/bundles/values
only, ADR-0005 Accepted prerequisite. Install workflow → P3 (stub) +
HW-01…10; named media/HW/policy only, SZTP not validated.

## 4. Threshold-freeze protocol

One register, one SHA-256, frozen before first on-HW run; post-result change
= deviation + full rerun of affected stages (never edit in place).
Row fields: `THR-ID · metric+unit · value · statistic · N-REPEAT/CYCLES ·
conditions (frame mix/load/ruleset hash/%enc) · linked tests · owner ·
freeze date · register version+hash`. Header sign-off: owner name (TBD),
signature, date, DUT serials — freeze timestamp must precede run timestamps.
Rows: RL03 THR-TPUT/PPS/LAT/LOSS/CONN/CPU/MEM/THERM/SOAK/BLIND/INTR/
BYPASS-T/WD/BOOT-fwd vs BOOT-insp (distinct)/STOR + H headroom; ADR-0002 hard
bars (V1 100% delivery, V2 zero RST/delivery, V3 1:1) + envelope conditions;
RL04 skew budget, correlation windows/promotion, TI TTLs, FP/FN rates;
RL05 session/idle/lockout/step-up values [U]; RL06 THR-BOOT. Already decided
(not thresholds): retention 365d target, exception authority. Every TBD row
either valued or its linked tests pre-marked **Blocked**.

## 5. Evidence manifest + integrity (per run)

Header: run/test IDs, operator, UTC start/end + monotonic elapsed, stage.
Register: THR version+hash+frozenAt+by. DUT: serials, HW class, NIC/firmware/
driver/offloads, bypass fitted+de-energised declaration, watchdog config.
Software: sensor/ruleset/policy versions+hashes, redacted config hash
(pre+post), schema version. Lab: topology/VLAN/symmetry/mgmt path/fail-mode
setting/ambient. Generator: model+calibration ID/date, traffic/corpus IDs+
hashes+labels. Clock: NTP source, quality, per-host pre/post offset —
skew over frozen budget ⇒ timing/correlation claims **void (suspect)**.
Artefacts: filename/type/SHA-256/location OUTSIDE git/retention/redacted?
Claims: per-ID verdict Pass/Fail/NOT RUN/Blocked + observed/statistic/n/THR.
Deviations: id, affected claims, disposition fixed|risk-accepted(signer,date).
Sign-off: QA R5 + user. Rules: raw logs/pcaps/secrets/payloads never in git
(canary secrets planted per run; any canary in tracked files = Critical,
LT-8); mid-run config drift without deviation voids affected claims;
screenshots of green dashboards are not evidence (process-up ≠ inspecting).

Lab safety/RoE: isolated lab segment only, no production traffic; mgmt path
confirmed alive before power pulls; LT-6 needs written RoE (scope, window,
abort authority, data handling) before start. Abort on: lab-escape traffic,
cross-VLAN leak, forwarding-uninspected claimed green, uncounted event loss,
bypass mismatch, calibration expired, skew over budget, secret in logs.
Abort = deviation record, never Pass. Retest floor after any fix: V1/V4+V6
subset + zero event loss (V9); datapath/rules/driver change reruns its stage
+ all downstream gates.

## 6. Traceability FSA §8 #1–12 (gaps carried openly)

| # | Challenge | Tests | Gap |
| --- | --- | --- | --- |
| 1 Inline arch | V1/V7/HW-04 | Comparative L2-vs-L3 verdict only if trigger fires; symmetry = placement input |
| 2 Forward/inspect | V2/V4/V5/B1–B3 | L5/R6 Blocked until overload ADR Accepted |
| 3 Hardware | B1–B5/HW-01–02 | No SKU/thresholds yet; coefficients are RL07 outputs |
| 4 Failure | V8/V9/R1–R7/HW-09 | No HA test ID (scope undecided); who-watches-watchdog open; no fail default |
| 5 Endpoint mgmt | L6/HW-08/LT-2 (+stubs) | Asset SoR + duplicate-conflict policy undecided; live mech gated ADR-0005 |
| 6 Correlation | L1–L3/L7 (+TEST-C) | community_id seed unverified; asset-% threshold unfrozen |
| 7 Encrypted | V6/L7/C4 (scope only) | No positive encrypted-inspection test by design (DOM-6) |
| 8 Threat intel | L4 (+TEST-C5) | No feed instance/licences yet (→RL05 register) |
| 9 Licensing/SBOM | LT-5 | All candidates UNVERIFIED; LICENSE MIT-template vs proprietary decision; SBOM tool TBD |
| 10 Tenant isolation | **none** | Largest gap: correctly RL08 scope; carried open, never silently passed |
| 11 Installation | P3/HW-01…10 | Signing custody unnamed; factory-reset wipe decision owed; THR-BOOT unfrozen |
| 12 Detection accuracy | V6/L7 | Corpus labelling + FP/FN thresholds unfrozen; prevention = G3+G5 jointly |

## 7. Reopen rules (per failure class → superseding ADR, never edit history)

Forwarding wrong (V1/V4) → T2 (+T3 if NIC/root-cause). RST/ICMP leak or
delivery (V2) → T2 (+T4 if record mis-mapped); DOM-1 narrowed/withdrawn per
named rules. Perf miss (V5/B) → T3 sizing, T2 if DPDK trigger (ADR-0002 §4),
T4 if pipeline bottleneck — no post-hoc threshold edits. FP/FN miss (V6/L7)
→ T2 prevention / T4 correlation; downgrade prevent→detect-only per rule if
warranted. Bypass physics mismatch (V8/R) → T3 primary (candidate disqualified
per failure type), T2 if ownership split defective. Enrolment fail (L6) →
T4 + T6-S9 (+T5 if credential mechanism). Auth fail (LT/ST) → T5/ADR-0005,
blocks T6 live identity; weakest pathway sets ceiling. Each superseding ADR:
falsified assumption, evidence hash, narrowed/withdrawn claim, new approach,
re-test procedure. Sign-off chain: operator(user) → Reviewer → QA R5 →
Architect (ADR) → PM (TODO/gates).

## 8. NOT-RUN register (Task 7 exit state)

V1–V9, B/R, TEST-C, L, ST, LT, P3, HW: **all NOT RUN** — blockers: no HW/
lab/stack (C/ST/P3 stack-gated), no frozen thresholds, ADR-0003…0006 Proposed,
ADR-0005 gating live auth, overload ADR gating L5/R6, evidence-storage/pcap
convention undecided. Runnable now (doc-level only): validate.py, secrets/
claim/placeholder audits, ID-inventory + register-completeness checks.
