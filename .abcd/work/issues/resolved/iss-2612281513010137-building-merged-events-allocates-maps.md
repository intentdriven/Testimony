---
schema_version: 1
id: "iss-2612281513010137"
slug: "building-merged-events-allocates-maps"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "First-run performance review, 27 December 2026, additional measurements"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/performance_test.go"
remedy: "Use typed event and speech payloads and preserve the exchange format."
resolution: "TestMergedEntryWireFormat and TestBuildEntriesFixedPayloadCost check shape and allocation cost. The recorded merge workload uses 5,027,060 bytes for 8,192 events."
impact: fix
related_intents: [itd-2612281445307644]
---

Building merged events allocates maps for payloads with a fixed shape.
