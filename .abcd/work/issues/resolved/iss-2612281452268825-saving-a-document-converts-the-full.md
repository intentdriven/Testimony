---
schema_version: 1
id: "iss-2612281452268825"
slug: "saving-a-document-converts-the-full"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 40"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/performance_test.go"
remedy: "Write the string through the same atomic staging path."
resolution: "The recorded comparison measures 886,971 → 2,191 B for an 864 KiB document. Evidence from `BenchmarkWriteDocumentFile`."
impact: fix
related_intents: [itd-2612281445307644]
---

Saving a document converts the full string to bytes.
