---
schema_version: 1
id: "iss-2612291431049714"
slug: "history-navigation-to-an-unreadable"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Restore the visible session address after a failed navigation without rewriting later history."
resolution: "The browser restores the selected address after a failed history navigation. The earlier workspace and its evidence remain available."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

History navigation to an unreadable session leaves its address in the browser above the previous session’s evidence.
