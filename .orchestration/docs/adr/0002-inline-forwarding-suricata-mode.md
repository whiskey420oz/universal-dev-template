# ADR-0002: Inline forwarding (L2 vs L3) and Suricata inline mode — proposed RL07 baseline

<!-- All ten FSA-RD-001 §10 fields are included explicitly. Paper design
     only: no hardware/lab evidence exists. Test results = NOT RUN (§9). -->

- **Decision ID:** ADR-0002
- **Status:** Accepted (paper decision) — **unvalidated until RL07**
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT (proposal) + REVIEWER/QA review; **user acceptance 2026-12-15** ("accept, and lets move forward")

## 1. Decision ID

ADR-0002 — Inline forwarding architecture and packet-processing design (FSA Research Line 02).

## 2. Problem being solved

FreshStart Aegis sits inline — `INTERNET → EXISTING FIREWALL → AEGIS →
INTERNAL NETWORK` — and must forward traffic while inspecting it and
silently discarding traffic matching prevention policies (DOM-1), without
replacing the existing firewall (FSA §§1.3, 3). Open: L2 transparent
bridging vs L3 routed forwarding; Suricata inline mechanism (AF_PACKET /
NFQUEUE / DPDK); failure semantics; the throughput/latency/loss envelope
RL03 must size hardware against. All are FSA §8 challenges #1–4, requiring
architecture research **and** laboratory testing.

## 3. Available alternatives

**Forwarding:** (i) L2 transparent bridge — no IP/subnet/gateway change,
existing firewall stays the L3 gateway, full frames (VLAN tags/MAC/non-IP)
visible, plug-and-play friendly; risks are L2-domain hazards (STP/loops,
broadcast scope, MTU/jumbo) and it does not create traffic symmetry.
(ii) L3 routed forwarding — Aegis becomes a gateway: clean per-VLAN routed
policy, but demands new subnets/next-hops and route changes on both
neighbours, tension with plug-and-play, and it duplicates firewall role.

**Suricata inline mechanism** (all candidates, DOM-5; no numbers claimed —
every throughput/latency/CPU/loss figure is Unknown-TODO pending RL07):

| | AF_PACKET (L2) | NFQUEUE (L3) | DPDK (L2 or L3) |
| --- | --- | --- | --- |
| Path | Two dedicated NICs; Suricata copies peer↔peer (`copy-mode: ips`), equal MTU, distinct cluster-ids, GRO/LRO/TSO offloads can cause drops, `stream.inline` required | iptables/nftables divert to userspace queue; verdict returned to kernel, kernel forwards | Userspace poll-mode driver owns NICs (kernel bypassed); forwarding in userspace |
| Scaling hypothesis | Kernel path; flow-consistent threading needed; fragment load-balancing caveat (eBPF option in docs) | Flow affinity across queues needed; queue-full policy is a design choice | Highest design headroom (RSS/workers); highest HW/ops constraint (supported NICs, VFIO/IOMMU, pinning/hugepages) |
| Loss modes | Kernel/ring drops unseen by verdict = visibility gap (DOM-2) — must be countered/metered | Queue-full drop-vs-accept behaviour must align with DOM-3; silent accept-overflow = uninspected pass | Ring/driver drops visible only via driver counters |
| Failure shape | Process death ⇒ no copier ⇒ path stops unless HW bypass (RL03) | No listener ⇒ packets dropped **unless** queue bypass configured | Process death ⇒ NIC still userspace-owned ⇒ stops unless HW bypass |
| Zeek tap | Kernel tap/mirror copy available | Kernel tap available | Kernel tap unavailable on owned NIC — mirror copy required |

External grounding: Suricata docs §23.1 ("inline operations are either on
layer 2 (bridge, e.g. AF_PACKET or DPDK) or layer 3 (routing, e.g.
NFQUEUE)") and §23.2 (AF_PACKET/DPDK IPS setup, NFQUEUE setup) —
https://docs.suricata.io/en/latest/ips/setting-up-ipsinline-for-linux.html

## 4. Selected approach (Proposed-conditional)

**Baseline for RL07 evaluation: L2 transparent bridge + AF_PACKET IPS**
(a peer NIC pair, `copy-mode: ips`), because it fits the locked topology
(firewall-adjacent, non-replacement, plug-and-play), needs no addressing
change, uses generic NICs, and is the most topology-flexible candidate.
This is a *paper baseline to test*, not a locked selection. Conditional
triggers to reopen:

- Re-addressing permitted / VLAN termination wanted → reopen L3 (+NFQUEUE).
- RL07 evidence: kernel path misses the user-frozen envelope → trial DPDK.
- Traffic symmetry not guaranteed by placement → neither mode fixes it;
  redesign placement first (symmetry is a topology input, not a mode property).
- VLAN trunk on the firewall↔Aegis link → bridge must be VLAN-aware,
  per-VLAN inspection, tags preserved (IEEE 802.1Q); single access VLAN → simpler.

**Fail-mode (DOM-3): no default selected.** Requirement: final failure
policy must be *configurable*; granularity (appliance / interface pair /
per failure type) and runtime ownership are RL02-to-specify, RL03-to-decide
with hardware. Proposed ownership to validate at RL03: sensor adapter
detects and reports actual state (link, inspection liveness, bypass actual
vs commanded); Aegis Core owns configured policy intent; the bypass
actuator executes physical state; health signals always report *actual*
state — commanded state is never reported as health.

**Packet-processing sketch (data plane):**

```text
NIC ingress -> forwarding element (L2 bridge [proposed] | L3 router)
  -> Suricata inline verdict (adapter, Infrastructure/A5)
       allow -> forward | detect -> forward + event
       silent-drop -> DROP, no RST/ICMP (DOM-1)
       sensorUnavailable -> surfaced distinctly; configured DOM-3
         behaviour decides (never a silent default here)
  event side-channel (async, queued, acked A7/D2) -> control plane
  Zeek passive tap: placement TBD (mirror copy); never presumed verdict
Control plane: policy load (invalid -> reject, S3 control-plane scope;
  keep-last-good UNDECIDED), lifecycle propose->review->exception->
  deploy->rollback, counters/health (below). Verdict path must not block
  indefinitely on the event pipeline; overload policy TODO (ADR before code).
```

**Health vocabulary (RL02 contract; exact thresholds RL03):** per-side link
state; forwarding liveness; inspection active; ruleset loaded + version +
staleness; event pipeline accepting/acking (queue depth/age, drop/coalesce
counters, gap markers); bypass commanded vs actual (`unknown/stuck/mismatch`
= critical); watchdog state + restart count + blind-window. `process up` ≠
inspecting; degraded fail-open must signal degraded, never green (`A9`).

**Failure-semantics requirements (per FSA §6.3 case):** process crash/hang —
detect non-progress (not just PID), bounded blind window, gap record (DOM-2);
power loss — software config alone cannot enforce either fail behaviour,
specify de-energised link/bypass state + boot sequencing (RL03 HW);
NIC/link failure — per-physical-path behaviour, link ≠ inspection state;
bypass actuator failure — actual-state verification independent of command;
event backpressure — bounded, counted outcomes per event class, ack-before-
discard (D1/D2), never implicit shedding; ruleset load failure — reject
invalid control-plane loads (S3), `sensorUnavailable` routed to DOM-3
datapath policy, no "no rules + green" state.

## 5. Technical justification

L2+AF_PACKET minimises change to the customer's existing firewall/addressing
(plug-and-play objective), keeps Aegis out of the gateway role FSA reserves
for the existing firewall, works with generic NICs, and its failure/queueing
semantics are explicit in vendor docs. Every quantitative claim (throughput,
pps, latency, loss, CPU) is deferred to RL07 measurement against a
user-frozen envelope; this ADR asserts none.

## 6. Applicable standards

IEEE 802.1Q (VLAN), RFC 826 (ARP), RFC 2544 / RFC 2889 / RFC 9411
(benchmarking methodology) per FSA §7.2 — guidance, not certification
(FSA §7). RULES: DOM-1…DOM-6, `A5/A7/A9`, `S2/S3/S4/S6` (STRIDE sketch in
TODO/REVIEWER output is an RL05 input; full threat model required before
any implementation merges), `D1/D2`.

## 7. Risks and limitations

Asymmetric routing silently degrades stateful inspection; kernel-path
ceiling unknown until RL07; HW bypass/watchdog/HA feasibility unknown
(RL03 — without bypass HW, fail-open is not physically available on
power/process loss); event-pipeline overload policy undefined (blocks
implementation, not this paper baseline); flow-level enforcement for
established connections open (FSA §6.1); Zeek placement TBD; encrypted
traffic limits visibility (DOM-6); timeouts may leak silent-drop inference
(DOM-1 caveat). FMEA inputs are recorded in the failure table above;
full FMEA + STRIDE complete at RL05.

## 8. Verification procedure (RL07, user HW/lab — none run yet)

| ID | Claim | Procedure → pass evidence (real logs, hashes; raw logs/pcaps out of git) |
| --- | --- | --- |
| V1 | Forwarding correctness (chosen mode) | 3 capture points; L2: MAC/IP unchanged, ARP/unicast/broadcast ok; L3: expected rewrites, symmetry. 100% allowed delivery |
| V2 | Silent drop (sender side) | Known-match traffic; **zero** Aegis RST/ICMP, **zero** downstream delivery, timeout only |
| V3 | Internal event + notification | 1 prevented-event per V2 flow (5-tuple/time), metadata where configured, SOC notification acked; count matches (schema at RL04) |
| V4 | Legitimate forwarding | Bidirectional benign sessions complete intact, no spurious RST |
| V5 | Throughput/pps/latency/loss | RFC 2544 zero-loss search + RFC 9411 method, frame sweep, A/B baselines; pass only vs pre-frozen thresholds |
| V6 | Detection FP/FN | Controlled malicious/benign corpora; rates per rule; plaintext scope (DOM-6) |
| V7 | VLAN handling | IDs preserved; zero cross-VLAN leakage; untagged behaviour per spec |
| V8 | Failure injection | Per configured mode: kill process, power pull, link down, bypass engage — detect/bypass/interruption timings, logged recovery |
| V9 | Recovery + regression | Restart/reboot/rules reload/rollback; V1/V4 subset + V6 regression; zero event-record loss |

Envelope handed to RL03 (values = user input + RL07, never invented here):
link speeds/port counts, frame mix incl. small frames, Gbps + pps targets,
added-latency budget, loss budget, concurrent/new connections, ruleset
profile, event rate, CPU/mem/storage per mode.

## 9. Test results

**None. NOT RUN.** No hardware, lab, or packet-path test exists in Task 2.
Documentation does not validate behaviour (FSA §9.6, DOM-4). Runnable now
and run for this commit: `python scripts/validate.py` (links/placeholders/
hygiene) — doc-level State-A evidence only.

## 10. Approval status

**Accepted as a paper decision by the user on 2026-12-15** (`R4`: Architect
proposal + user approval), with the "paper decision, unvalidated" label
retained. Open inputs below are explicitly deferred, not resolved: envelope
thresholds + HW inventory/bypass/VLAN/symmetry inputs → RL03; event schema
→ RL04; lab proof → RL07. "Validated/complete" additionally requires RL07
V1–V9 evidence + QA sign-off (`R5`); lab failure reopens T2/T3/T4. Fail-mode
**default** is not decided here (RL03 + ADR + lab). Test results (§9) remain
NOT RUN — acceptance changes paper status only, never evidence status.

**User inputs needed before acceptance:** link speeds + envelope thresholds;
NIC count/type + candidate HW inventory + lab availability; HW bypass
fitted? (behaviour on power loss); VLAN trunk vs access + tag plan;
may segments be re-addressed (L3 permitted)?; symmetry/return-path
guarantee; management-plane placement; traffic profile (% encrypted,
non-IP traffic?); evidence-storage convention (pcap handling pre-RL07);
notification destination interface (schema RL04).
