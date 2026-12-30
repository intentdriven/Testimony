---
schema_version: 1
id: "iss-2612291428236703"
slug: "changing-a-single-verdict-recreates-all"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/findings.js"
remedy: "Refresh the changed card or remove it from the active filter. Preserve other cards, focus and counts."
resolution: "A single decision at the current revision updates one card and keeps the rest of the filtered queue in place. A 500-card comparison records one replacement and keyboard tests cover an empty filter."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Changing a single verdict recreates all 500 finding cards and 5,507 HTML elements in a synthetic large study.
