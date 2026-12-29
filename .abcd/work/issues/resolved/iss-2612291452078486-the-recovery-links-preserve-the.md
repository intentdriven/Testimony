---
schema_version: 1
id: "iss-2612291452078486"
slug: "the-recovery-links-preserve-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Expose the original start in epoch milliseconds when recovery is needed and verify it matches the manifest after a retry."
resolution: "The recovery panel provides the start time in epoch milliseconds and both media files. A retry after removing an invalid action log publishes the same time and both recordings."
impact: fix
resolved_by:
  intent: "itd-2612291347570955"
  spec: "spc-2612291347588394"
---

The recovery links preserve the recording but omit the exact session start needed to restore an interaction log beside the WAV and video.
