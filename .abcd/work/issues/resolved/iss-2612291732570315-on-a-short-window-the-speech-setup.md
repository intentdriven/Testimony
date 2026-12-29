---
schema_version: 1
id: "iss-2612291732570315"
slug: "on-a-short-window-the-speech-setup"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local player and speech guide review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/setup.js"
remedy: "Animate the visible frame for the duration of the disclosure and give each command an inline copy action."
resolution: "Desktop and phone frame measurements show intermediate heights opening and closing. All browser profiles pass, including the clipboard fallback and reduced motion."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

On a short window the speech setup dialog reaches its height limit partway through the disclosure and snaps back on closing. The copy label also consumes a line above each command.
