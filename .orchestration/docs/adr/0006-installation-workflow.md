# ADR-0006: Plug-and-play installation workflow (RL06) — proposed

<!-- All ten FSA-RD-001 §10 fields explicit. Paper only: workflow designed,
     nothing installed/tested. NOT RUN (§9). Packet: docs/installation-workflow-rl06.md -->

- **Decision ID:** ADR-0006
- **Status:** Proposed (pending user inputs + ADR-0005 acceptance for live identity step)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT (proposal) + REVIEWER/QA review; user approval required to Accept

## 1. Decision ID

ADR-0006 — Plug-and-play installation and automated deployment workflow (FSA RL06).

## 2. Problem being solved

Deliver the FSA §1.2/§3.3 customer journey — connect, configure, initialize,
discover, inspect, enforce, SOC visibility — as a repeatable workflow covering
provisioning, first-boot configuration, service orchestration, network
discovery, endpoint deployment, policy initialization, and health checks
(FSA RL06), without ever claiming inspection during provisioning gaps and
without requiring internet/IdP for local operation (decided offline-first).

## 3. Available alternatives

Manual per-component install (rejected: defeats plug-and-play objective);
orchestrated state machine (this proposal); online zero-touch provisioning
(RFC 8572 SZTP mutual-auth/voucher) as primary — rejected as primary because
offline operation is decided mandatory and HW TPM/DevID support is unknown;
SZTP retained only as optional future path if chosen HW supports it.
Signed local/offline media as primary bootstrap.

## 4. Selected approach (Proposed)

S0–S11 state machine in the RL06 packet: signed-media verify (refuse on fail)
→ installed-unconfigured → first boot **inert/uninspected explicitly
signalled** → identity/breakglass establishment (**stub now**, live only at
RL06 execution after ADR-0005 Accepted; no shipped defaults) → placement
config → **hard config-validation gate** (fail-closed control plane; MTU
mismatch = fault) → ordered orchestration (mgmt → pipeline → sensor inert →
ruleset verified-loaded → datapath per configured DOM-3 intent; no fail-mode
default selected) → operator-chosen policy initialization (no invented
default ruleset; named NO_PREVENTION_POLICY state otherwise) → composite
health gates → discovery/enrolment handoff (RL04 contract) → optional
federation/feeds as explicit operator actions → named go-live states
(INSPECTING / DEGRADED_UNINSPECTED / NOT_GO_LIVE — never one green boolean).
Factory-reset semantics proposed in packet §5 (wipe scope + local/mgmt-only
step-up audited reset; never remotely triggerable) — decision owed at
acceptance. Keep-last-good remains **undecided**.

## 5. Technical justification

Ordering follows ADR-0002 contracts: config before datapath, verified
ruleset before inspection-active claims, acking pipeline before
prevented-event claims; partial-failure states keep mgmt reachable while
datapath/inspection degraded (never green while blind, A9). Offline signed
media fits the decided air-gap-capable SMB/enterprise duality; SZTP would
add online/TPM dependencies the decided model forbids as mandatory.

## 6. Applicable standards

FSA §7 guidance set (no certification claim); RFC 8572 SZTP cited as optional
alternative only. RULES: DOM-1…DOM-4, S1/S2/S3/S5/S8 (provisioning subset),
A4/A9, C8, D1–D4, R4.

## 7. Risks and limitations

Target HW/bypass/envelope/placement inputs Unknown-TODO (RL03 worksheet) —
workflow cannot execute until supplied; media carrier/tooling + signing-key
custody names TBD; HW secure-boot/TPM capability per candidate unknown
(H-SEC-1) so verified-boot claims are conditional; factory-reset wipe vs
retention/audit duties need explicit acceptance decision; overload policy
(ADR-0004) must be Accepted before pipeline step is implemented; THR-BOOT
thresholds unfrozen (timing verdicts = "no verdict — TBD" until frozen).

## 8. Verification procedure

Phase-3 stub fixtures P3-SM-01…08 + config-schema matrix + synthetic media
signatures (prove control-plane contracts only); RL06 on-HW HW-01…HW-10
(user executes: media install, first-boot timings, breakglass audit without
secrets, interface verification, health timeline, policy init, discovery,
real enrolment L6, failure drills, reboot persistence) with real logs/hashes;
RL07 V1/V4/V9 subset + R7 for validated claims. Packet §6.

## 9. Test results

**None. NOT RUN.** No media, appliance, stack, or lab exists in Task 6.
Stub pass (future) = Phase-3 exit only, never RL06 completion (DOM-4).

## 10. Approval status

**Proposed.** Accepted (paper) requires user inputs (packet §7) + ADR-0005
Accepted for the live identity step. Installed-on-HW (RL06 exit) requires
user execution + logs; validated requires RL07 subset + QA R5.
