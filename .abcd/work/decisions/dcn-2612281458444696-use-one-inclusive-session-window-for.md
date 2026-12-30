---
id: dcn-2612281458444696
slug: use-one-inclusive-session-window-for
date: 2026-12-28
door: two-way
risk: low
reverse: "Replay decimal-boundary and exchanged-session cases before changing time arithmetic."
files: ["internal/timeline/timeline.go", "internal/session/clock.go", "internal/drafttests/window.go"]
---
2026-12-28 — Use one inclusive session window for reports and derived requests. Compute shifts in integer microseconds when exact and retain finer operator values. A missing word alignment cannot stand for zero.
