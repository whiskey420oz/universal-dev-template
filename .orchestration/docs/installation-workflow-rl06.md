# Installation & Automated Deployment — RL06 Packet (Proposed)

```text
PURPOSE: RL06 deliverable companion to ADR-0006: S0-S11 provisioning state
  machine, orchestration order + partial-failure states, offline-first
  operation, discovery/enrolment handoff, factory-reset proposal, stub
  build plan, P3/HW verification tables. PAPER ONLY — completion requires
  user install on physical HW with real logs; live identity gated on ADR-0005.
READ WHEN: Planning first appliance install; building Phase-3 workflow simulator.
```

Evidence rule (every transition): secret/payload-free structured log, audited
actor+transition (D3), observed/ingested timestamps + clock quality,
version/hash refs; raw logs out of git with SHA-256 manifest.

## 1. State machine S0–S11

| State | Inputs → outputs | Failure → recovery |
| --- | --- | --- |
| S0 Media received | Signed package spec (verify-before-activate, downgrade protection, SBOM/hash) → media identity {version, hash, signer, verify result} | Unsigned/corrupt/wrong-HW → `MEDIA_REJECTED`, re-issue from trusted source |
| S1 Installed unconfigured | RL03-class HW (no SKU selected) → provisioned, datapath/control inert | Wrong NIC/bypass fit → re-image correct signed media |
| S2 First boot | Boot sequencing (link/bypass actual before ready, boot-reason + blind-gap record, DOM-2) → `BOOT_INERT`, inspection **NOT ACTIVE** | Power-loss physics per HW declaration; repeat boots never claim inspection |
| S3 Identity/breakglass | **Stub IdentityPort now** / live at RL06 execution post-ADR-0005: distinct local breakglass, no shipped defaults, mgmt-path only, vault custody (primary+backup admins, logged) | IdP unreachable ≠ local lockout; lost admin → breakglass → reprovision |
| S4 Placement config | RL03 worksheet answers → peer pair(s), equal MTU (mismatch=fault), VLAN trunk/access handling, offloads off unless proven, separate mgmt NIC | Asymmetry/mis-cabling/mgmt-on-datapath → correct + revalidate at S5 |
| S5 Config gate (hard) | Typed validated config (A4/C8) → `CONFIG_VALIDATED` | Invalid → fail-closed reject (S3); **keep-last-good undecided** — prior named state only, never green |
| S6 Orchestration (§2) | Validated config + DOM-3 intent (**no default**) → mgmt up → pipeline ready → sensor inert → ruleset verified → datapath per intent | sensorUnavailable distinct; watchdog progress-restart bounded; gap recorded |
| S7 Policy init | Operator-supplied versioned policy/ruleset (signed where supported; lifecycle review→deploy→verify→rollback) → `POLICY_LOADED_VERIFIED{id,version}` or named `NO_PREVENTION_POLICY` | Invalid/stale load rejected; no feed-to-verdict; prevention claims forbidden until verified |
| S8 Health gates | Full A9 vocabulary incl. thermal (ADR-0002 §4) → per-signal verdicts, composite = worst | Any critical → not go-live / degraded; remediate + re-gate |
| S9 Discovery/enrolment | Passive sources (§3) → hints + enrolment intents queued/acked | Manager down → intent queued, endpoint not-enrolled; duplicates → manual review |
| S10 Optional online | Explicit operator actions: federation mapping (change-audited), feed connect per licence gate | IdP/feed down → local path unaffected, staleness flagged never fresh |
| S11 Go-live | All gates evidenced → `GO_LIVE_INSPECTING` / `GO_LIVE_DEGRADED_UNINSPECTED` / `NOT_GO_LIVE` | Degraded = forwarding-uninspected signalled degraded, never green |

## 2. Orchestration order + partial-failure states

`S5 validated → mgmt plane (separate NIC) → IdentityPort → event pipeline
(accepted ADR-0004 overload policy required pre-implementation) → sensor
inert → ruleset+policy verified LOADED → datapath configured state`;
Zeek tap + discovery feed the pipeline enrolment-side only. Hard rules:
config before datapath · verified ruleset before inspection-active claims ·
acking pipeline before prevented-event claims (V3 count-match).

| Partial state | Signals | Handling |
| --- | --- | --- |
| Forwarding, inspection down | FWD=true INSP=false | sensorUnavailable distinct; DOM-3 intent decides traffic; degraded + gap record |
| Mgmt up, datapath down | LINK/FWD false per side | Diagnose via mgmt path; never re-route mgmt to peer port |
| Offline / no IdP | Federation unavailable, local OK | Local baseline continues; not failed-closed |
| Pipeline degraded/storage full | PIPE depth/age/ack failures | Evidence flagged; counted outcomes only; verdict path not blocked indefinitely |
| Ruleset failed/stale | RULES false/stale | Reject invalid (S3); no green; keep-last-good undecided |
| Bypass mismatch / watchdog blind | BYP≠actual·WD restarts↑ | Critical/degraded; bounded blind window vs frozen THR-* |

## 3. Offline-first + discovery/enrolment handoff

Install/update/feed paths work from signed local media with no internet;
updates staged fetch→validate→staging→review→deploy→verify→rollback;
datapath state during update-reboot is a DOM-3 case (distinct
to-forwarding vs to-inspecting thresholds). Air-gap states: fully offline
local-only · IdP unreachable · feed unreachable (cache flagged stale) ·
unverified update held in staging. Optional SZTP (RFC 8572, TPM DevID +
vouchers) only if chosen HW supports it — never mandatory (decided offline).
Discovery sources (candidates): Zeek passive tap/mirror, Suricata egress,
Wazuh telemetry post-enrolment. Events carry 5-tuple/interfacePair/flow +
community-flow ids; `assetRef` hint unverified (asset SoR undecided);
unknown → `unresolved` never `allowed`; discovered ≠ enrolled ≠ trusted.
Enrolment per RL04 lifecycle (audited transitions, unique revocable creds,
telemetry-only agents, manager-down queueing, duplicate→manual review,
stale≠healthy), over stub IdentityPort until ADR-0005 Accepted.

## 4. Factory reset (PROPOSAL — decision owed at ADR-0006 acceptance)

Reset is local/mgmt-path only, step-up authorized (high-impact class:
explicit authorization + justification + expiry + audit, RL05 exceptions),
**never remotely triggerable** via datapath/feed/agent channels. Proposed
wipe scope: local operator + breakglass credentials, machine/service creds,
cached policies/feeds, tenant scope, generated keys. Tension to decide:
wiping event/audit records vs 365-day retention + D3 audit duties (propose:
reset requires explicit retention acknowledgement; audit tombstone retained
where legally possible). Trust anchors/signing keys: reset must not silently
trust new anchors — re-establishment follows S0 media verification again.

## 5. Phase-3 stub build plan (post stack-ADR; no layout invented)

(1) Workflow simulator: S0–S11 legal/illegal transitions, abort/power-loss
branches, partial-failure overlays, idempotent resume. (2) Typed config
validator fixtures: placement/MTU-mismatch/VLAN-plan/mgmt-collision/
plaintext-secret/unknown-enum/capability-honesty matrix (reject = prior
verified state unchanged). (3) Health-gate evaluator truth table (any
critical ⇒ not-green). (4) Stub adapters: IdentityPort deny-by-default mock,
EventRepository, ThreatIntelPort, sensor stub. (5) Synthetic fixtures only
(ephemeral test keys for media-signature accept/reject; no prod keys in git).
Exit = contracts verified against stubs only — never HW proof.

## 6. Verification (all NOT RUN in Task 6)

Phase-3: **P3-SM-01** happy monotonic path · **02** failure-at-each-stage
rollback · **03** abort/power-loss idempotent resume · **04** invalid policy
reject (keep-last-good encoded only once decided) · **05** stub enrolment
legal/illegal/duplicate/manager-down · **06** zero/duplicate/ambiguous
discovery · **07** offline IdP-unreachable completes locally · **08**
unauth/wrong-role fail-closed; + health-gating never-green matrix +
canary-secret log-leak fixture + config matrix §5 + media fixtures
(valid/tampered/unsigned/wrong-signer/downgrade/malformed). On-HW (user):
**HW-01** media install transcript+hashes · **02** first-boot phase timings
vs frozen THR-BOOT (else “no verdict — TBD”) · **03** breakglass audit (no
secret values) · **04** interface/MTU/offload/VLAN/mgmt-isolation verify ·
**05** A9 timeline non-green until verified · **06** operator policy init
verify-loaded · **07** discovery vs expected inventory · **08** real
enrolment L6 (TLS manager ID, unique creds, no defaults) · **09** drills:
power-pull mid-install, bad media, aborted setup, reboot → defined states ·
**10** reboot persistence (config/policy hashes unchanged, breakglass works).
Evidence packet: media hash+signer ID+SBOM hash, HW serials/firmware/drivers/
offloads, redacted config hash, policy version/hash, phase timestamps, health
timeline, enrolment/breakglass audit IDs (no credential values), drill
outcomes, SHA-256 manifest (raw logs out of git).

States: **A** paper packet (this doc) · **B** stub-verified Phase 3 ·
**C** installed-on-HW RL06 exit · **D** RL07-validated subset. NOT RUN: all
P3, HW-01…10, R7, V1/V4/V9 subset, LT-1/2/4/7 until stack+HW+lab exist.

## 7. Open inputs (owner=user unless noted)

Target HW unit/serials/NICs/firmware (RL03) · media creation authority +
signing custodian names/rotation · placement answers (VLAN/MTU/symmetry/
mgmt/re-addressing) · fail-mode intent per failure type + bypass fitted/
de-energised declaration · lab endpoints inventory + enrolment reachability ·
site IdP profile (offline vs Entra/Google reachable) · initial policy pack
choice provenance · THR-BOOT/blind thresholds frozen pre-run · install/drill
support window + power-pull safety · evidence-storage location outside git.
