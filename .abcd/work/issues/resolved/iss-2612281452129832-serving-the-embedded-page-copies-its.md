---
schema_version: 1
id: "iss-2612281452129832"
slug: "serving-the-embedded-page-copies-its"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/demo/capture_perf_test.go"
remedy: "The handler reuses the embedded bytes and sends only headers for HEAD."
resolution: "The recorded comparison measures 9,760 → 32 B. Evidence from `BenchmarkDemoPage`, `TestPageHeadSendsOnlyMetadata`."
impact: fix
related_intents: [itd-2612281445280911]
---

Serving the embedded page copies its contents on every request.
