# ADR-0005: Product security architecture and compliance register (RL05) — proposed

<!-- All ten FSA-RD-001 §10 fields explicit. Paper only: no mechanism
     selected where marked [U-DECISION], no stack/code/lab. NOT RUN (§9).
     Full packet: docs/product-security-rl05.md -->

- **Decision ID:** ADR-0005
- **Status:** Proposed (pending user/legal inputs + approval)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT (proposal) + REVIEWER/QA review; user/legal approval required to Accept

## 1. Decision ID

ADR-0005 — Product security (AuthN/Z, identity SoR, threat models/FMEA,
encryption, secure updates), tenancy design input, and compliance register.

## 2. Problem being solved

Auth model/identity SoR was Unknown-TODO (split-brain risk across component
user stores); per-boundary STRIDE/FMEA existed only as sketches; update
signing/distribution, encryption specifics, licence/SBOM gates, and segment-
based auth context were undecided (FSA §§8 #5/#7/#8/#9/#10, §12 RL05).
RL05 exit gates any live auth wiring (T6).

## 3. Available alternatives

Auth: (A) appliance-local accounts+RBAC in Core; (B) federated-only
OIDC/SAML; (C) hybrid local baseline + optional federation; (D) per-component
operator stores — **rejected** (split-brain, A8/A1/A5); (E) Core-mediated
component access (operators auth only to Core; scoped service creds down).
Encryption/update/tenancy options per packet §§3–5 (partitioning a/b/c/d for
RL08; keep-last-good variants per artefact class).

## 4. Selected approach (Proposed-conditional)

Adopt **C+E conditionally**: local accounts always available (first boot,
breakglass, offline), federation layered on when customer IdP exists;
operators authenticate only to Core, which owns identity lifecycle, role
assignment, tenant scope (design), breakglass, and every authorization
decision+audit; IdP (if any) owns credential proofing/group claims only and
can never re-enable a Core-disabled account; component-local accounts are
machine/service identities lifecycle-mirrored by Core, granting no operator
rights (conflict policy for mirroring = open sub-decision). Three identity
classes kept distinct (operator / machine / traffic-subject-never-authenticated).
S6 gate: no live-boundary implementation merges without that boundary's
accepted threat model + FMEA rows; stub code merges only deny-by-default with
no live credential path. Encryption properties per boundary (packet §3),
signed/staged updates with tested rollback (packet §4), tenancy scoping
*reserved* in design (operation RL08). Segment/IdP answers [U-DECISION]
decide shipping default (SMB-local vs enterprise-federated).

## 5. Technical justification

Hybrid avoids IdP-unreachable lockout and preserves plug-and-play/first-boot
while allowing enterprise SSO/MFA/deprovisioning; Core SoR satisfies A8 and
the unified-management objective; consistent-strength auth across all pathways
(OWASP ASVS principle) prevents weaker enrolment/local paths bypassing
federated policy. No protocol/library invented — shapes only (OIDC auth-code
/ SAML where offered), detail to stack ADR.

## 6. Applicable standards

FSA §7 set as **guidance, not certification/compliance** (NIST 800-160,
CSF 2.0, 800-115, 800-53/61Rev3, ISO 27001/27002, OWASP ASVS/SAMM, CIS,
SPDX/SBOM, RFC 9411/2544/2889, IEEE 802.1Q, RFC 826) — register in packet §6.
RULES S1–S8, DOM-3…7, A4/A9, D3/D6, R4.

## 7. Risks and limitations

Segment/IdP/role/retention/custody choices are [U-DECISION] (listed in
packet §8) — acceptance blocked on them; component delegation unverified
until RL06; HW secure-boot/TPM facts per candidate unknown (H-SEC-1);
**licence intent now decided proprietary (2026-12-15) but repo `LICENSE`
is still the unfilled MIT template with placeholder holder — replace with
proprietary notice once holder legal name is finalized, before distribution/
attribution**; security contact/SLA/reviewer-gate owners unnamed (TBD);
encrypted-traffic ceiling DOM-6 (no TLS-interception proposed).

## 8. Verification procedure

Paper checks now (validator, secrets grep, claim/placeholder audits,
register completeness); Phase-3 stub tests ST-1…ST-6 (fail-closed auth port,
session shapes, audit completeness, canary redaction, quarantine matrix,
stub enrolment); RL06/07 lab LT-1…LT-8 (real authN/Z, enrolment hardening,
TLS verification, signed-update accept/reject/rollback, SBOM/vuln gate,
800-115-scoped assessment, backup restore D6, evidence leak inspection).
Packet §7. All execution NOT RUN in Task 5.

## 9. Test results

**None. NOT RUN.** ST/LT tests, SBOM/vuln scans, pen-style assessment, and
restore tests all await stack/code/lab. Documentation never validates (DOM-4).

## 10. Approval status

**Proposed.** Accepted (paper) requires user/legal inputs in packet §8 +
Architect/user approval (R4). Live auth wiring remains gated until RL05
exit; security-validated additionally requires LT evidence + QA R5 sign-off.

**User decisions recorded 2026-12-15** ("Initial Product Security
Decisions"): both SMB + enterprise segments (SMB plug-and-play priority,
enterprise-scalable design); login = local accounts + company IdP
(Microsoft Entra ID / Google Workspace SSO), local accounts retained for
standalone/emergency use; **offline operation required** — local auth and
core protection must work without internet, cloud must not be mandatory;
licence intent = **proprietary** for original code/Aegis Core/management/
product-specific components (integrated OSS retain their licences);
retention target **365 days** (90 days readily searchable primary, remainder
protected archival, configurable by customer/storage/legal duties);
exception authority = designated Security Administrator or Security
Operations Lead, high-impact exceptions require explicit authorization +
recorded justification + expiration + audit trail; breakglass held by
primary + separately authorized backup administrator in a secure vault,
access logged/reviewed, never hardcoded. Still TBD (packet §8): copyright
holder legal name, security contact address, GitHub org/team, role titles/
step-up/session values, cert provisioning + key custody names, feed/component
licence texts, retention legal basis.
