# ADR-0008: Aegis Core implementation stack — proposed conditional (Go primary)

<!-- All ten FSA-RD-001 §10 fields explicit. PROPOSED only: flips on the
     user's team-skill/asset answers (§10). No commands locked until Accepted.
     FSA §4 candidates remain candidates (DOM-5) — this ADR selects none. -->

- **Decision ID:** ADR-0008
- **Status:** Proposed (conditional — pending user team/asset/hiring answers)
- **Date:** 2026-12-15
- **Deciders:** ARCHITECT + DEVELOPER + REVIEWER/QA analyses; user decision required to Accept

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

## 4. Selected approach (Proposed-conditional)

**Primary proposal: Go for Aegis Core** — *provided* the user's answers do
not reveal a decisive contrary team/asset factor. **Flip trigger:** if the
team already has deep production Rust experience + reusable assets + credible
hiring path, Rust becomes primary instead (its safety case then outweighs
Go's velocity/simplicity). Python or Java/Kotlin flip only on the same
proven-team+assets test plus acceptance of their runtime-bundling/audit
costs. **C++ excluded for Core** (manual memory at untrusted parsers,
weakest SBOM closure; any future datapath code is separate Infrastructure
work behind ports). Linux-first appliance assumption (x86_64 first lab
target unless RL03 selects ARM — conditional); Core ships as a **signed
offline bundle** (static binary + service definition + versioned config
templates without secrets + SBOM/hash manifest + rollback metadata),
verify-before-activate/downgrade protection per ADR-0005/0006.
Container-first Core packaging rejected as primary (extra runtime/signing/
rollback layer on an offline appliance); .deb/.rpm rejected as primary
(ties updates to one distribution family vs media-first workflow).
Exact distro/bundle format/key custody: RL06/RL03 inputs, TBD.

## 5. Technical justification

Independent of unknown team skills: (1) two-plane fit — Core is concurrent
I/O-bound control plane (collectors, pollers, health, jobs, mgmt APIs),
not line-rate; goroutines/channels/context map directly onto bounded
queues + ack-before-discard + cancellation. (2) Memory-safe parsing of
untrusted sensor/feed/file input with quarantine-by-default (C8 strict
JSON unknown-field rejection; `json.RawMessage`-style raw preservation).
(3) Smallest supply-chain closure: stdlib-rich, few transitive deps,
`go.sum`-style pinning, single static binary → simplest SBOM/signed-media/
rollback story (S7). (4) Hiring pool + mandatory formatting (`gofmt` ⇒ C7
tool-enforced). GC/runtime pauses do not gate packet verdicts (Core is
off-path); Rust's raw-performance argument therefore does not decide — its
safety case matters only when team fluency removes its velocity cost.

## 6. Applicable standards

FSA §7 guidance set (no certification claim); RULES DOM-4/DOM-5, A4/A5/A7/A9,
S1/S3/S6/S7/S8, C7/C8. Secure-update/SBOM gates per ADR-0005 §6 pipeline:
build → lint → tests → threat-model-presence → secret scan → SBOM+licence
scan → vuln scan (Critical/High block) → artifact/signing verify; hermetic
offline builds (pinned toolchain+hashes, vendored/cached deps, no registry
fetch at install/build).

## 7. Risks and limitations

Team-skill answer can flip Go↔Rust (see §10) — accepting before that answer
risks unmaintainable code. Distro/architecture await RL03 HW inputs; vendor
API shapes TBD-verify at RL06 (fixtures synthetic until then); OIDC/SAML mostly
third-party in Go (verify at selection; JVM is the federation-mature fallback);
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

**Proposed.** To Accept, user answers owed:
1. Which languages has the team used **in production** (last several years), and who maintains Core long-term?
2. Existing reusable prototypes/parsers/API clients/scripts/signing pipelines — in which language? (FSA §1.1 records Wazuh/OpenSearch *use*, not implementation language.)
3. Hiring plan: team size, local/contract pool, tolerance for narrower markets (Rust)?
4. RL03 HW envelope constraints (arch, RAM/CPU, media size) once known;
5. How central is Entra/Google federation at first release (OIDC/SAML experience in which ecosystem)?
6. Signed Linux appliance update experience already in-house?

Flip rule: deep production Rust (+assets/hiring) ⇒ Rust primary; deep
Python/Java+assets ⇒ reconsider with their §7 costs accepted; otherwise Go stands.
