---
schema_version: 1
id: "iss-2612281456400069"
slug: "a-session-identifier-copied-from-the-raw"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/emit_test.go"
remedy: "Show session identifiers in a copyable form in mapping and test requests."
resolution: "Show session identifiers in a copyable form in mapping and test requests. Covered by `TestEmitCopyableSessionName`."
impact: fix
related_intents: [itd-2612281445272390]
---

A session identifier copied from the raw Markdown request can contain an extra escape character.
