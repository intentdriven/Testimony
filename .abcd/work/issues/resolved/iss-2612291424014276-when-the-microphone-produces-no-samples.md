---
schema_version: 1
id: "iss-2612291424014276"
slug: "when-the-microphone-produces-no-samples"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Require a deliberate discard before starting over. Release the previous URL and verify a second failed save offers both downloads."
resolution: "Starting over asks before discarding an unsaved video. Cancelling preserves its URL, and a second failed save offers fresh links for both media files."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

When the microphone produces no samples, a second recording drops the first recovery link without warning. It can also suppress the next video recovery link.
