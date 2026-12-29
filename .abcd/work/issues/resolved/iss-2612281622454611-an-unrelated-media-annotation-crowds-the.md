---
schema_version: 1
id: "iss-2612281622454611"
slug: "an-unrelated-media-annotation-crowds-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/transcribe/ffmpeg.go"
remedy: "Request only the creation timestamp from the format metadata."
resolution: "TestRunDerivesOffsetWithLargeUnrelatedTags and a synthetic M4A command trial retain the 0.75 second offset. The probe response is 113 bytes for the same input that produces 1,148,491 bytes of full metadata."
impact: fix
resolved_by:
  intent: "itd-2612281445280803"
  spec: "spc-2612281448041220"
---

An unrelated media annotation crowds the recording timestamp out of the metadata response. A recording starting 0.75 seconds into a session appears at zero.
