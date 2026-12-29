---
schema_version: 1
id: "iss-2612281622463237"
slug: "choosing-the-last-page-of-a-long"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Resolve the cited row before resetting the timeline filters."
resolution: "Browser checks count 25 timeline nodes for the last 25 entries of a 225-entry study. The original rendering builds 125 nodes."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Choosing the last page of a long transcript via a finding renders the first page as well as the cited page.
