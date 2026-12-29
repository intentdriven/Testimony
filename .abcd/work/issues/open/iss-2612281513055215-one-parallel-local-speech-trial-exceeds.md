---
schema_version: 1
id: "iss-2612281513055215"
slug: "one-parallel-local-speech-trial-exceeds"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/research/2026-12-28-local-interface-checks.md"
remedy: "Distinguish harness contention from speech processing time with instrumented runs on disposable recordings. Retain the observed failure until its cause is established."
related_intents: [itd-2612281446379226]
---

One parallel local speech trial exceeds the five-second fixture deadline.
