---
schema_version: 1
id: "iss-2612291534488342"
slug: "after-removing-the-starter-speech-model"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/setup.js"
remedy: "Clear a stale starter choice on recheck and show the available configured model before returning to the recording."
resolution: "After a recheck, discard a missing starter choice. A browser profile swaps the starter for the configured model and verifies the displayed name."
impact: fix
resolved_by:
  intent: "itd-2612291337481837"
  spec: "spc-2612291338213868"
---

After removing the starter speech model and installing the configured model, Check setup still names the starter despite using a different file.
