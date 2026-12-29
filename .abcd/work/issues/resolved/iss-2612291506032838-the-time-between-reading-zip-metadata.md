---
schema_version: 1
id: "iss-2612291506032838"
slug: "the-time-between-reading-zip-metadata"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Require the original size and modification time when fixing the review snapshot and verify the precise streamed bytes before completing the ZIP."
resolution: "The archive checks size and modification time while pinning each bounded review file under the lock. A change before pinning fails the request."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

The time between reading ZIP metadata and pinning the original review bytes can include a slow report render. A growing edit during this interval could supply an already modified prefix.
