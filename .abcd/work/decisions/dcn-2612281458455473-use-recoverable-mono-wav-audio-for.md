---
id: dcn-2612281458455473
slug: use-recoverable-mono-wav-audio-for
date: 2026-12-28
door: two-way
risk: low
reverse: "Route canonical files through the checked decoder and compare sample bytes with the saved copy."
files: ["internal/webui/import.go", "internal/webui/import_test.go"]
---
2026-12-28 — Use recoverable mono WAV audio for browser saves and fast-path the canonical file format on import. Keep conversion for other supported audio. Require a session origin for interaction data and preserve signed offsets.
