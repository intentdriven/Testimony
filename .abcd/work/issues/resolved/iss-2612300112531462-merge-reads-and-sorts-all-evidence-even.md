---
schema_version: 1
id: "iss-2612300112531462"
slug: "merge-reads-and-sorts-all-evidence-even"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Check the timeline destination under the session lock before decoding or sorting and retain the publication check."
resolution: "Merge checks the timeline destination before reading damaged or large evidence. The original read-only timeline stays intact."
impact: fix
---

Merge reads and sorts all evidence even when the existing timeline is read-only. An invalid row hides the blocked destination.
