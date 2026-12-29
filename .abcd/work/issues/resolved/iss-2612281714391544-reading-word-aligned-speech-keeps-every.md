---
schema_version: 1
id: "iss-2612281714391544"
slug: "reading-word-aligned-speech-keeps-every"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/timeline/timeline.go"
remedy: "Convert incoming rows directly into the reserved destination and clear short word buffers for reuse without retaining oversized arrays."
resolution: "Five paired 8,000-utterance checks allocate 4,846,188 bytes against 7,992,542 for word alignment and 2,595,104 against 2,862,763 for segments only. Missing word times stay missing and all 30,000-utterance trial files match."
impact: fix
resolved_by:
  intent: "itd-2612281445307644"
  spec: "spc-2612281448064313"
---

Reading word-aligned speech keeps every raw word array until conversion. A 1,024-utterance check allocates 23,709 objects against 22,673 for full raw decoding alone.
