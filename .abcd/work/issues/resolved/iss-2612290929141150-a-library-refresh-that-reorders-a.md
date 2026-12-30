---
schema_version: 1
id: "iss-2612290929141150"
slug: "a-library-refresh-that-reorders-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser library and navigation checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Restore focus to the same session when the visible list changes during a refresh."
resolution: "A real browser focuses the first study while a summary update changes a neighbouring study and its display order. The test keeps focus on the chosen session and the active marker on the open one."
impact: fix
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

A library refresh that reorders a neighbouring session drops keyboard focus from the unchanged row the reviewer has reached while waiting.
