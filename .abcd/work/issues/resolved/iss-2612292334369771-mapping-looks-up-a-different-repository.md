---
schema_version: 1
id: "iss-2612292334369771"
slug: "mapping-looks-up-a-different-repository"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/coderefs/ingest.go"
remedy: "Resolve the parent components using filesystem semantics before computing the absolute repository path for emit, ingest and review."
resolution: "Apply the same directory resolution rule before building the code reader root. The CLI tests map and ingest against the intended physical repository."
impact: fix
---

Mapping looks up a different repository from the one selected when the path passes through a linked directory before a parent component.
