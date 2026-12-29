---
id: dcn-2612281458442534
slug: keep-capture-and-evidence-replacement
date: 2026-12-28
door: two-way
risk: low
reverse: "Restore the earlier transaction only with an equivalent recovery procedure and interrupted-write checks."
files: ["internal/session/publication.go", "internal/transcribe/transcribe.go", "internal/cast/cast.go"]
---
2026-12-28 — Keep capture and evidence replacement under the directory lock. Stage incoming media and check the joint timeline budget before the final swap. Restore earlier small files on returned failures. The guarantee excludes machine failure during publication.
