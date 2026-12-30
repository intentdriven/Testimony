---
schema_version: 1
id: "iss-2612300121237558"
slug: "finding-validation-pins-a-timeline-then"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/ingest.go"
remedy: "Decode entries from the descriptor held for the final publication check. Preserve timeline validation diagnostics."
resolution: "Pass the source descriptor to the timeline scanner and reuse its existing metadata. A replacement between open and scan no longer supplies the indexed IDs. Stale CLI and browser uploads still refuse publication."
impact: fix
---

Finding validation pins a timeline, then reopens its name and can index a different file if it changes during that interval.
