# Hardware Requirements — RL03 (Provisional)

```text
PURPOSE: RL03 deliverable companion to ADR-0003: feature-level HW
  requirements, sizing worksheet, threshold register, FMEA sketch,
  reliability test plan (B/R) skeleton. NO SKUs, NO numeric thresholds,
  NO fail-mode default — every value pending user inputs (owner=user)
  frozen before RL07 bench. Selection PROVISIONAL pending RL07 (DOM-4).
READ WHEN: Evaluating candidate appliances/NICs; planning RL07 bench.
```

Baseline: ADR-0002 (Accepted paper decision) L2 bridge + AF_PACKET peer-pair
evaluation baseline. Threshold rule: pass/fail only vs thresholds frozen
*before* testing; changing a threshold after results = deviation + re-run.

## 1. Functional requirements (testable, no values asserted)

### Inline NIC pair (per inline path)

| ID | Requirement |
| --- | --- |
| H-NIC-1 | ≥1 dedicated peer pair (firewall-facing + LAN-facing) per inline path; symmetric rated speed; speed/media from user envelope (Unknown-TODO) |
| H-NIC-2 | Equal MTU both peers at envelope MTU (jumbo only if envelope declares); mismatch = config fault, never silent truncation |
| H-NIC-3 | GRO/LRO/TSO offload state per peer documented + settable; baseline = disabled unless RL07 proves harmless at envelope frame mix; verified at boot (`A4`) |
| H-NIC-4 | Distinct cluster-ids; flow-consistent threading; NIC/driver exposes drop/ring counters (kernel-path loss must be metered — DOM-2 visibility) |
| H-NIC-5 | Mainline-supported Linux driver for chosen OS (OS Unknown-TODO); driver pinned/recorded; no out-of-tree driver without ADR risk entry |
| H-NIC-6 | VLAN behaviour matches placement (access vs trunk Unknown-TODO); trunk ⇒ VLAN-aware, tags preserved, per-VLAN inspection (V7: zero cross-VLAN leak) |
| H-NIC-7 | Per-side link state independently sensed/reported; link ≠ inspection (`A9`) |

### Management path, watchdog, bypass

| ID | Requirement |
| --- | --- |
| H-MGMT-1 | Separate management interface, isolated from datapath pair; mgmt traffic never transits verdict path; datapath failure never silently re-routes mgmt to a peer port (placement confirmation = user input) |
| H-MGMT-2 | Mgmt reachable for diagnosis/recovery while inspection degraded, or degraded-mode path explicitly documented |
| H-MGMT-3 | HW must not preclude transport/storage encryption (capability now, mechanism RL05, `S8`) |
| H-WD-1 | Progress-based software watchdog (verdicts/packets/events progress, not PID; no-packet idle ambiguity defined); HW watchdog if fitted is a second, independent layer — neither substitutes for the other |
| H-WD-2 | Bounded blind window (detect+restart+rules-load+link) with budget TBD/frozen pre-RL07; restart-loop escalation keyed by class/count; never auto-exceed configured DOM-3 intent; not green before ruleset verified loaded |
| H-BYP-1 | De-energised state per failure type (power loss / process death / link fail) documented per candidate — a candidate that cannot declare it is disqualified for that type. Software config cannot enforce power-loss behaviour |
| H-BYP-2 | Commanded state configurable (`A4`), granularity (appliance/pair/per-failure-type) decided in ADR-0003 acceptance; actual-state sensing independent of command; `unknown/stuck/mismatch` = Critical (`A9`) |
| H-BYP-3 | Without bypass HW, fail-open is physically unavailable on power/process loss — state implication explicitly, never pretend configurability |
| H-PWR-1 | Power-loss/boot sequencing specified: link/bypass state before inspection-ready, boot-reason + blind-window gap record on restore (DOM-2), filesystem/config integrity |
| H-SEC-1 | Record per candidate (decided RL05): Secure Boot/signed firmware, TPM/sealed keys, at-rest encryption support, boot locking, signed-update/rollback support. Capability ≠ requirement yet |
| H-THERM-1 | Thermal/fan/throttle signals added to health vocabulary (temp, fan fail, throttle); sustain envelope throughput at site ambient without throttle invalidating bench (ambient recorded TBD) |

Sizing method (coefficients measured RL07, never assumed): datapath cores =
`ceil(pps_target / measured_pps_per_core(ruleset, AF_PACKET) × H)`; memory ∝
concurrent connections × measured bytes/state + ruleset + ring buffers
(∝ burst target/latency budget) + event queue (∝ eps × ack latency);
storage = `eps × avg_event_size × retention × 86400` + configured metadata
(DOM-1) + bounded backpressure absorption. Control-plane CPU grows if
OpenSearch/Wazuh co-located (placement Unknown-TODO, RL04).

## 2. Sizing worksheet — user fills (all Unknown-TODO today)

Owner: U=user supply · A=architect derives · L=RL07 measures.

| # | Variable | Owner | Feeds |
| --- | --- | --- | --- |
| 1 | Link speeds per side/direction; port count/media | U | NIC rating (H-NIC-1), pps target |
| 2 | Inline paths/segments count | U | Peer pairs = 2×paths (+tap port?) |
| 3 | Frame mix incl. small-frame share | U | `pps = Σ(Gbps×share/(8×(frame+overhead)))` |
| 4 | Added-latency budget; loss budget | U | Buffer sizing; V5 pass bars |
| 5 | Concurrent + new conns/sec | U | Flow memory, new-conn CPU |
| 6 | Ruleset profile/size; Zeek on/off+placement | U | CPU/memory coefficients (L) |
| 7 | Event rate sustained+burst; avg size; retention | U | Queue + storage sizing |
| 8 | Co-located components (OpenSearch/Wazuh on-box?) | U/RL04 | CPU/mem/storage partition |
| 9 | Headroom factor H for burst/attack | U | CPU multiplier (freeze pre-V5) |
| 10 | MTU/jumbo; VLAN trunk/access; re-addressing (L3)? | U | H-NIC-2/6; ADR-0002 triggers |
| 11 | Symmetry/return-path guarantee | U | Placement validity |
| 12 | % encrypted; % non-IP traffic | U | Load realism; DOM-6 ceiling |
| 13 | Bypass fitted? de-energised behaviour? | U | H-BYP gates, candidate class |
| 14 | Fail-mode intent per deployment/failure type | U | DOM-3 config (no default here) |
| 15 | Form factor/rack/power feeds/ambient; remote-recovery expectation; HA in scope Y/N | U | §1 requirements; HA decision |
| 16 | Candidate HW/NIC inventory + lab availability window | U | Final selection blocker |
| 17 | Management placement; notification interface | U/RL04 | H-MGMT confirmation |
| 18 | Measured coefficients (pps/core, bytes/state/rule) | L | Converts worksheet → counts at RL07 |

## 3. Threshold register (freeze before RL07 — all TBD)

`THR-TPUT` Gbps/frame-size · `THR-PPS` · `THR-LAT` added latency ·
`THR-LOSS` · `THR-CONN` concurrent+new/s · `THR-CPU/MEM` ceilings ·
`THR-THERM` max temp/no-throttle · `THR-SOAK` duration+%load ·
`THR-BLIND` blind window · `THR-INTR` interruption · `THR-BYPASS-T`
actuation · `THR-WD` detect+restart+re-inspect · `THR-BOOT` to-forwarding
vs to-inspecting (distinct) · `THR-STOR` watermark+event-loss rule ·
`N-REPEAT/N-CYCLES`. Statistic per metric (min/median) frozen with values.

## 4. FMEA sketch (full FMEA at RL05)

Signals: LINK · FWD · INSP · RULES · PIPE · BYP (commanded-vs-actual) · WD.

| Mode | Effect (traffic/insp/evidence) | Detection | Required property → hook |
| --- | --- | --- | --- |
| Process hang (PID alive) | stops or uninspected if bypassed; blind gap | WD stale progress, INSP=false | Progress watchdog, bounded blind window, gap record → V8 hang |
| OS crash/kernel hang | links drop; boot gap | LINK down, WD reset, INSP=false till RULES verified | Independent HW watchdog domain; boot gating → V8/V9 |
| Power loss | physics-determined continuity; insp lost; gap | LINK down; boot-reason on restore | Specified de-energised state (H-BYP-1) → V8 pull |
| NIC/link fail (one side) | asymmetric break; partial visibility | LINK per side ≠ INSP | Per-path DOM-3 behaviour → V8 link |
| Bypass stuck-bypassed | flows **uninspected** (worst A9 case); no events | BYP mismatch critical, counter divergence | Independent actual sensing → V8 stuck injection |
| Bypass stuck-in-path | stops on sensor death | BYP mismatch on engage, FWD=false | Detect+escalate; timing vs THR-BYPASS-T → V8 |
| Watchdog fail/no-fire/false-fire | silent hang or spurious resets/loops | WD self-state (who watches WD — open) | Independent domain, self-test, loop limits → V8/V9 |
| Storage full/worn | insp continues, **evidence stops** (D1/DOM-2) or verdict stalls (forbidden) | PIPE depth/age, ack failures, gap markers | Bounded counted outcomes, ack-before-discard → V8/V9 |
| Thermal throttle/fan fail | degraded throughput/loss (metered only via counters) | temp/fan/throttle signals (H-THERM-1) | Thermal margin; degraded≠green → V5 soak/V8 |

## 5. Reliability test plan skeleton (executed RL07 on user HW)

Bench (→ADR-0002 V5): **B1** RFC2544/9411 zero-loss throughput sweep vs
THR-TPUT · **B2** pps + concurrent/new-conn ramp, saturation counters ·
**B3** latency/loss-vs-load curves vs THR-LAT/LOSS · **B4** CPU/mem/thermal
at load vs ceilings, zero throttle below envelope peak · **B5** soak at
frozen % for THR-SOAK: no unbudgeted loss/leak, bounded queue, zero
event-record loss.
Reliability (→V8/V9): **R1** power pull at load (actual=DOM-3 intent;
no-bypass fail-open = FAIL/N-A-with-reason) · **R2** kill+hang cycles
(blind ≤THR-BLIND, compared-vs-actual reported) · **R3** per-side link
flap/down · **R4** bypass actuation cycles (actual=commanded ≤THR-BYPASS-T)
· **R5** watchdog detect→restart→re-inspect ≤THR-WD · **R6** storage-full
to watermark (precondition: backpressure ADR exists; no silent event loss)
· **R7** reboot/power-restore sequencing ≤THR-BOOT phases + V1/V4/V6
regression. Evidence per run: DUT serials/firmware/drivers/offloads, NIC
+ bypass/watchdog config, OS/sensor/ruleset versions+hashes, topology/VLAN/
symmetry, generator model+calibration, ambient/thermal, fail-mode setting,
filenames+SHA-256 (raw logs/pcaps outside git), deviations. Clock source
recorded; logs secret/payload-free (`S4`).

## 6. States (never conflated)

- **A Paper packet done:** this doc + ADR-0003 Proposed; TBDs owned above.
- **B Provisionally selected:** user candidates + frozen thresholds +
  transparent scoring (mandatory gates: bypass declaration, NIC fit,
  thermal/power; then headroom/cost/support). Still not validated.
- **C Bench-validated:** B1–B5+R1–R7 within thresholds on named unit +
  QA `R5` sign-off. Lab failure reopens T2/T3/T4.
