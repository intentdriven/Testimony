---
schema_version: 1
id: "iss-2612292351546784"
slug: "an-oversized-transcript-event-log-or"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/capture.js"
remedy: "Check the existing server limits before decoding audio or transmitting files. Keep server-side validation authoritative."
resolution: "Firefox exercises oversized transcripts, events, answers and out-of-range start times. Warnings precede any upload or audio decode, and users can correct the import in place."
impact: fix
---

An oversized transcript, event log, or model answer reaches upload or triggers unrelated audio decoding. Start times beyond the supported date range do the same.
