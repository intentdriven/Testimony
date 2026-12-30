---
schema_version: 1
id: "iss-2612300147323443"
slug: "the-command-reference-says-analysis"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/cli.md"
remedy: "Explain the manifest check at the command boundary and the automatic device selection rules."
resolution: "Describe the manifest requirement for both CLI analysis modes and the device mask and executable checks used by automatic selection."
impact: fix
---

The command reference says analysis ingestion reads only the timeline, and describes the CUDA selection heuristic as hardware detection.
