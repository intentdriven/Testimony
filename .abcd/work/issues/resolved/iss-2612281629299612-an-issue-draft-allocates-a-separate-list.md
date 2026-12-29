---
schema_version: 1
id: "iss-2612281629299612"
slug: "an-issue-draft-allocates-a-separate-list"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/render.go"
remedy: "Append the step text directly to the output and share descriptions where repeated event windows make that useful."
resolution: "A 149,095-byte example matches the original output. For 60 findings citing 100 shared clicks, paired median allocation falls from 1,675,306 to 568,736 bytes. Separate windows also allocate less."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

An issue draft allocates a separate list of steps for every finding even where many findings describe the same interaction window.
