---
schema_version: 1
id: "iss-2612281452305703"
slug: "a-click-at-0-1-s-falls-outside-a-2-5-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 10"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/report/report_test.go"
remedy: "Compute representable window bounds in integer microseconds."
resolution: "Inclusive window bounds use exact microsecond arithmetic for representable times and preserve finer inputs. Checked by `TestRenderJoinsDefaultWindowBoundary`, `TestEventsNearDecimalBoundaries`, `TestWindowsIncludesDecimalEndpoints`."
impact: fix
related_intents: [itd-2612281445293471]
---

A click at 0.1 s falls outside a 2.5 s window centred on speech starting at 2.6 s. Test drafting and mapping lose similar boundary events.
