---
schema_version: 1
id: "iss-2612281451034532"
slug: "demo-shutdown-leaves-both-capture"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Performance review, 27 December 2026, item 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/demo/demo.go"
remedy: "Close both event streams during shutdown and avoid waiting on a client response."
resolution: "Shutdown closes both files under the append lock. The fixture reports 2 open handles → 0. Checked by `TestShutdownReleasesCaptureStreams`, `TestCaptureAllowsShutdownDuringResponse`."
impact: fix
related_intents: [itd-2612281445280911]
---

Demo shutdown leaves both capture streams open.
