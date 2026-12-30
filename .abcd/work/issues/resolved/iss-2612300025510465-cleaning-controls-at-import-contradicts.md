---
schema_version: 1
id: "iss-2612300025510465"
slug: "cleaning-controls-at-import-contradicts"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/coalesce.go"
remedy: "Limit CSI cleaning to rendered text. Retain terminal escape sequences in the captured interaction and merged timeline."
resolution: "The import regression keeps both CSI encodings and visible terminal text unchanged. A full CLI import, merge and report preserves the control-only row and hides its formatting on display. This corrects the proposed import filter in iss-2612300016517148."
impact: fix
---

Cleaning controls at import contradicts evidence retention and strips a reset in a split output event.
