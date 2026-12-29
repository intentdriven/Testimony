---
schema_version: 1
id: "iss-2612290927164963"
slug: "opening-a-session-rebuilds-every-library"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser library and navigation checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Keep a button per session and move the current selection between existing rows."
resolution: "The desktop browser test reproduces the lost focus, then preserves focus and exactly one active row. With 1,500 studies, five switches each add zero buttons against 1,500 and take a median 2 ms against 30 ms from click to workspace update."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

Opening a session rebuilds every library button, drops keyboard focus from the chosen row and moves the reviewer out of the list.
