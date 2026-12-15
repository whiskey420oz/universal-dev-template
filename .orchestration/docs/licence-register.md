# Licence Register — Candidate Components (verified upstream 2026-12-15)

```text
PURPOSE: Per-component SPDX verification for FSA §4 candidates (RL05 §6 gates).
  Engineering research from fetched upstream texts — NOT legal advice.
  Pin exact shipped version/tag + re-fetch its LICENSE/NOTICE at wiring time;
  branch HEAD below is evidence, not a substitute for the shipped artefact audit.
READ WHEN: Selecting/wiring any candidate component (Phase 4 gate, DOM-5/S7).
FULL EVAL PROCEDURES: docs/component-evaluations.md (compat/perf/security/maintenance + lab gates).
```

## Summary

| Component | SPDX (in fetched text) | Bundling posture for proprietary appliance |
| --- | --- | --- |
| OpenSearch core, Dashboards, Security, Security Analytics | Apache-2.0 | ✅ Notice-preservation only (retain LICENSE/NOTICE, changed-file notices, no trademark use) |
| Zeek core | BSD-3-Clause (in substance; no SPDX printed) | ✅ Core text permits use/redistribution; ⚠️ audit COPYING-3rdparty embeds (MPL-2 file, LGPL-permission Multifast, advertising clauses, Apache parts) per shipped version |
| OWASP Amass | Apache-2.0 | ✅ As above; no upstream NOTICE at repo root on main — verify shipped artefact + subcomponents |
| Nuclei engine + templates; Naabu; cdncheck data | MIT | ✅ Notice-preservation only; pin template release (master branch stale), audit helpers/payloads |
| Suricata | GPL-2.0-only | ⚠️ **Legal review required before bundling**: OISF guidance — binary distribution needs strict GPLv2 compliance or OISF licence; proprietary-linked redistribution not GPL-compliant; docs CC-BY-NC-4.0 separate |
| Wazuh manager/agent (stable v4.14.11) | GPL-2.0-only | ⚠️ Legal review: GPL distribution/source duties + Wazuh's own broader derivative-work interpretation (installer/linkage language vs GPL mere-aggregation) |
| Wazuh main engine/shared-libs | AGPL-3.0-or-later (engine); GPL-2.0-only OR AGPL-3.0-or-later (shared libs, SPDX printed) | ⚠️ Pin ref decides: AGPL adds §13 network source-offer for modified versions. Avoid main-branch engine unless counsel clears it |
| Wazuh indexer/dashboard platform; UI plugin | Apache-2.0 platform; GPL-2.0 UI plugin (verify shipped plugin dir) | Platform ✅ notices; UI plugin ⚠️ GPL duties separate |
| MISP core (+modules/dashboard) | AGPL-3.0 (LICENSE/README; project page says AGPL-3.0-or-later — conflict flagged, treat as AGPL-3.0) | ⚠️ **Highest copyleft risk**: conveying appliance image → Corresponding Source (§6); modified MISP + remote users → §13 offer; §5 aggregate + project API statement support separate-process analysis — counsel must confirm boundary before bundling |
| MISP objects/galaxy JSON data | CC0-1.0 OR BSD-2-Clause (dual, per repo LICENSE.md) | ✅ Data only; software in same repos is AGPL separately — per-file check |
| Nmap service-probes/rpc data (Naabu companion) | Nmap Public Source License (GPL-2.0-based + additions) | ⛔ **Do not bundle** (incl. installer auto-download) without NPSL/OEM licence; upstream Naabu deliberately excludes it |

## Per-component evidence (retrieved 2026-12-15)

- **OpenSearch**: core/Dashboards/Security/Security-Analytics LICENSE.txt each Apache-2.0
  (raw.githubusercontent.com/opensearch-project/{OpenSearch,OpenSearch-Dashboards,security,security-analytics}).
  NOTICE retains OpenSearch/Elasticsearch/ASF attributions; §3 patent grant + litigation termination.
- **Zeek**: COPYING = BSD-3 conditions (UC/LBNL/ICSI ©1995-now); COPYING-3rdparty warns file may be
  incomplete — check top of all files. Plugins carry own COPYING (template offers Apache/BSD/MIT/MPL choices).
- **Amass**: LICENSE "Apache2.0" © Jeff Foley 2017-2026; README notes some subcomponents separate —
  audit go.mod deps at pin time. No NOTICE at repo root (main).
- **Nuclei/Naabu**: engine LICENSE.md MIT © ProjectDiscovery (nuclei dev+main, naabu dev+main);
  templates MIT on main (~12k files, no CLA — chain rests on licence assertion; audit pinned snapshot
  incl. helpers/wordlists); cdncheck MIT. PD SaaS terms explicitly exclude OSS tools.
- **Suricata**: COPYING≡LICENSE GPLv2 text; src/suricata.h header "GPL version 2" (no or-later);
  docs CC-BY-NC-4.0 (index.rst). GPL FAQ (suricata.io/gpl-faqs): linked proprietary libs cannot be
  redistributed GPL-compliantly; contact OISF for proprietary modifications.
- **Wazuh**: v4.14.11 LICENSE = GPLv2 + OpenSSL exception + Trend Micro base ©; main/LICENSE splits:
  src/engine AGPL-3.0-or-later (COPYING-engine), shared libs SPDX `GPL-2.0-only OR AGPL-3.0-or-later`,
  rest GPLv2. Indexer (LICENSE.txt Apache-2.0, NOTICE OpenSearch-derived — verify shipped NOTICE names
  holder), dashboard platform Apache-2.0, kibana-app plugin GPLv2 text (verify shipped dir).
- **MISP**: LICENSE (2.5+3.0 identical) plain AGPLv3; project page table claims AGPL-3.0-or-later core/
  modules/dashboard, PyMISP BSD-2 (link typo on page — verify independently); objects/galaxy JSON
  CC0-1.0 OR BSD-2; objects software-only file AGPLv3. Sampled core PHP file has no licence header.

## Gates before wiring any component (Phase 4, S7/DOM-5)

1. Pin exact version/tag; re-fetch its LICENSE/NOTICE/THIRD-PARTY files; record in SBOM.
2. Permissive (Apache/BSD/MIT/CC0): ship notices bundle + changed-file notices; no trademark use.
3. Copyleft (Suricata/Wazuh GPL, MISP/Wazuh-engine AGPL): **qualified legal review of the exact
   bundling model** (separate process vs linked vs modified; installer/downloader behaviour) +
   upstream licence where guidance requires (OISF/Nmap OEM) — recorded as ADR before wiring.
4. NPSL probe data: excluded from appliance and installer downloads unless OEM-licensed.
5. Every bundled third-party notice (incl. embedded deps like Zeek 3rdparty, Dashboards MIT/BSD
   embeds) reproduced in the shipped notices bundle; SBOM generated per release (CycloneDX).
6. Project's own licence: proprietary intent decided 2026-12-15; holder name + proprietary notice
   text still TBD (root LICENSE file remains MIT template until replaced — never ship as-is).
