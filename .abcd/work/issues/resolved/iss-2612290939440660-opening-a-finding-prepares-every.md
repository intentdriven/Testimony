---
schema_version: 1
id: "iss-2612290939440660"
slug: "opening-a-finding-prepares-every"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Browser evidence review and responsive interface checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Defer the choices until the duplicate control opens. Preserve the selected value when reopening the picker on that card."
resolution: "Each selection in a 500-finding session builds zero option nodes until requested. The first duplicate action shows the placeholder and 499 eligible IDs. Browser checks cover focus, filtering and reopening."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Opening a finding prepares every duplicate option even when the reviewer only wants to check a quote.
