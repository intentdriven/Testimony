---
id: dcn-2612281458448694
slug: discover-devices-before-setting-the
date: 2026-12-28
door: two-way
risk: low
reverse: "Restore the earlier coordinator only if the simultaneous stop and delayed probe tests still hold."
files: ["internal/record/record.go", "internal/record/proc.go"]
---
2026-12-28 — Discover devices before setting the shared session origin. Send recorder stop requests together before measuring the time allowed for finalisation, so a slow recorder cannot extend or truncate another capture.
