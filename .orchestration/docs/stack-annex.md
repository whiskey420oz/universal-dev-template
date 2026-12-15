# Stack Annex — FreshStart Aegis

```text
PURPOSE: The ONLY place stack-specific commands and conventions live.
READ WHEN: Building, testing, linting, or running anything.
RULE: Core .orchestration stays language-agnostic. If it's Python/TS/Java/Go/
      Rust/C++/PHP-specific, it belongs here (or in RULES §0), never in core files.
STATUS: Core stack DECIDED — ADR-0008 Accepted (paper) 2026-12-15: Java LTS /
  Kotlin-on-JVM primary, Maven build, signed offline bundle. Candidate
  COMPONENTS remain unselected (DOM-5). Phase-3 skeleton LANDED 2026-12-15:
  `./mvnw -B verify` green (14 tests, Spotless clean; JDK 21, Maven 3.9.9
  wrapper, JUnit 5.11.3/Surefire 3.5.2/Spotless 2.43.0 pinned in pom).
  SBOM pluginManagement pinned (CycloneDX 2.9.2 verified: generates
  target/bom.json+xml); OWASP plugin declared with
  `nvdApiKeyEnvironmentVariable=NVD_API_KEY` — first run 2026-12-15 (446,665
  NVD records primed) found CVE-2026-54512/13/14/15 (High/Medium) on
  jackson-databind 2.17.2; upgraded 2.17.2 → 2.21.4 → **2.21.5** (patched per
  GHSA advisories) and re-audit is **CLEAN** (no vulnerabilities reported).
  Audit execution thereafter requires the env key + cached/primed NVD data.
  Main entrypoint landed Task 9:
  `java -jar target/aegis-core-0.1.0-SNAPSHOT.jar` exits 0 (stub demo, JDK 21).
```

## Language & framework

- Language / runtime: **Java 21 LTS primary** (Kotlin permitted interoperably on JVM; one stack, not two)
- Framework(s): *(minimal service stack TBD at skeleton — stdlib-first; any framework
  addition is an ADR-0008-consistent choice recorded here, auth libraries via ADR-0005)*
- Build tool: **Apache Maven via committed wrapper** (`./mvnw`); exact Maven/plugin
  versions pinned in `pom.xml` + wrapper at skeleton creation (verify goals then)
- Package manager + lockfile: Maven Central artifacts pinned by exact versions in
  pom + wrapper; hermetic/offline builds use a primed/vendored local repository
  (`-o` offline mode in CI/appliance build) — no registry fetch at install/runtime
- Packaging: signed offline bundle (bundled pinned JRE + app artifact + service
  definition + config templates + SBOM/hash manifest + rollback metadata, ADR-0008)

Candidate components (FSA §4, **not selected** — pending compatibility /
performance / security / maintenance / licensing evaluation, DOM-5):
Wazuh, OpenSearch, Suricata, Zeek, MISP, OWASP Amass, Nuclei, Naabu.
Each needs its own evaluation + ADR before its adapter is real.

Repo tooling command (runnable today):

| Task | Command |
| --- | --- |
| Validate template/control plane | `python scripts/validate.py` |

## Commands (bind at Phase-3 skeleton; keep current)

| Task | Command |
| --- | --- |
| Install deps | `./mvnw -B dependency:resolve` (first build primes local repo; offline thereafter with `-o`) |
| Run (dev) | `java -jar target/aegis-core-0.1.0-SNAPSHOT.jar` (Main stub demo; JDK 21 required) |
| Build | `./mvnw -B verify` |
| Test (unit) | `./mvnw -B test` (JUnit 5 / Surefire) |
| Test (integration/e2e) | `./mvnw -B -Pintegration verify` (Failsafe naming; profile defined at skeleton) |
| Lint / format-check | `./mvnw -B spotless:check` *(formatter plugin pinned at skeleton; C7 tool-enforced)* |
| Format (write) | `./mvnw -B spotless:apply` |
| SBOM | `./mvnw -B org.cyclonedx:cyclonedx-maven-plugin:makeAggregateBom` (bound to `package`/`verify` in pom; output `target/bom.json`) |
| Dependency audit | `./mvnw -B org.owasp:dependency-check-maven:check` (bound to `verify`; build-time only — requires online NVD cache priming in build env, never at appliance runtime; Critical/High block per S7 unless written waiver) |
| Database migrations | *(none yet — no store selected; Flyway/Liquibase-class only if a store ADR chooses one, D4)* |

Offline note: `dependency-check` downloads NVD data on first build — prime/cache
it in the build environment; appliance installs/runs fully offline (`-o` builds
from the vendored/primed repository).

## Conventions for this stack

- Naming, module layout, error types, logging calls: *(fixed at Phase-3 skeleton;
  must map to ARCHITECTURE.md layers — domain framework-free, adapters in Infrastructure)*
- Layer mapping: how `ARCHITECTURE.md` layers map to real packages/folders: *(TBD at skeleton; no 1:1 module mapping before then)*
- Entry points: *(TBD at skeleton — long-lived Core service, supervised Linux service per ADR-0008)*

## Stack-specific RULES additions

Add numbered rules here only if universal RULES cannot express them.
Otherwise reference universal IDs (`S1`, `A2`, `C9`…) directly.

| ID | Rule |
| --- | --- |
| — | — |

## Environment variables used by this stack

Mirror `.env.example`. Confirmed: `APP_NAME` ("FreshStart Aegis"); template
`APP_ENV`/`LOG_LEVEL` examples — `APP_ENV=development` is local-dev only, never
a shipped production default (`S8`); production values set explicitly.
All other `.env.example` keys stay commented examples until stack/auth/store
ADRs confirm them. Env contract category names (ADR-0008): app identity/env,
logging, mgmt bind/settings, component endpoints, credential references,
TLS material references, state/data locations, sensor event locations —
final keys finalized with Phase-3 skeleton + RL05 auth acceptance.

## CI wiring

*(to wire at skeleton: checkout → install (locked/primed deps, offline cache) →
lint/format-check → tests → SBOM + licence scan → vuln audit (OWASP) →
secret scan → artifact signing verify. No production secrets in CI
(`engineering-standards.md`). Until skeleton exists, only gate is
`python scripts/validate.py`.)*
