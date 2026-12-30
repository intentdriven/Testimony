---
schema_version: 1
id: "iss-2609120446224860"
slug: "analyze-requires-an-utt-prefix-for-a-finding-s-spoken-anchor"
severity: "nitpick"
category: "observation"
source: "user-observation"
found_during: "bughunt-round-48"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/validate.go"
related_intents: [itd-2612281445272390]
resolution: "The error identifies the cited speech ID, requests a unique utt-001-style ID in transcript.jsonl and asks for another merge. TestIngestExplainsForeignSpeechIDs and a CLI trial cover refusal and correction. Merge preserves foreign IDs and the analysis contract still requires a spoken utt-* anchor."
impact: fix
resolved_by:
  intent: "itd-2612281445272390"
  spec: "spc-2612281448034235"
---

analyze requires an utt- prefix for a finding's spoken anchor (validate.go) while merge never enforces the documented utt-NNN id format, so a transcript from another tool merges fine but can never yield an ingestable finding, with an unexplanatory error; unconfirmed as a live defect
