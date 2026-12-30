---
schema_version: 1
id: "iss-2612281456393291"
slug: "inferring-a-directory-from-a-damaged"
severity: "major"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Check an inferred manifest before any review or ingest."
resolution: "Check an inferred manifest before any review or ingest. Covered by `TestCorruptInferredManifestStopsWrites`."
impact: fix
related_intents: [itd-2612281445272390]
---

Inferring a directory from a damaged manifest can let a command write to the wrong session.
