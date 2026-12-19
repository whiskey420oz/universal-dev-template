# ADR-0008: Aegis Core implementation stack — proposed Java/Kotlin primary

<!-- All ten FSA-RD-001 §10 fields explicit. PROPOSED: primary flipped to
     Java/Kotlin on user answers (Java strongest, enterprise-grade target, §10).
     No commands locked until Accepted. FSA §4 candidates remain candidates. -->

- **Decision ID:** ADR-0008
- **Status:** Superseded by [ADR-0012](0012-core-stack-go.md) (Proposed, 2026-12-19 — user directed Go switch; effective on acceptance). Prior status: Accepted (paper decision, 2026-12-15 — user: “go accept”)
- **Date:** 2026-12-15 (supersession note added 2026-12-19)
- **Deciders:** ARCHITECT + DEVELOPER + REVIEWER/QA analyses; user (Java strongest, enterprise-grade) accepted

> **Supersession note (2026-12-19):** the user directed the Core stack to move
> to Go. [ADR-0012](0012-core-stack-go.md) records the Go stack, repository
> shape, migration rule and verification gates. This ADR is kept unchanged as
> history; Java 21 remains the only landed code (legacy reference) until the
> Go parity gate passes. The Go fallback recorded in §4/§7 is the path now
> taken.

## 1. Decision ID

ADR-0008 — Aegis Core language/runtime, Linux appliance assumption, packaging, adapter-integration stack.

## 2. Problem being solved

Core language/framework/OS/packaging are Unknown-TODO and every Phase-3 stub
test, SBOM/audit command, and CI gate is blocked on them
(`docs/stack-annex.md` TBD rows; `ARCHITECTURE.md:38-40` requires this ADR).
FSA §4 names only *candidate components* pending evaluation (§4:124) and
§5 requires Core's own architecture research (:158) — no implementation
stack is specified in FSA-RD-001.

## 3. Available alternatives

Go · Rust · Python · Java/Kotlin · C++ (assessed for the **control plane
only** — per-packet verdict stays with the candidate Suricata sensor,
ADR-0002 two-plane model), plus packaging shapes: static signed bundle vs
OS package (.deb/.rpm) vs container-first.

## 4. Selected approach (Proposed — inputs received, flip executed)

**Primary proposal: Java (LTS) / Kotlin-on-JVM for Aegis Core**, per user
answers 2026-12-15: maintainer's strongest production language is **Java**,
target is **enterprise-grade**, and the user selected the Java/Kotlin
enterprise option. This satisfies ADR-0008's own flip rule (deep proven
team language + enterprise criteria), displacing the original Go-primary
lean — Go remains the recorded fallback if JVM footprint fails the RL03
envelope. Kotlin is permitted interoperably on the JVM; do not run two
unrelated stacks. Python acceptable only as non-runtime tooling/fixtures
(kept out of the shipped trust path unless separately ADR'd). **C++
excluded for Core** (manual memory at untrusted parsers, weakest SBOM
closure; user C++ strength would apply only to a future datapath module
behind ports, separately ADR'd). Linux-first appliance assumption (x86_64
first lab target unless RL03 selects ARM — conditional); Core ships as a
**signed offline bundle** (bundled pinned LTS JRE + app artifact + service
definition + versioned config templates without secrets + SBOM/hash
manifest + rollback metadata), verify-before-activate/downgrade protection
per ADR-0005/0006. Container-first rejected as primary (extra runtime layer
offline); .deb/.rpm rejected as primary (distribution-family lock-in vs
media-first workflow). Exact distro/JRE/bundle format/key custody: RL06/RL03
inputs, TBD at acceptance/stack-annex fill-in.

## 5. Technical justification

Now grounded in user inputs (Java strongest, enterprise-grade target):
(1) Enterprise auth maturity — deepest OIDC/SAML (Entra ID/Google Workspace,
decided in ADR-0005) + PKI/IdP integration surface of the options, with
consistent-strength pathways (ASVS principle). (2) Two-plane fit — mature
concurrency/HTTP/scheduling for I/O-bound control plane (collectors,
pollers, health, jobs, mgmt APIs); Core is off the packet path so JVM
GC/footprint do not gate verdicts (datapath = candidate Suricata).
(3) Memory-safe parsing of untrusted sensor/feed/file input (Jackson-class
typed + tree access; strict unknown-field/enum rejection for C8/quarantine).
(4) Most mature SBOM/licence tooling (CycloneDX plugins, dependency-check
class — verify exact at acceptance) and largest hiring pool; Java LTS gives
the most predictable 10-year support curve. **Costs accepted explicitly:**
bundled-JRE footprint + transitive-dependency audit depth (S7 re-scans per
signed release) — mitigations: pinned LTS JRE, committed lockfile/verification
mechanism named in stack annex, hermetic vendored build, SBOM closure
enumerated at acceptance; if RL03 envelope kills the footprint, fallback is
Go (recorded alternative), not a silent dep change.

## 6. Applicable standards

FSA §7 guidance set (no certification claim); RULES DOM-4/DOM-5, A4/A5/A7/A9,
S1/S3/S6/S7/S8, C7/C8. Secure-update/SBOM gates per ADR-0005 §6 pipeline:
build → lint → tests → threat-model-presence → secret scan → SBOM+licence
scan → vuln scan (Critical/High block) → artifact/signing verify; hermetic
offline builds (pinned toolchain+hashes, vendored/cached deps, no registry
fetch at install/build).

## 7. Risks and limitations

Team-skill flip risk resolved by user answers (Java strongest) — residual
risk is JVM footprint vs RL03 envelope (fallback Go recorded). Distro/arch/JRE
await RL03 HW inputs; vendor API shapes TBD-verify at RL06 (fixtures synthetic
until then); exact IdP/crypto libraries verify at stack-annex fill-in;
keep-last-good per artefact class still undecided (ADR-0005); candidate
component licences all UNVERIFIED (per-component SPDX verification at wiring).

## 8. Verification procedure

Once Accepted: fill stack-annex with exact commands (install/run/build/test/
lint/audit/SBOM) — none invented here. Phase-3 stub/contract tests (C/ST/P3)
prove control-plane contracts only; RL06 signed-media install/update/rollback
on user HW; RL07 for datapath/perf claims. Parser-boundary negative tests
(ST-5 quarantine matrix) mandatory for whichever language wins.

## 9. Test results

**None. NOT RUN.** No skeleton/code exists (DOM-4). Runnable now: doc-level
`validate.py` only.

## 10. Approval status

**Accepted as paper decision by user 2026-12-15** (“go accept”), after
recording decision inputs: best languages Python/Java/C++, strongest
**Java**, **enterprise-grade** target, Java/Kotlin enterprise selected.
Stack annex filled the same change (Java 21 LTS, Maven wrapper, JUnit 5,
Spotless format gate, CycloneDX SBOM, OWASP Dependency-Check — exact plugin
versions pinned in pom at Phase-3 skeleton creation and re-verified then).
Residual conditions carried, not blockers to paper acceptance: RL03 HW
envelope check for JVM footprint (Go fallback in §4 if it fails); distro/
arch/bundle format + signing custody at RL06; keep-last-good (ADR-0005).
