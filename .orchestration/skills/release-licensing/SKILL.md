---
name: release-licensing
description: Use before adding a dependency/component, generating an SBOM, preparing a release, or reviewing licence/commercial-use obligations per Guidelines v1.0 s2.4/s27 and RULES S7, DOM-4, DOM-5.
---

# Release, Licensing and SBOM

```text
PURPOSE: Keep dependencies, licences, SBOM and release evidence truthful and reviewable.
LOAD WHEN: Adding/upgrading a dependency or component, licence review, SBOM/audit run,
           release checklist, or distribution question.
OUTPUT:   Updated licence register, SBOM/audit evidence, risk entries, release checklist status.
```

## Procedure

1. **Before adding or upgrading a dependency/component:**
   - Verify commercial-use permission, licence and redistribution obligations,
     maintenance status, security advisories and footprint (Guidelines s2.4).
   - Pin exact version/tag; record source + SPDX licence in
     `.orchestration/docs/licence-register.md`; for candidate components update
     `component-evaluations.md`.
   - Treat unresolved licensing, compliance or redistribution questions as
     risks in `.orchestration/docs/risk-register.md`; do not guess. Legal
     review is a user/counsel input (Tasks 21/RL05).
2. **Go gate commands** (from `.orchestration/docs/stack-annex.md`):
   - `govulncheck ./...` (Critical/High findings block release unless written
     risk acceptance, `S7`).
   - `cyclonedx-gomod mod -test -json -output build/sbom.json .` — inspect
     components count/spec version; record the output summary.
   - `go test -count=1 ./...`, lint/vet/gofmt, static
     `CGO_ENABLED=0 go build -trimpath`.
   - `python scripts/validate.py`.
3. **Release checklist** (`.orchestration/docs/engineering-standards.md`):
   complete prerequisites with real evidence; record version/tag only when the
   user authorises release; update `CHANGELOG.md`.
4. **Licensing facts to keep explicit:**
   - Original Aegis code is intended proprietary; the root `LICENSE` file is
     still the unfilled template and the copyright holder is TBD — fix before
     distribution.
   - Integrated OSS components retain their own licences/obligations.
   - External intelligence feeds require separate licence/API/privacy review.
   - Guidance frameworks (NIST, OWASP, CIS, SPDX) are references, not
     certification claims.
5. **Record evidence** (with `verification-evidence` skill): command, tool
   version, output summary, date, limitations; update TODO/RTM. Report NOT RUN
   items honestly (e.g. race gate if no C compiler; offline restore drills).

## Do not

- Claim commercial clearance, certification or CVE-free status without
  recorded evidence.
- Add a lockfile or second skills lockfile (one skills lockfile only).
- Hide a licence conflict in a transitive dependency; record it and escalate.
