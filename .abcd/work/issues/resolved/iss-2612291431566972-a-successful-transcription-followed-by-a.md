---
schema_version: 1
id: "iss-2612291431566972"
slug: "a-successful-transcription-followed-by-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Offer the same read-only reload as for a completed merge and restore keyboard focus. Avoid a second transcription."
resolution: "After a successful transcription and a failed refresh the focused retry reads the saved transcript. The browser test checks that recognition runs only once."
impact: fix
resolved_by:
  intent: "itd-2612281446379226"
  spec: "spc-2612281448072828"
---

A successful transcription followed by a failed detail request leaves an empty action slot. The transcript is on disk but the keyboard cannot reach a retry.
