---
schema_version: 1
id: "iss-2612281456476054"
slug: "an-over-budget-terminal-stream-can-be"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Preflight read-only destinations and stop as soon as the terminal output alone exceeds the merge budget."
resolution: "Preflight read-only destinations and stop as soon as the terminal output alone exceeds the merge budget. Covered by `TestImportChecksReadOnlyInteractionsBeforeScanning`, `TestImportStopsWhenOutputAloneExceedsTimelineLimit`."
impact: fix
related_intents: [itd-2612281445280803]
---

An over-budget terminal stream can be processed in full despite an inevitable import failure.
