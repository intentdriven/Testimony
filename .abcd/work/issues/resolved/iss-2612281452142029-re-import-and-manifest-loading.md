---
schema_version: 1
id: "iss-2612281452142029"
slug: "re-import-and-manifest-loading"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 8"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cast/capture_perf_test.go"
remedy: "Reserve bounded space from the open descriptor and check the actual read."
resolution: "The recorded comparison measures 2,283,763 → 1,104,337 B per re-import read, 1,031,936 → 664,448 B for a long manifest. Evidence from `BenchmarkCastPriorOutput`, `BenchmarkSessionIO/Manifest`."
impact: fix
related_intents: [itd-2612281445307644]
---

Re-import and manifest loading repeatedly grow and copy whole files.
