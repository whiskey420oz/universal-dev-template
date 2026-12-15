# ADR-0003: Appliance hardware platform and reliability (RL03) — provisional

<!-- All ten FSA-RD-001 §10 fields explicit. Paper/provisional only:
     no HW inventory, thresholds, or lab evidence supplied. NOT RUN (§9).
     Full requirements: docs/hardware-requirements-rl03.md -->

- **Decision ID:** ADR-0003
- **Status:** Proposed (provisional — selection pending user HW inventory + RL07 bench)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT (proposal) + REVIEWER/QA review; user inputs + approval required to Accept

## 1. Decision ID

ADR-0003 — Appliance hardware platform and reliability mechanisms (FSA Research Line 03).

## 2. Problem being solved

Size and eventually select appliance hardware that implements the
ADR-0002 Accepted paper baseline (L2 bridge + AF_PACKET evaluation
baseline, conditional) and satisfies DOM-3 configurability: hardware
selection, network interfaces, CPU/memory/storage sizing, throughput
benchmarking, fail-open/fail-closed behaviour, hardware bypass, watchdog
and recovery, and high availability (FSA §§6.3, 8 #3–4, RL03). No user
envelope values, HW inventory, bypass fitting, or lab availability have
been supplied, so this ADR records *requirements and method*, not a winner.

## 3. Available alternatives (candidate classes — no SKUs asserted)

- **(a) Generic multi-port NIC server** — exact fit to the ADR-0002 baseline
  (generic NIC peer pair, kernel path, Zeek kernel tap available). Without
  added bypass hardware, fail-open on power/process loss is physically
  unavailable (ADR-0002 §7). Lowest novelty; evaluation vehicle default.
- **(b) Bypass-NIC appliance** — same AF_PACKET path plus a hardware bypass
  actuator. Only class that can implement a *configured* physical state on
  power/process loss with independent actual-state sensing. Required *iff*
  the user's DOM-3 intent needs fail-open behaviour on those failures.
- **(c) DPDK-capable platform** — highest design scaling headroom, highest
  HW/ops constraint; kernel Zeek tap unavailable on owned NICs. Triggered
  only if RL07 shows the kernel path misses the frozen envelope (ADR-0002).

## 4. Selected approach (provisional)

Adopt the functional requirements, sizing worksheet, threshold register,
and B/R reliability test plan in `docs/hardware-requirements-rl03.md` as the
RL03 specification. Candidate evaluation vehicle is class (a) or (b),
decided by the user's fail-mode intent input (pending); class (c) only on
RL07 envelope evidence. **No fail-mode default is selected** (DOM-3);
**no SKU, threshold, or numeric performance figure is selected or claimed.**
Final selection remains provisional until user-supplied candidates are
benched at RL07 against pre-frozen thresholds.

## 5. Technical justification

Requirements are derived from the frozen-envelope *method* (sizing formulas
with user-owned variables; coefficients measured at RL07), the ADR-0002
failure-semantics/health vocabulary, and FSA §8 #3/#4. Physics is stated
plainly: software configuration cannot enforce any fail behaviour on power
loss; without bypass HW fail-open does not exist on power/process loss.
Watchdog must detect non-progress, not PID liveness; health reports actual
bypass/link/inspection state, never commanded state (`A9`).

## 6. Applicable standards

IEEE 802.1Q, RFC 826, RFC 2544/2889/9411 (FSA §7.2 — guidance, not
certification, FSA §7). RULES: DOM-3/DOM-4/DOM-5, `A4/A5/A9`, `S2/S8`
(capability recorded here; policy decided RL05), `D1/D2`.

## 7. Risks and limitations

Envelope/HW/bypass inputs Unknown-TODO (owner: user) — final sizing and
selection blocked. HA scope undecided (investigation item only; single
appliance today). Event-pipeline overload policy undefined (blocks final
storage/CPU sign-off). Secure-boot/TPM/at-rest-encryption *support* must be
recorded per candidate; *requirements* are RL05 decisions. Thermal signal
added to health vocabulary by RL03 (temp/fan/throttle) — thresholds TBD.
Mis-cabling, actuator stuck both ways, watchdog false-fire/missed-fire,
storage wear/full, asymmetric routing: see FMEA in requirements doc.

## 8. Verification procedure

RL07 execution of the B/R plan in `docs/hardware-requirements-rl03.md`
(B1–B5 bench sizing; R1–R7 power/kill/hang/link/bypass/watchdog/storage/
reboot reliability), mapped to ADR-0002 V5/V8/V9, against thresholds frozen
in the register *before* testing. Evidence = user-supplied real logs with
hashes (raw logs/pcaps outside git). Paper-stage runnable check only:
`python scripts/validate.py`.

## 9. Test results

**None. NOT RUN.** No hardware exists in Task 3. Documentation never
validates behaviour (FSA §9.6, DOM-4).

## 10. Approval status

**Proposed/provisional.** Accepted (paper) requires user inputs (HW
inventory or budget class, link envelope + thresholds, bypass fitting/
de-energised behaviour, fail-mode intent per deployment, VLAN/symmetry/
management placement, site/power/thermal, lab availability) + Architect/user
approval. Bench-validated additionally requires RL07 B/R evidence + QA
sign-off (`R5`); lab failure reopens T2/T3/T4. Fail-mode default needs this
ADR's RL03 decision record + lab evidence — not decided here.
