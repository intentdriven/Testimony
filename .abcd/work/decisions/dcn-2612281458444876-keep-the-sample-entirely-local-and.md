---
id: dcn-2612281458444876
slug: keep-the-sample-entirely-local-and
date: 2026-12-28
door: two-way
risk: low
reverse: "Change the embedded fixture and run the offline sample and output-equivalence checks."
files: ["examples/sample.go", "internal/sample/sample.go", "internal/cli/sample.go"]
---
2026-12-28 — Keep the sample entirely local and synthetic. Each new session exercises real merge, report and review code, so the bundled example needs no network, engine or writable checkout. This preserves the six-input decision of 27 December.
