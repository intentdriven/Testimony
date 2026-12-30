---
schema_version: 1
id: "iss-2612281530454934"
slug: "the-phase-table-says-codebase-mapping"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 4 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/06-delivery/01-phases.md:8"
remedy: "none (filed automatically)"
related_intents: [itd-3]
finding_ref: cfk-5bd3d634b6f01959
resolution: "The phase table and analysis and purpose pages describe selector and route mapping through map and the source review command. Terminal mapping remains a separate planned intent."
impact: internal
---

The phase table says codebase mapping has yet to start.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/06-delivery/01-phases.md:8` — "Convention adopted in the demo app; mapping not started"
- End B: `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:29` — "Ingesting the answer into a new record family, `refs.jsonl`, beside `findings.jsonl` and `tests.jsonl`"

The shipped workflow already maps confirmed findings with a selector or route. Align the phase table, product overview and session schema with the refs.jsonl proposals and human decisions. Keep terminal mapping separate.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 4.
