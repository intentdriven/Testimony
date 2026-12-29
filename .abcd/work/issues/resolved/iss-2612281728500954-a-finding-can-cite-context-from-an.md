---
schema_version: 1
id: "iss-2612281728500954"
slug: "a-finding-can-cite-context-from-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Prefer the matching cited utterance with a utt- ID. Keep the previous fallback for older findings that cite other ID formats."
resolution: "The desktop browser selects the line at 204 seconds and highlights it on the last page of a 225-row transcript. Before the change it jumps to the first page at 14 seconds."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

A finding can cite context from an imported transcript and an utterance with the same phrase. Selecting the earlier imported line takes the reviewer to the wrong time because only the utterance ID anchors the accepted quote.
