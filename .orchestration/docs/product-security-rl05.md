# Product Security & Compliance — RL05 Packet (Proposed)

```text
PURPOSE: RL05 deliverable companion to ADR-0005: auth proposal, per-boundary
  STRIDE/FMEA consolidation, encryption + secure-update design, tenancy
  design input, compliance register, licence/SBOM gates, verification plan.
  PAPER ONLY — mechanisms marked [U-DECISION] are user/legal-owned choices.
  Standards are GUIDANCE, never certification/compliance claims (FSA §7).
READ WHEN: Deciding auth segment/IdP; wiring any live trust boundary (S6 gate).
```

## 1. AuthN/Z proposal (ADR-0005: hybrid C+E — user decisions recorded)

**Decided by user 2026-12-15 — Initial Product Security Decisions:**
segments = **both SMB and enterprise** (SMB plug-and-play priority,
enterprise-scalable architecture); login = **local accounts + company IdP
(Microsoft Entra ID / Google Workspace SSO)** — SSO for organizations,
local accounts for standalone deployments and emergency access; **offline
required** — local authentication and core security functions must work
without internet, cloud connectivity must not be a mandatory dependency
for local protection. This resolves the conditional proposal in favor of
hybrid C+E with local baseline always available. Still [U-DECISION]: exact
role titles, step-up operation list, session/idle/lockout values (freeze in
ADR before lab verification), cert provisioning model. Standard shapes only:
OIDC authorization-code (browser mgmt) and/or SAML 2.0 where IdP offers only
SAML — libraries/endpoints to stack ADR.

**Identity SoR (A8 proposal):** Core owns operator lifecycle, role/capability
assignment, tenant scope (design), breakglass, all authorization decisions +
audit. External IdP owns credential proofing/group claims only; mapping
IdP-groups→capability bundles is Core config under change-audit; claims never
re-enable Core-disabled accounts. Component-local accounts = machine/service
identities mirrored by Core lifecycle (no operator rights); mirroring conflict
policy **Unknown — sub-decision owed**. Per-component operator stores rejected.

**Identity classes:** Operator (human; mgmt-plane only, server-side AuthZ S5,
object-level scope) · Machine (agent/sensor/feed/update/Core→component;
unique revocable least-privilege creds; agent=telemetry-only, sensor=
ingestion-only, **no policy/verdict rights**) · Traffic subject (**never
authenticated**; assetRef is unverified hint).

**Capability bundles (titles [U-DECISION], deny-by-default S2, none implies
another):** read-only observer · analyst/triage (incident confirmation RL08)
· policy proposer · policy approver/deployer (proposer≠approver separable
[U]) · account administrator · update approver · breakglass (non-routine).

Session properties: server-side validation every op (S5); short-lived
revocable tokens rotated on privilege/compromise change; step-up re-auth for
sensitive mutations [U: which ops]; secrets env-only never logged (S1/S4).
Breakglass: distinct local account, **no default/shared credential shipped**,
established at RL06 first-boot, mgmt-path only. **Custody decided 2026-12-15:**
primary system administrator + one separately authorized backup administrator,
stored in a secure password vault with access logged and reviewed; never
hardcoded into software. Recovery cases specified (IdP down, identity-store
corrupt→D6 restore, clock skew, lost admin→breakglass→reprovision);
executed RL06, evidenced RL07.
Audit (D3) extended to: auth success/failure, role/mapping changes, breakglass
use, policy lifecycle, feed/update activation, enrolment transitions;
retention/export [U]; integrity mechanism requirement now, mechanism stack ADR.
**Exceptions + retention decided 2026-12-15:** Security Administrator or
Security Operations Lead approves exceptions; high-impact (disabling inline
protection, allowing high-risk connection) requires explicit authorization +
recorded justification + expiration + audit trail. Retention target 365 days:
90 days readily searchable primary, remainder protected archival, configurable
by customer/storage/legal obligations.

## 2. Threat models + FMEA (S6 gate — consolidated status)

Gate wording: *no live-boundary implementation merges without that boundary's
accepted threat model + FMEA (Architect+Reviewer sign-off, R4); stub code may
merge only deny-by-default with no live credential path; no unaccepted
Critical/High.* Format per `threat-model-template.md` (scope/assets/STRIDE→
mitigation-ID→verification/residual-risk owner+date/sign-off).

| Boundary | STRIDE status | FMEA status | RL05 adds |
| --- | --- | --- | --- |
| Datapath (untrusted sender) | Owed beyond DOM-1 caveat | Inherited ADR-0002/RL03 rows | Parser exploitation, asymmetry blindness, timeout inference, sensor-compromise verdict limits. Senders never authenticated |
| Datapath↔control events | Sketch (RL04) | Sketch (storage-full) | Overload policy acceptance (§4) |
| Sensor→Core ingestion/index/query | Sketch (RL04) | Owed (parser-compromise rows) | Authenticated-source mechanism (RL05 job), query/object-level authz rows |
| Enrolment endpoint↔manager | Sketch (RL04) | Contract-failure list, not FMEA | Mechanism per §1 machine class; vendor-default hardening checks RL06; duplicate conflict policy [U] |
| Operator/mgmt plane | Sketch (RL04) | Owed | Full §1 model (local+federated+breakglass), mapped errors A6 |
| Feed sync→cache→policy | Sketch (RL04) | Owed | Sandbox/validate+provenance evidence; **no feed-to-verdict** |
| Update distribution/signing | **Owed (new)** | **Owed** | §4 full STRIDE: tamper, downgrade, key compromise, partial activation, reboot datapath state |
| HW boot/physical (H-SEC-1) | Owed | Owed | Capability→requirement conversion per candidate (RL05), facts RL03/RL06 |
| Future tenant/SOC | Design skeleton only | RL08 | DOM-7: operational model is RL08 entry gate under S6 |

FMEA consolidation inherits RL03's 9-mode table (hang/crash/power/link/
bypass-stuck×2/watchdog/storage/thermal) — RL05 packet owns completing
parser-compromise, enrolment, feed, update-boot, and tenant rows above
before their implementations merge. Residual risk without owner+review date
= unaccepted, blocks S6 sign-off.

## 3. Encryption (S8 properties; mechanisms to stack ADR)

| Boundary | Required property |
| --- | --- |
| Management | Encrypted transport, secure defaults on, never silently disableable in prod; cert provisioning model [U], executed RL06 |
| Enrolment | Manager identity verification (TLS/CA), per-agent unique creds, no unauthenticated window |
| Sensor→Core ingestion | Authenticated + integrity-protected channel (loopback exemption only if threat-modeled) |
| Feed fetch | TLS **plus** provenance/signature where offered; transport encryption ≠ feed trust — sandbox+validate regardless |
| Index/query | Encrypted whenever network-reachable; separate least-privilege creds |
| At rest | Event store, config/secrets (S1), audit, backups (D6 tested restore; cadence [U]) |

Key management: outside VCS/CI prod secrets (S1); per-purpose separation
(auth/ingest/feed/update/backup never shared); rotation schedule [U] +
immediate on compromise; revocation/expiry alerting (A9); backup/escrow +
key-loss-vs-breakglass trade-off stated [U]; TPM-sealing only if HW fitted
supports it. **Encrypted traffic (DOM-6):** metadata/endpoint/selective only;
RL05 decides collection classes + pseudonymisation + selective-inspection
criteria/legal basis [U-LEGAL/PRODUCT]. No TLS-interception/MITM proposed.

## 4. Secure updates

Classes: **rulesets/policies/feeds** — online staged fetch→validate→staging→
review→deploy→verify-loaded→rollback, provenance/staleness flags, signed
where source supports; **Core/components/OS/firmware** — signed packages
mandatory, verify-before-activate, downgrade protection, versioned migrations
with tested rollback (D4). Requirements: signing keys outside VCS/CI prod
secrets, custody/rotation [U]; offline media [U]; **keep-last-good per class
[U-DECISION — not assumed]**; SBOM+hash+scan-delta per update verified at
install. Datapath during update is a DOM-3 case: state per phase (download:
old version; activation; reboot: configured intent — still no default;
failure: rollback + DOM-2 gap record), distinct THR-BOOT forward-vs-inspect
thresholds, never green before ruleset verified.

## 5. Tenancy design input (handed to RL08; operation NOT in RL05)

Records must be *capable* of tenant scope without schema breakage; ports take
scope as server-enforced AuthZ input (S5). Proposal: reserve scope field/
parameter now, single-tenant value initially **[U confirm initial appliance
is single-customer]**. Options for RL08: (a) tenant field+scoped queries,
(b) per-tenant partition/index, (c) per-tenant store, (d) appliance/customer
+ central SOC read path; ± per-tenant at-rest keys. Cross-tenant correlation
prohibited by design unless RL08 authorizes. Deferred RL08: onboarding,
analyst assignment, response authorization, SOPs, remote policy ops.

## 6. Compliance register (guidance-only; no certification claim)

| Ref | Obligation → design control → evidence | Status |
| --- | --- | --- |
| NIST 800-160 | Lifecycle security: ADR traceability, DOM-4, threat/FMEA → ADR+report per §8 challenge | Process paper-only |
| CSF 2.0 Govern/Identify | Register ownership (role named, person [U]), boundary/SBOM inventory → signed waivers w/ dates | Owner person TBD |
| CSF Protect | S2/S5/S8, enrolment contract, H-SEC-1 → RL05 ADR + tests, CIS checklist post-stack | Mechanisms §1 proposed |
| CSF Detect / Respond / Recover | DOM-2/A9 visibility; SECURITY.md→RL08 SOPs; DOM-3/rollback/D6 → RL07 V8/V9 + restore test | NOT RUN / RL08 |
| NIST 800-115 | Assessment planning → RL07 LT procedures pre-registered, thresholds frozen | Paper procedures |
| RFC 9411/2544/2889, 802.1Q, RFC 826 | Benchmark/VLAN methodology → ADR-0002/0003, V5/V7 | Guidance, values TBD |
| OWASP ASVS/SAMM | Mgmt-plane verification (level [U], not assigned) + SDL maturity → §1 + pipeline gates | Level TBD with auth decision |
| CIS Benchmarks | Appliance hardening inputs → per-candidate checklist at selection | OS TBD (stack ADR) |
| ISO 27001/27002, NIST 800-53, 800-61 | Control-family sketch (AC/IA/SC/AU/SI/PM…) → S1–S8+D3 mapping; incident inputs→RL08 | No SoA/certification language |
| SPDX/SBOM + licences | §7 process → generated SBOM/scan per release | Tooling TBD stack annex |

**Licence/SBOM gates (S7):** per candidate AND per feed: SPDX id verified from
upstream text (never memory), commercial/redistribution/derivative rights,
attribution, copyleft-on-distribution, trademark/patent limits, maintenance.
All 8 FSA §4 candidates **SPDX-verified from upstream texts 2026-12-15** — see
`licence-register.md` (permissive Apache/BSD/MIT clean; Suricata/Wazuh GPL and
MISP AGPL need legal bundling review; Nmap NPSL data must not be bundled).
SBOM at build (lockfile) +
per-release scan; Critical/High block release unless risk-accepted **in
writing** (finding, compensating control, owner signature, review/expiry).
**Decided 2026-12-15:** FreshStart Aegis original code, Aegis Core, management
interface, product-specific components = **proprietary**; integrated OSS
retain their licences/obligations. ⚠️ Root `LICENSE` is still the unfilled MIT
template — replace with proprietary notice once copyright holder legal name
finalized (founders vs legally established company), before distribution.
No candidate wired until its row clears evaluation (DOM-5).

**SDL pipeline (defined now, wired post-stack-ADR):** build → lint → tests
(pyramid+security tier) → threat-model-presence (S6) → secret scan → SBOM+
licence scan → vuln scan (Critical/High block, S7) → artifact/signing verify.
CI hermetic, no prod secrets. Release: audit clean-or-waived, debug off (S8),
restore tested (D6), health live (A9). Secure-defaults audit: enrolment
secret+manager verification+unique creds+scoped window; mgmt isolated NIC;
deny-by-default; debug off; payload capture off; fail-closed control-plane
input (S3). PR template should gain S6/S7 checkboxes (separate small task).

## 7. Verification (all execution NOT RUN)

Paper now: validator exit 0, secrets grep over diff (validator does NOT scan
secrets), placeholder audit (3 blocked identity tokens), claim audit
(no compliant/certified/selected language), register completeness (every §7
ref → obligation→control→procedure→evidence-or-gap), ADR ten fields.
Phase-3 stub (post-stack): ST-1 auth-port fail-closed (unauth/wrong-role) ·
ST-2 session/token shapes (fixation/expiry/revocation, synthetic only) ·
ST-3 audit completeness D3 · ST-4 canary-redaction S4 · ST-5 quarantine/
fail-closed matrix S3 · ST-6 stub enrolment lifecycle.
RL06/07 lab: LT-1 real AuthN/Z · LT-2 enrolment hardening (no defaults) ·
LT-3 TLS accept/reject matrix · LT-4 signed-update accept/reject/downgrade/
rollback · LT-5 SBOM/vuln gate run (tool TBD) · LT-6 800-115-scoped
assessment (user RoE) · LT-7 backup/restore · LT-8 evidence leak inspection.
Severity: Critical=auth bypass/data loss/secret exposure/silent event loss;
High=wrong-role access, unredacted sensitive data, unsigned-update path,
unwaived Critical/High dep. R5 paper sign-off ≠ implementation sign-off.

## 8. Open user/legal inputs (block Acceptance, not paper packet)

**Supplied 2026-12-15:** both segments (SMB priority) · local + Entra ID/Google
SSO · offline local auth mandatory · proprietary licence intent · retention
365d target (90d searchable + archival, configurable) · exception authority
(Security Administrator / SOC Lead + justification/expiry/audit for high-impact)
· breakglass custodians (primary + backup admin, vault, logged/reviewed).
**Still TBD:** copyright holder legal name (founders vs company — confirm before
commercial distribution) · security contact address/channel (before public
release) · GitHub org/team (not sole personal account) · role titles +
proposer≠approver · session/lockout/step-up values · retention legal basis per
jurisdiction · feed/component licence texts + commercial terms · update/backup
key custody names · cert provisioning model · encrypted-traffic policy inputs ·
single-tenant confirmation · HW secure-boot/TPM facts per candidate ·
lab RoE for LT-6 · named risk-acceptance owner person.
