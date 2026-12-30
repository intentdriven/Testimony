---
schema_version: 1
id: "iss-2612300101257843"
slug: "analysis-accepts-an-obsolete-quotation"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/ingest.go"
remedy: "Recheck the timeline used for validation before publishing. Let other commands run while stdin or a browser upload is pending."
resolution: "An intervening merge refuses analysis without replacing prior findings. The browser returns a conflict without publishing a file and accepts a corrected answer. A split stdin test and a real 4 MiB local upload exercise both entry points."
impact: fix
---

Analysis accepts an obsolete quotation after another command completes a merge while the answer is waiting on stdin. The prior findings file is replaced even though the new transcript no longer contains the quotation.
