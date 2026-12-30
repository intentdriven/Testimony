---
id: dcn-2612300227189513
slug: classify-the-fixed-default-recording
date: 2026-12-30
door: two-way
risk: low
reverse: "Correct only the impact fields against the tagged command surface if the release review establishes different behaviour. Keep the original shipment dates and intent text."
files: [".abcd/development/intents/shipped/itd-10-fixed-session-location.md", ".abcd/development/intents/shipped/itd-1-record-command.md", ".abcd/development/intents/shipped/itd-2-analysis-findings.md"]
---
2026-12-30 — Classify the fixed default recording folder as a breaking change for scripts that read ./sessions. Explicit -out sessions retains that location. The seven capability records are additive, with recording and findings already present in v0.4.0.
