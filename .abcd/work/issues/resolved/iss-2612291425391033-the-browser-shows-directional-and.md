---
schema_version: 1
id: "iss-2612291425391033"
slug: "the-browser-shows-directional-and"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Apply the human-readable text filter to terminal output while retaining line boundaries. Keep the imported records unchanged."
resolution: "The browser filters invisible text controls after removing terminal formatting and retains line boundaries. A fixture compares the timeline before and after reading."
impact: fix
resolved_by:
  intent: "itd-11"
  spec: "spc-2609120417486971"
---

The browser shows directional and invisible Unicode controls from imported terminal output in the timeline, nearby actions and captions. Report text already filters these characters.
