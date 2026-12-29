---
schema_version: 1
id: "iss-2612281457565064"
slug: "a-slow-browser-response-can-keep-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/server_test.go"
remedy: "Release the operation lock before sending the HTTP response."
resolution: "TestDelayedImportResponse, TestDelayedSpeechResponse and TestDelayedReviewResponse exercise a stalled client."
impact: fix
related_intents: [itd-2612281446377500]
---

A slow browser response can keep a completed media operation or decision unavailable to another tab.
