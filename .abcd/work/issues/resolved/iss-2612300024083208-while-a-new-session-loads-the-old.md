---
schema_version: 1
id: "iss-2612300024083208"
slug: "while-a-new-session-loads-the-old"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Check for a pending session at the details action as well as dismissing any existing dialog at the start of navigation."
resolution: "A delayed session request reproduces the stale dialog. The Firefox navigation case passes with the details guard in place."
impact: fix
---

While a new session loads the old Details control still opens a dialog that can outlast the switch.
