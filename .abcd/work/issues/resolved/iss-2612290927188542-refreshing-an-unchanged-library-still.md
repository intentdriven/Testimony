---
schema_version: 1
id: "iss-2612290927188542"
slug: "refreshing-an-unchanged-library-still"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local browser library and navigation checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Reuse a row only if its ID, application, participant and start time still match. Keep the response order and discard removed studies."
resolution: "Five refreshes produce a median of 40 ms and no rebuilt buttons for an unchanged library. The browser also verifies reordered results, changed labels and participant search."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

Refreshing an unchanged library still recreates every button, including on the intermediate search optimisation. A 1,500-session refresh takes 77 ms against the 63 ms starting point.
